package indexdb

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/syndtr/goleveldb/leveldb"

	"github.com/Toxaris-NL/polyglot/pgnscan"
)

const samplePGN = `
[Event "Game One"]
[Site "Amsterdam"]
[Date "2024.01.01"]
[Round "1"]
[White "White One"]
[Black "Black One"]
[WhiteElo "2100"]
[BlackElo "2200"]
[Result "1-0"]
[ECO "C20"]

1. e4 e5 2. Nf3 Nc6 1-0

[Event "Game Two"]
[Site "Rotterdam"]
[Date "2024.01.02"]
[Round "1"]
[White "White Two"]
[Black "Black Two"]
[WhiteElo "2300"]
[BlackElo "2400"]
[Result "0-1"]
[ECO "A00"]
[FEN "8/8/8/8/8/8/8/8 w - - 0 1"]

1. a4 a5 0-1
`

func TestBuildWritesMetadataAndGameHeaders(t *testing.T) {
	t.Parallel()

	pgnPath := writeTempPGN(t, samplePGN)
	games, err := pgnscan.ReadGames(pgnPath)
	if err != nil {
		t.Fatalf("ReadGames() error = %v", err)
	}

	dbPath := filepath.Join(t.TempDir(), "games.idx")
	err = Build(dbPath, pgnPath, games, BuildOptions{
		MaxPly:        20,
		SeekMode:      pgnscan.SeekExactCompat,
		HashKeyFormat: HashKeyDecimal,
	})
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	db, err := leveldb.OpenFile(dbPath, nil)
	if err != nil {
		t.Fatalf("OpenFile() error = %v", err)
	}
	defer db.Close()

	v, err := db.Get([]byte("total_game_count"), nil)
	if err != nil {
		t.Fatalf("Get(total_game_count) error = %v", err)
	}
	if string(v) != "2" {
		t.Fatalf("total_game_count = %q, want %q", string(v), "2")
	}

	v, err = db.Get([]byte("pgn_filename"), nil)
	if err != nil {
		t.Fatalf("Get(pgn_filename) error = %v", err)
	}
	if filepath.Base(pgnPath) != string(v) {
		t.Fatalf("pgn_filename = %q, want %q", string(v), filepath.Base(pgnPath))
	}

	v, err = db.Get([]byte("game_1_data"), nil)
	if err != nil {
		t.Fatalf("Get(game_1_data) error = %v", err)
	}
	parts := strings.Split(string(v), "|")
	if len(parts) != 10 {
		t.Fatalf("game_1_data field count = %d, want 10, value=%q", len(parts), string(v))
	}
	if parts[0] != "White One" || parts[2] != "Black One" || parts[4] != "1-0" || parts[7] != "C20" {
		t.Fatalf("unexpected header values in game_1_data: %q", string(v))
	}
}

func TestBuildWritesPositionHashKeys(t *testing.T) {
	t.Parallel()

	pgnPath := writeTempPGN(t, samplePGN)
	games, err := pgnscan.ReadGames(pgnPath)
	if err != nil {
		t.Fatalf("ReadGames() error = %v", err)
	}

	dbPath := filepath.Join(t.TempDir(), "games.idx")
	err = Build(dbPath, pgnPath, games, BuildOptions{
		MaxPly:        2,
		SeekMode:      pgnscan.SeekCleanStart,
		HashKeyFormat: HashKeyHex,
	})
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	db, err := leveldb.OpenFile(dbPath, nil)
	if err != nil {
		t.Fatalf("OpenFile() error = %v", err)
	}
	defer db.Close()

	iter := db.NewIterator(nil, nil)
	defer iter.Release()

	foundPositionKey := false
	for iter.Next() {
		k := string(iter.Key())
		if k == "total_game_count" || k == "pgn_filename" || strings.HasPrefix(k, "game_") {
			continue
		}
		// hash key format hex => 16 hex chars
		if len(k) == 16 {
			foundPositionKey = true
			val := string(iter.Value())
			if !strings.HasSuffix(val, ",") {
				t.Fatalf("position value %q does not end with trailing comma", val)
			}
			break
		}
	}
	if err := iter.Error(); err != nil {
		t.Fatalf("iterator error = %v", err)
	}
	if !foundPositionKey {
		t.Fatalf("did not find any position hash keys")
	}
}

func TestPipeHeaderValueSeekModeDifference(t *testing.T) {
	t.Parallel()

	g := pgnscan.Game{
		Headers: map[string]string{
			"White":    "A",
			"WhiteElo": "1",
			"Black":    "B",
			"BlackElo": "2",
			"Result":   "1-0",
			"Date":     "2024.01.01",
			"Site":     "X",
			"ECO":      "C20",
			"FEN":      "",
		},
		StartOffset:  100,
		CompatOffset: 101,
	}

	clean := pipeHeaderValue(g, pgnscan.SeekCleanStart)
	compat := pipeHeaderValue(g, pgnscan.SeekExactCompat)
	if clean == compat {
		t.Fatalf("expected different values for clean vs compat seek modes")
	}
	if !strings.Contains(clean, "|100|") {
		t.Fatalf("clean header value missing start offset: %q", clean)
	}
	if !strings.Contains(compat, "|101|") {
		t.Fatalf("compat header value missing compat offset: %q", compat)
	}
}

func TestBuildReturnsErrorForInvalidDBPath(t *testing.T) {
	t.Parallel()

	pgnPath := writeTempPGN(t, samplePGN)
	games, err := pgnscan.ReadGames(pgnPath)
	if err != nil {
		t.Fatalf("ReadGames() error = %v", err)
	}

	// Use a file path as parent, so LevelDB directory creation/open should fail.
	parentFile := filepath.Join(t.TempDir(), "not-a-dir")
	if err := osWriteFile(parentFile, []byte("x")); err != nil {
		t.Fatalf("osWriteFile() error = %v", err)
	}
	badDBPath := filepath.Join(parentFile, "childdb")

	err = Build(badDBPath, pgnPath, games, BuildOptions{
		MaxPly:        2,
		SeekMode:      pgnscan.SeekExactCompat,
		HashKeyFormat: HashKeyDecimal,
	})
	if err == nil {
		t.Fatalf("Build() error = nil, want error for invalid DB path")
	}
}

func TestFormatHashKey(t *testing.T) {
	t.Parallel()

	const hash uint64 = 0x1a2b
	if got := formatHashKey(hash, HashKeyDecimal); got != "6699" {
		t.Fatalf("decimal format = %q, want 6699", got)
	}
	if got := formatHashKey(hash, HashKeyHex); got != "0000000000001a2b" {
		t.Fatalf("hex format = %q, want 0000000000001a2b", got)
	}
}

package polyglot

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/syndtr/goleveldb/leveldb"

	"github.com/Toxaris-NL/polyglot/indexdb"
	"github.com/Toxaris-NL/polyglot/pgnscan"
)

const samplePGN = `
[Event "Game One"]
[Site "Amsterdam"]
[Date "2024.01.01"]
[Round "1"]
[White "White One"]
[Black "Black One"]
[Result "1-0"]

1. e4 e5 2. Nf3 Nc6 1-0

[Event "Game Two"]
[Site "Rotterdam"]
[Date "2024.01.02"]
[Round "1"]
[White "White Two"]
[Black "Black Two"]
[Result "0-1"]

1. a4 a5 0-1
`

func TestBuildBookIntegration_BookAndLevelDB(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	pgnPath := filepath.Join(dir, "games.pgn")
	mustWriteFile(t, pgnPath, samplePGN)
	bookPath := filepath.Join(dir, "book.bin")
	dbPath := filepath.Join(dir, "games.idx")

	res, err := BuildBook(BuildBookConfig{
		PGNPath:       pgnPath,
		OutPath:       bookPath,
		MinGame:       1,
		MaxPly:        10,
		LevelDBPath:   dbPath,
		SeekMode:      pgnscan.SeekExactCompat,
		HashKeyFormat: indexdb.HashKeyDecimal,
	})
	if err != nil {
		t.Fatalf("BuildBook() error = %v", err)
	}
	if res.GameCount != 2 {
		t.Fatalf("GameCount = %d, want 2", res.GameCount)
	}
	if res.EntryCount == 0 {
		t.Fatalf("EntryCount = 0, want > 0")
	}
	if !res.LevelDBMade {
		t.Fatalf("LevelDBMade = false, want true")
	}

	if _, err := os.Stat(bookPath); err != nil {
		t.Fatalf("book file missing: %v", err)
	}

	db, err := leveldb.OpenFile(dbPath, nil)
	if err != nil {
		t.Fatalf("OpenFile(LevelDB) error = %v", err)
	}
	defer db.Close()
	if v, err := db.Get([]byte("total_game_count"), nil); err != nil || string(v) != "2" {
		t.Fatalf("total_game_count = %q, err=%v, want 2,nil", string(v), err)
	}
}

func TestBuildBookErrorHandling(t *testing.T) {
	t.Parallel()

	if _, err := BuildBook(BuildBookConfig{}); err == nil {
		t.Fatalf("BuildBook() error = nil, want missing PGNPath error")
	}

	dir := t.TempDir()
	pgnPath := filepath.Join(dir, "empty.pgn")
	mustWriteFile(t, pgnPath, "")
	if _, err := BuildBook(BuildBookConfig{PGNPath: pgnPath, OutPath: filepath.Join(dir, "book.bin")}); err == nil {
		t.Fatalf("BuildBook() error = nil, want no games found error")
	}

	badOutDir := filepath.Join(dir, "notadir")
	mustWriteFile(t, badOutDir, "x")
	goodPGN := filepath.Join(dir, "games.pgn")
	mustWriteFile(t, goodPGN, samplePGN)
	if _, err := BuildBook(BuildBookConfig{PGNPath: goodPGN, OutPath: filepath.Join(badOutDir, "book.bin")}); err == nil {
		t.Fatalf("BuildBook() error = nil, want output path error")
	}
}

func TestMergeBooksIntegrationAndErrorHandling(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	pgn1 := filepath.Join(dir, "g1.pgn")
	pgn2 := filepath.Join(dir, "g2.pgn")
	mustWriteFile(t, pgn1, `
[Event "One"]
[Site "X"]
[Date "2024.01.01"]
[Round "1"]
[White "A"]
[Black "B"]
[Result "1-0"]

1. e4 e5 1-0
`)
	mustWriteFile(t, pgn2, `
[Event "Two"]
[Site "Y"]
[Date "2024.01.02"]
[Round "1"]
[White "C"]
[Black "D"]
[Result "0-1"]

1. d4 d5 0-1
`)

	b1 := filepath.Join(dir, "a.bin")
	b2 := filepath.Join(dir, "b.bin")
	if _, err := BuildBook(BuildBookConfig{PGNPath: pgn1, OutPath: b1, MinGame: 1, MaxPly: 10}); err != nil {
		t.Fatalf("BuildBook(a) error = %v", err)
	}
	if _, err := BuildBook(BuildBookConfig{PGNPath: pgn2, OutPath: b2, MinGame: 1, MaxPly: 10}); err != nil {
		t.Fatalf("BuildBook(b) error = %v", err)
	}

	out := filepath.Join(dir, "merged.bin")
	res, err := MergeBooks(MergeBooksConfig{In1Path: b1, In2Path: b2, OutPath: out})
	if err != nil {
		t.Fatalf("MergeBooks() error = %v", err)
	}
	if res.EntryCount == 0 {
		t.Fatalf("EntryCount = 0, want > 0")
	}
	if _, err := os.Stat(out); err != nil {
		t.Fatalf("merged output missing: %v", err)
	}

	if _, err := MergeBooks(MergeBooksConfig{}); err == nil {
		t.Fatalf("MergeBooks() error = nil, want missing input error")
	}
	if _, err := MergeBooks(MergeBooksConfig{In1Path: filepath.Join(dir, "missing.bin"), In2Path: b2, OutPath: filepath.Join(dir, "x.bin")}); err == nil {
		t.Fatalf("MergeBooks() error = nil, want missing file read error")
	}
}

func mustWriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(%s) error = %v", path, err)
	}
}

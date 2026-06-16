package pgnscan

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
[FEN "8/8/8/8/8/8/8/8 w - - 0 1"]

1. a4 a5 0-1
`

func TestReadGamesParsesHeadersAndRawPGN(t *testing.T) {
	t.Parallel()

	path := writeTempPGN(t, samplePGN)
	games, err := ReadGames(path)
	if err != nil {
		t.Fatalf("ReadGames() error = %v", err)
	}
	if len(games) != 2 {
		t.Fatalf("len(games) = %d, want 2", len(games))
	}

	if got := Header(games[0].Headers, "White"); got != "White One" {
		t.Fatalf("first game White = %q, want %q", got, "White One")
	}
	if got := Header(games[1].Headers, "Site"); got != "Rotterdam" {
		t.Fatalf("second game Site = %q, want %q", got, "Rotterdam")
	}
	if !strings.Contains(games[1].Raw, "1. a4 a5 0-1") {
		t.Fatalf("second game raw PGN missing movetext: %q", games[1].Raw)
	}
}

func TestSeekOffsetsMatchModes(t *testing.T) {
	t.Parallel()

	path := writeTempPGN(t, samplePGN)
	games, err := ReadGames(path)
	if err != nil {
		t.Fatalf("ReadGames() error = %v", err)
	}
	if len(games) == 0 {
		t.Fatal("no games parsed")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}

	g := games[0]
	if g.StartOffset < 0 || g.CompatOffset < 0 {
		t.Fatalf("invalid offsets: start=%d compat=%d", g.StartOffset, g.CompatOffset)
	}
	if data[g.StartOffset] != '[' {
		t.Fatalf("byte at StartOffset = %q, want '['", data[g.StartOffset])
	}
	if data[g.CompatOffset] == '[' {
		t.Fatalf("byte at CompatOffset should not be '['")
	}
	if SeekOffset(g, SeekCleanStart) != g.StartOffset {
		t.Fatalf("SeekOffset(clean) mismatch")
	}
	if SeekOffset(g, SeekExactCompat) != g.CompatOffset {
		t.Fatalf("SeekOffset(compat) mismatch")
	}
}

func TestLeadingBlankLinesAreIgnored(t *testing.T) {
	t.Parallel()

	path := writeTempPGN(t, "\n\n\n"+strings.TrimLeft(samplePGN, "\n"))
	games, err := ReadGames(path)
	if err != nil {
		t.Fatalf("ReadGames() error = %v", err)
	}
	if len(games) != 2 {
		t.Fatalf("len(games) = %d, want 2", len(games))
	}
	if games[0].StartOffset <= 0 {
		t.Fatalf("expected positive StartOffset after leading blank lines, got %d", games[0].StartOffset)
	}
}

func writeTempPGN(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "games.pgn")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	return path
}

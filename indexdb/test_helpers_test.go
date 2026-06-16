package indexdb

import (
	"os"
	"path/filepath"
	"testing"
)


func writeTempPGN(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "games.pgn")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writeTempPGN: %v", err)
	}
	return path
}
 
func osWriteFile(path string, data []byte) error {
	return os.WriteFile(path, data, 0o644)
}
package book

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestWriteReadRoundTripAndSorting(t *testing.T) {
	t.Parallel()

	entries := []Entry{
		{Key: 9, Move: 100, Weight: 5, Learn: 1},
		{Key: 2, Move: 200, Weight: 3, Learn: 0},
		{Key: 2, Move: 150, Weight: 9, Learn: 0},
	}

	path := filepath.Join(t.TempDir(), "book.bin")
	if err := Write(path, append([]Entry(nil), entries...)); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	got, err := Read(path)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}

	want := []Entry{
		{Key: 2, Move: 150, Weight: 9, Learn: 0},
		{Key: 2, Move: 200, Weight: 3, Learn: 0},
		{Key: 9, Move: 100, Weight: 5, Learn: 1},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round-trip mismatch\n got: %#v\nwant: %#v", got, want)
	}
}

func TestReadTruncatedFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "truncated.bin")
	if err := os.WriteFile(path, []byte{1, 2, 3, 4, 5}, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if _, err := Read(path); err == nil {
		t.Fatalf("Read() error = nil, want truncated file error")
	}
}

func TestMergePriority(t *testing.T) {
	t.Parallel()

	in1 := []Entry{
		{Key: 1, Move: 10, Weight: 1, Learn: 0},
		{Key: 3, Move: 30, Weight: 1, Learn: 0},
		{Key: 5, Move: 50, Weight: 1, Learn: 0},
	}
	in2 := []Entry{
		{Key: 2, Move: 20, Weight: 1, Learn: 0},
		{Key: 3, Move: 31, Weight: 1, Learn: 0}, // should be skipped
		{Key: 3, Move: 32, Weight: 1, Learn: 0}, // should be skipped
		{Key: 4, Move: 40, Weight: 1, Learn: 0},
	}

	got, skipped := MergePriority(in1, in2)
	want := []Entry{
		{Key: 1, Move: 10, Weight: 1, Learn: 0},
		{Key: 2, Move: 20, Weight: 1, Learn: 0},
		{Key: 3, Move: 30, Weight: 1, Learn: 0},
		{Key: 4, Move: 40, Weight: 1, Learn: 0},
		{Key: 5, Move: 50, Weight: 1, Learn: 0},
	}

	if skipped != 2 {
		t.Fatalf("skipped = %d, want 2", skipped)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("MergePriority() mismatch\n got: %#v\nwant: %#v", got, want)
	}
}

func TestWriteProducesBigEndianLayout(t *testing.T) {
	t.Parallel()

	entry := Entry{Key: 0x0102030405060708, Move: 0x1122, Weight: 0x3344, Learn: 0x55667788}
	path := filepath.Join(t.TempDir(), "book.bin")
	if err := Write(path, []Entry{entry}); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if len(data) != 16 {
		t.Fatalf("written length = %d, want 16", len(data))
	}

	var want bytes.Buffer
	_ = binary.Write(&want, binary.BigEndian, entry.Key)
	_ = binary.Write(&want, binary.BigEndian, entry.Move)
	_ = binary.Write(&want, binary.BigEndian, entry.Weight)
	_ = binary.Write(&want, binary.BigEndian, entry.Learn)

	if !bytes.Equal(data, want.Bytes()) {
		t.Fatalf("written bytes mismatch\n got: %x\nwant: %x", data, want.Bytes())
	}
}

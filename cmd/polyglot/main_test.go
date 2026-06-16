package main

import (
	"testing"

	"github.com/Toxaris-NL/polyglot/indexdb"
	"github.com/Toxaris-NL/polyglot/pgnscan"
)

func TestResolveBookOutput(t *testing.T) {
	t.Parallel()

	got, err := resolveBookOutput("", "")
	if err != nil {
		t.Fatalf("resolveBookOutput(default) error = %v", err)
	}
	if got != "book.bin" {
		t.Fatalf("default output = %q, want %q", got, "book.bin")
	}

	got, err = resolveBookOutput("x.bin", "")
	if err != nil || got != "x.bin" {
		t.Fatalf("resolveBookOutput(out) = %q, err=%v, want x.bin,nil", got, err)
	}

	got, err = resolveBookOutput("", "y.bin")
	if err != nil || got != "y.bin" {
		t.Fatalf("resolveBookOutput(bin) = %q, err=%v, want y.bin,nil", got, err)
	}

	got, err = resolveBookOutput("z.bin", "z.bin")
	if err != nil || got != "z.bin" {
		t.Fatalf("resolveBookOutput(equal) = %q, err=%v, want z.bin,nil", got, err)
	}

	if _, err := resolveBookOutput("a.bin", "b.bin"); err == nil {
		t.Fatalf("resolveBookOutput(conflict) error = nil, want conflict error")
	}
}

func TestParseSeekMode(t *testing.T) {
	t.Parallel()

	cases := map[string]pgnscan.SeekMode{
		"":             pgnscan.SeekExactCompat,
		"compat":       pgnscan.SeekExactCompat,
		"exact-compat": pgnscan.SeekExactCompat,
		"clean":        pgnscan.SeekCleanStart,
		"clean-start":  pgnscan.SeekCleanStart,
	}
	for in, want := range cases {
		got, err := parseSeekMode(in)
		if err != nil {
			t.Fatalf("parseSeekMode(%q) error = %v", in, err)
		}
		if got != want {
			t.Fatalf("parseSeekMode(%q) = %v, want %v", in, got, want)
		}
	}

	if _, err := parseSeekMode("bogus"); err == nil {
		t.Fatalf("parseSeekMode(bogus) error = nil, want error")
	}
}

func TestParseHashKeyFormat(t *testing.T) {
	t.Parallel()

	cases := map[string]indexdb.HashKeyFormat{
		"":        indexdb.HashKeyDecimal,
		"decimal": indexdb.HashKeyDecimal,
		"dec":     indexdb.HashKeyDecimal,
		"hex":     indexdb.HashKeyHex,
	}
	for in, want := range cases {
		got, err := parseHashKeyFormat(in)
		if err != nil {
			t.Fatalf("parseHashKeyFormat(%q) error = %v", in, err)
		}
		if got != want {
			t.Fatalf("parseHashKeyFormat(%q) = %v, want %v", in, got, want)
		}
	}

	if _, err := parseHashKeyFormat("bogus"); err == nil {
		t.Fatalf("parseHashKeyFormat(bogus) error = nil, want error")
	}
}

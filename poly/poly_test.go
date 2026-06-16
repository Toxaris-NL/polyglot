package poly

import (
	"fmt"
	"strings"
	"testing"
)

func TestSquareRoundTrip(t *testing.T) {
	t.Parallel()

	for rank := '1'; rank <= '8'; rank++ {
		for file := 'a'; file <= 'h'; file++ {
			sq := fmt.Sprintf("%c%c", file, rank)
			idx, err := SquareToIndex(sq)
			if err != nil {
				t.Fatalf("SquareToIndex(%q) error = %v", sq, err)
			}
			got, err := IndexToSquare(idx)
			if err != nil {
				t.Fatalf("IndexToSquare(%d) error = %v", idx, err)
			}
			if got != sq {
				t.Fatalf("round-trip mismatch: got %q, want %q", got, sq)
			}
		}
	}
}

func TestEncodeDecodeMoveUCI(t *testing.T) {
	t.Parallel()

	cases := []string{"e2e4", "g1f3", "e7e8q", "a7a8n"}
	for _, tc := range cases {
		t.Run(tc, func(t *testing.T) {
			raw, err := EncodeMoveUCI(tc)
			if err != nil {
				t.Fatalf("EncodeMoveUCI(%q) error = %v", tc, err)
			}
			got, err := DecodeMoveUCI(raw)
			if err != nil {
				t.Fatalf("DecodeMoveUCI(%q) error = %v", tc, err)
			}
			if got != strings.ToLower(tc) {
				t.Fatalf("round-trip mismatch: got %q, want %q", got, tc)
			}
		})
	}
}

func TestPackMoveValidation(t *testing.T) {
	t.Parallel()

	if _, err := PackMove(-1, 0, NoPromotion); err == nil {
		t.Fatalf("PackMove() error = nil, want error for invalid from square")
	}
	if _, err := PackMove(0, 64, NoPromotion); err == nil {
		t.Fatalf("PackMove() error = nil, want error for invalid to square")
	}
	if _, err := PackMove(0, 1, 9); err == nil {
		t.Fatalf("PackMove() error = nil, want error for invalid promotion")
	}
}

func TestFormatHashKeyText(t *testing.T) {
	t.Parallel()

	const hash uint64 = 0x1a2b
	if got := FormatHashKeyText(hash, HashKeyTextDecimal); got != "6699" {
		t.Fatalf("decimal format = %q, want %q", got, "6699")
	}
	if got := FormatHashKeyText(hash, HashKeyTextHex); got != "0000000000001a2b" {
		t.Fatalf("hex format = %q, want %q", got, "0000000000001a2b")
	}
}

func TestMoveString(t *testing.T) {
	t.Parallel()

	m := Move{From: 12, To: 28, Promotion: NoPromotion} // e2 -> e4
	if got := m.String(); got != "e2e4" {
		t.Fatalf("Move.String() = %q, want %q", got, "e2e4")
	}
}

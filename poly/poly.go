package poly

import (
    "fmt"
    "strconv"
    "strings"
)

// PolyGlot move bit layout:
//
// bits 0..5   = to square
// bits 6..11  = from square
// bits 12..14 = promotion piece
//
// Promotion encoding:
//   0 = none
//   1 = knight
//   2 = bishop
//   3 = rook
//   4 = queen
const (
    NoPromotion   uint16 = 0
    PromoKnight   uint16 = 1
    PromoBishop   uint16 = 2
    PromoRook     uint16 = 3
    PromoQueen    uint16 = 4
    maxSquare            = 63
    minSquare            = 0
)

var promoRuneToCode = map[byte]uint16{
    'n': PromoKnight,
    'b': PromoBishop,
    'r': PromoRook,
    'q': PromoQueen,
}

var promoCodeToRune = map[uint16]byte{
    PromoKnight: 'n',
    PromoBishop: 'b',
    PromoRook:   'r',
    PromoQueen:  'q',
}

// HashKeyTextFormat controls how a PolyGlot position hash is rendered as text.
type HashKeyTextFormat int

const (
    HashKeyTextDecimal HashKeyTextFormat = iota
    HashKeyTextHex
)

// Move represents a decoded PolyGlot move.
type Move struct {
    From      int
    To        int
    Promotion uint16
}

// String formats the move as UCI text (e.g. e2e4, e7e8q).
func (m Move) String() string {
    uci, err := FormatMoveUCI(m.From, m.To, m.Promotion)
    if err != nil {
        // Keep String() safe; return a debuggable value instead of panicking.
        return fmt.Sprintf("invalid(%d,%d,%d)", m.From, m.To, m.Promotion)
    }
    return uci
}

// EncodeMoveUCI converts UCI (e.g. e2e4, e7e8q) to a PolyGlot 16-bit move.
func EncodeMoveUCI(uci string) (uint16, error) {
    uci = strings.TrimSpace(strings.ToLower(uci))
    if len(uci) != 4 && len(uci) != 5 {
        return 0, fmt.Errorf("invalid UCI move: %q", uci)
    }

    from, err := SquareToIndex(uci[0:2])
    if err != nil {
        return 0, err
    }
    to, err := SquareToIndex(uci[2:4])
    if err != nil {
        return 0, err
    }

    promo := NoPromotion
    if len(uci) == 5 {
        code, ok := promoRuneToCode[uci[4]]
        if !ok {
            return 0, fmt.Errorf("invalid promotion piece in %q", uci)
        }
        promo = code
    }

    return PackMove(from, to, promo)
}

// DecodeMove converts a PolyGlot 16-bit move into a structured Move.
func DecodeMove(raw uint16) Move {
    to := int(raw & 0x3F)
    from := int((raw >> 6) & 0x3F)
    promo := (raw >> 12) & 0x7

    return Move{
        From:      from,
        To:        to,
        Promotion: promo,
    }
}

// DecodeMoveUCI converts a PolyGlot 16-bit move into UCI text.
func DecodeMoveUCI(raw uint16) (string, error) {
    m := DecodeMove(raw)
    return FormatMoveUCI(m.From, m.To, m.Promotion)
}

// PackMove packs from/to/promotion into a 16-bit PolyGlot move.
func PackMove(from, to int, promotion uint16) (uint16, error) {
    if from < minSquare || from > maxSquare {
        return 0, fmt.Errorf("invalid from square index: %d", from)
    }
    if to < minSquare || to > maxSquare {
        return 0, fmt.Errorf("invalid to square index: %d", to)
    }
    if promotion > PromoQueen {
        return 0, fmt.Errorf("invalid promotion code: %d", promotion)
    }

    return uint16(to) | (uint16(from) << 6) | (promotion << 12), nil
}

// FormatMoveUCI constructs UCI text from from/to/promotion.
func FormatMoveUCI(from, to int, promotion uint16) (string, error) {
    fromSq, err := IndexToSquare(from)
    if err != nil {
        return "", err
    }
    toSq, err := IndexToSquare(to)
    if err != nil {
        return "", err
    }

    var b strings.Builder
    b.WriteString(fromSq)
    b.WriteString(toSq)

    if promotion != NoPromotion {
        r, ok := promoCodeToRune[promotion]
        if !ok {
            return "", fmt.Errorf("invalid promotion code: %d", promotion)
        }
        b.WriteByte(r)
    }

    return b.String(), nil
}

// SquareToIndex converts "e4" to 0..63 using rank-major layout:
//
// a1 = 0
// b1 = 1
// ...
// h8 = 63
func SquareToIndex(s string) (int, error) {
    if len(s) != 2 {
        return 0, fmt.Errorf("invalid square %q", s)
    }

    file := int(s[0] - 'a')
    rank := int(s[1] - '1')
    if file < 0 || file > 7 || rank < 0 || rank > 7 {
        return 0, fmt.Errorf("invalid square %q", s)
    }

    return rank*8 + file, nil
}

// IndexToSquare converts 0..63 to algebraic notation like "e4".
func IndexToSquare(idx int) (string, error) {
    if idx < minSquare || idx > maxSquare {
        return "", fmt.Errorf("invalid square index %d", idx)
    }

    file := byte('a' + (idx % 8))
    rank := byte('1' + (idx / 8))

    return string([]byte{file, rank}), nil
}

// PromotionCodeFromRune converts a UCI promotion rune to a PolyGlot promotion code.
func PromotionCodeFromRune(r byte) (uint16, error) {
    r = byte(strings.ToLower(string([]byte{r}))[0])
    code, ok := promoRuneToCode[r]
    if !ok {
        return 0, fmt.Errorf("invalid promotion rune %q", string(r))
    }
    return code, nil
}

// PromotionRuneFromCode converts a PolyGlot promotion code to UCI promotion rune.
func PromotionRuneFromCode(code uint16) (byte, error) {
    if code == NoPromotion {
        return 0, nil
    }
    r, ok := promoCodeToRune[code]
    if !ok {
        return 0, fmt.Errorf("invalid promotion code %d", code)
    }
    return r, nil
}

// FormatHashKeyText renders a 64-bit position hash as decimal or fixed-width hex text.
func FormatHashKeyText(hash uint64, format HashKeyTextFormat) string {
    switch format {
    case HashKeyTextHex:
        return fmt.Sprintf("%016x", hash)
    default:
        return strconv.FormatUint(hash, 10)
    }
}

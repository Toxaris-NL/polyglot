package indexdb

import (
    "fmt"
    "path/filepath"
    "sort"
    "strconv"
    "strings"
    "encoding/binary"

    chess "github.com/corentings/chess/v2"
    "github.com/syndtr/goleveldb/leveldb"
    "github.com/syndtr/goleveldb/leveldb/opt"

    "github.com/Toxaris-NL/polyglot/pgnscan"
)

type BuildOptions struct {
    MaxPly   int
    SeekMode pgnscan.SeekMode
    // README does not specify whether position_hash is text-decimal, text-hex, or raw bytes.
    // We keep decimal-text as a predictable default.
    HashKeyFormat HashKeyFormat
}

type HashKeyFormat int

const (
    HashKeyDecimal HashKeyFormat = iota
    HashKeyHex
)

func Build(dbPath, pgnPath string, games []pgnscan.Game, opts BuildOptions) error {
    db, err := leveldb.OpenFile(dbPath, &opt.Options{})
    if err != nil {
        return err
    }
    defer db.Close()

    positionToGames := map[string]map[int]struct{}{}
    batch := new(leveldb.Batch)

    for _, rg := range games {
    headerValue := pipeHeaderValue(rg, opts.SeekMode)
    batch.Put([]byte(fmt.Sprintf("game_%d_data", rg.ID)), []byte(headerValue))

    seenInThisGame := map[string]struct{}{}

    pgnFunc, err := chess.PGN(strings.NewReader(rg.Raw))
    if err != nil {
        return fmt.Errorf("parsing game %d: %w", rg.ID, err)
    }
    g := chess.NewGame(pgnFunc)
    moves := g.Moves()

    replay := chess.NewGame()
    limit := len(moves)
    if opts.MaxPly > 0 && limit > opts.MaxPly {
        limit = opts.MaxPly
    }

    for i := 0; i < limit; i++ {
        hashBytes := replay.Position().Hash()
hash := binary.BigEndian.Uint64(hashBytes[:8])
        k := formatHashKey(hash, opts.HashKeyFormat)

        if _, ok := seenInThisGame[k]; !ok {
            seenInThisGame[k] = struct{}{}
            if positionToGames[k] == nil {
                positionToGames[k] = map[int]struct{}{}
            }
            positionToGames[k][rg.ID] = struct{}{}
        }

        if err := replay.Move(moves[i], nil); err != nil {
            break
        }
    }
}

    keys := make([]string, 0, len(positionToGames))
    for k := range positionToGames {
        keys = append(keys, k)
    }
    sort.Strings(keys)

    for _, k := range keys {
        ids := make([]int, 0, len(positionToGames[k]))
        for id := range positionToGames[k] {
            ids = append(ids, id)
        }
        sort.Ints(ids)

        var b strings.Builder
        for _, id := range ids {
            b.WriteString(strconv.Itoa(id))
            b.WriteByte(',')
        }
        batch.Put([]byte(k), []byte(b.String()))
    }

    batch.Put([]byte("total_game_count"), []byte(strconv.Itoa(len(games))))
    batch.Put([]byte("pgn_filename"), []byte(filepath.Base(pgnPath)))

    return db.Write(batch, nil)
}

func pipeHeaderValue(g pgnscan.Game, mode pgnscan.SeekMode) string {
    fields := []string{
        value(g.Headers, "White"),
        value(g.Headers, "WhiteElo"),
        value(g.Headers, "Black"),
        value(g.Headers, "BlackElo"),
        value(g.Headers, "Result"),
        value(g.Headers, "Date"),
        value(g.Headers, "Site"),
        value(g.Headers, "ECO"),
        strconv.FormatInt(pgnscan.SeekOffset(g, mode), 10),
        value(g.Headers, "FEN"),
    }

    for i := range fields {
        fields[i] = strings.ReplaceAll(fields[i], "|", " ")
    }
    return strings.Join(fields, "|")
}

func value(h map[string]string, key string) string {
    if v, ok := h[key]; ok {
        return v
    }
    return ""
}

func formatHashKey(hash uint64, mode HashKeyFormat) string {
    switch mode {
    case HashKeyHex:
        return fmt.Sprintf("%016x", hash)
    default:
        return strconv.FormatUint(hash, 10)
    }
}
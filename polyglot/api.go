package polyglot

import (
    "fmt"
    "strings"
    "encoding/binary"


    chess "github.com/corentings/chess/v2"

    "github.com/Toxaris-NL/polyglot/book"
    "github.com/Toxaris-NL/polyglot/indexdb"
    "github.com/Toxaris-NL/polyglot/pgnscan"
    "github.com/Toxaris-NL/polyglot/poly"
)

type moveAgg struct {
    count int
}

type moveKey struct {
    hash uint64
    move uint16
}

func BuildBook(cfg BuildBookConfig) (BuildBookResult, error) {
    if cfg.PGNPath == "" {
        return BuildBookResult{}, fmt.Errorf("missing PGNPath")
    }
    if cfg.OutPath == "" {
        cfg.OutPath = "book.bin"
    }
    if cfg.MinGame <= 0 {
        cfg.MinGame = 1
    }
    if cfg.MaxPly == 0 {
        cfg.MaxPly = 80
    }

    games, err := pgnscan.ReadGames(cfg.PGNPath)
    if err != nil {
        return BuildBookResult{}, err
    }
    if len(games) == 0 {
        return BuildBookResult{}, fmt.Errorf("no games found")
    }

    moveCounts, posCounts := buildBookStats(games, cfg.MaxPly)

    entries := make([]book.Entry, 0, len(moveCounts))
    for k, agg := range moveCounts {
        if posCounts[k.hash] < cfg.MinGame {
            continue
        }

        weight := agg.count
        if weight > 65535 {
            weight = 65535
        }

        entries = append(entries, book.Entry{
            Key:    k.hash,
            Move:   k.move,
            Weight: uint16(weight),
            Learn:  0,
        })
    }

    if len(entries) == 0 {
        return BuildBookResult{}, fmt.Errorf("no book entries generated")
    }

    if err := book.Write(cfg.OutPath, entries); err != nil {
        return BuildBookResult{}, err
    }

    levelDBMade := false
    if cfg.LevelDBPath != "" {
        err := indexdb.Build(cfg.LevelDBPath, cfg.PGNPath, games, indexdb.BuildOptions{
            MaxPly:        cfg.MaxPly,
            SeekMode:      cfg.SeekMode,
            HashKeyFormat: cfg.HashKeyFormat,
        })
        if err != nil {
            return BuildBookResult{}, err
        }
        levelDBMade = true
    }

    return BuildBookResult{
        GameCount:   len(games),
        EntryCount:  len(entries),
        LevelDBMade: levelDBMade,
    }, nil
}

func MergeBooks(cfg MergeBooksConfig) (MergeBooksResult, error) {
    if cfg.In1Path == "" {
        return MergeBooksResult{}, fmt.Errorf("missing In1Path")
    }
    if cfg.In2Path == "" {
        return MergeBooksResult{}, fmt.Errorf("missing In2Path")
    }
    if cfg.OutPath == "" {
        cfg.OutPath = "out.bin"
    }

    b1, err := book.Read(cfg.In1Path)
    if err != nil {
        return MergeBooksResult{}, err
    }
    b2, err := book.Read(cfg.In2Path)
    if err != nil {
        return MergeBooksResult{}, err
    }

    merged, skipped := book.MergePriority(b1, b2)
    if err := book.Write(cfg.OutPath, merged); err != nil {
        return MergeBooksResult{}, err
    }

    return MergeBooksResult{
        EntryCount: len(merged),
        Skipped:    skipped,
    }, nil
}

func buildBookStats(games []pgnscan.Game, maxPly int) (map[moveKey]*moveAgg, map[uint64]int) {
    moveCounts := map[moveKey]*moveAgg{}
    posCounts := map[uint64]int{}

    for _, rg := range games {
        pgnFunc, err := chess.PGN(strings.NewReader(rg.Raw))
        if err != nil {
            continue
        }
        g := chess.NewGame(pgnFunc)
        moves := g.Moves()
        if len(moves) == 0 {
            continue
        }

        replay := chess.NewGame()

        limit := len(moves)
        if maxPly > 0 && limit > maxPly {
            limit = maxPly
        }

        for i := 0; i < limit; i++ {
            m := moves[i]

            hashBytes := replay.Position().Hash()
            hash := binary.BigEndian.Uint64(hashBytes[:8])
            rawMove, err := poly.EncodeMoveUCI(m.String())
            if err != nil {
                break
            }

            k := moveKey{hash: hash, move: rawMove}
            if moveCounts[k] == nil {
                moveCounts[k] = &moveAgg{}
            }
            moveCounts[k].count++
            posCounts[hash]++

            if err := replay.Move(m, nil); err != nil {
                break
            }
        }
    }

    return moveCounts, posCounts
}
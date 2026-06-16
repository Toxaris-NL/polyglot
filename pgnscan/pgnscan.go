package pgnscan

import (
    "bufio"
    "bytes"
    "fmt"
    "os"
    "strings"
)

type SeekMode int

const (
    // SeekCleanStart stores the actual byte offset of the opening '[' of the first PGN tag.
    SeekCleanStart SeekMode = iota

    // SeekExactCompat stores the byte offset immediately after the opening '['.
    // This matches the README note that retrieved content does not start with '['
    // and callers need to add it back before PGN parsing.
    SeekExactCompat
)

type Game struct {
    ID           int
    StartOffset  int64            // offset of '[' of first tag line
    CompatOffset int64            // offset immediately after '[' of first tag line
    Raw          string           // normalized raw PGN block
    Headers      map[string]string
}

func ReadGames(path string) ([]Game, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, err
    }

    reader := bufio.NewReader(bytes.NewReader(data))

    var games []Game

    var buf bytes.Buffer
    var headers map[string]string
    var startOffset int64 = -1
    var compatOffset int64 = -1
    var offset int64
    var prevBlank = true
    var seenMoveText bool
    var inGame bool

    flush := func() {
        raw := strings.TrimSpace(buf.String())
        if raw == "" {
            buf.Reset()
            headers = nil
            startOffset = -1
            compatOffset = -1
            seenMoveText = false
            inGame = false
            return
        }

        games = append(games, Game{
            ID:           len(games) + 1,
            StartOffset:  startOffset,
            CompatOffset: compatOffset,
            Raw:          raw + "\n",
            Headers:      headers,
        })

        buf.Reset()
        headers = nil
        startOffset = -1
        compatOffset = -1
        seenMoveText = false
        inGame = false
    }

    for {
        line, err := reader.ReadString('\n')
        if err != nil && len(line) == 0 {
            break
        }

        lineStart := offset
        offset += int64(len(line))

        trim := strings.TrimSpace(line)
        isBlank := trim == ""
        isTag := strings.HasPrefix(trim, "[")

        switch {
        case !inGame:
            if isBlank {
                prevBlank = true
                if err != nil {
                    break
                }
                continue
            }
            if isTag {
                inGame = true
                startOffset = lineStart
                compatOffset = lineStart + indexAfterOpeningBracket(line)
                headers = map[string]string{}
                parseTagLineInto(headers, trim)
                buf.WriteString(line)
            }

        default:
            // New game starts when a tag line appears after a blank line and we already saw movetext.
            if isTag && prevBlank && seenMoveText {
                flush()

                inGame = true
                startOffset = lineStart
                compatOffset = lineStart + indexAfterOpeningBracket(line)
                headers = map[string]string{}
                parseTagLineInto(headers, trim)
                buf.WriteString(line)
            } else {
                if isTag {
                    parseTagLineInto(headers, trim)
                }
                if !isBlank && !isTag {
                    seenMoveText = true
                }
                buf.WriteString(line)
            }
        }

        prevBlank = isBlank

        if err != nil {
            break
        }
    }

    if inGame {
        flush()
    }

    return games, nil
}

func indexAfterOpeningBracket(line string) int64 {
    // A direct emulation helper:
    // return byte offset immediately after the first '[' in the first tag line.
    // If somehow missing, fall back to 0.
    for i := 0; i < len(line); i++ {
        if line[i] == '[' {
            return int64(i + 1)
        }
    }
    return 0
}

func parseTagLineInto(m map[string]string, line string) {
    if !strings.HasPrefix(line, "[") || !strings.HasSuffix(line, "]") {
        return
    }

    body := strings.TrimSuffix(strings.TrimPrefix(line, "["), "]")
    sp := strings.IndexByte(body, ' ')
    if sp <= 0 {
        return
    }

    key := body[:sp]
    val := strings.TrimSpace(body[sp+1:])
    if len(val) < 2 || val[0] != '"' || val[len(val)-1] != '"' {
        return
    }

    val = val[1 : len(val)-1]
    val = strings.ReplaceAll(val, `\"`, `"`)
    val = strings.ReplaceAll(val, `\\`, `\`)
    m[key] = val
}

func Header(h map[string]string, key string) string {
    if v, ok := h[key]; ok {
        return v
    }
    return ""
}

func SeekOffset(g Game, mode SeekMode) int64 {
    switch mode {
    case SeekExactCompat:
        return g.CompatOffset
    default:
        return g.StartOffset
    }
}

func DebugDump(games []Game) string {
    var b strings.Builder
    for _, g := range games {
        fmt.Fprintf(&b, "game=%d start=%d compat=%d white=%q black=%q result=%q\n",
            g.ID, g.StartOffset, g.CompatOffset, g.Headers["White"], g.Headers["Black"], g.Headers["Result"])
    }
    return b.String()
}
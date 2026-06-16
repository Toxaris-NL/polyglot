package main

import (
        "fmt"
        "flag"
    "log"
    "os"
    "strings"
    "io"

    "github.com/Toxaris-NL/polyglot/indexdb"
    "github.com/Toxaris-NL/polyglot/pgnscan"
    "github.com/Toxaris-NL/polyglot/polyglot"
)

const version = "0.1.0"

func main() {
    log.SetFlags(0)

    if len(os.Args) < 2 {
        printRootUsage(os.Stderr)
        os.Exit(2)
    }

    cmd := strings.ToLower(strings.TrimSpace(os.Args[1]))

    switch cmd {
    case "make-book":
        runMakeBook(os.Args[2:])
    case "merge-book":
        runMergeBook(os.Args[2:])
    case "help", "-h", "--help":
        printRootUsage(os.Stdout)
    case "version", "-version", "--version":
        fmt.Printf("polyglot %s\n", version)
    default:
        log.Printf("unknown command: %s\n", os.Args[1])
        fmt.Fprintln(os.Stderr)
        printRootUsage(os.Stderr)
        os.Exit(2)
    }
}

func runMakeBook(args []string) {
    fs := flag.NewFlagSet("make-book", flag.ContinueOnError)
    fs.SetOutput(os.Stderr)

    pgnPath := fs.String("pgn", "", "input PGN file (required)")
    outPath := fs.String("out", "", "output PolyGlot .bin file")
    binPath := fs.String("bin", "", "alias for -out, for compatibility with common PolyGlot examples")
    minGame := fs.Int("min-game", 1, "minimum total hits for a position to be included")
    maxPly := fs.Int("max-ply", 80, "maximum plies per game to include")
    leveldbDir := fs.String("leveldb", "", "optional LevelDB directory for game/position index")
    seekModeText := fs.String("seek-mode", "compat", "seek offset mode for LevelDB index: compat or clean")
    hashKeyFormatText := fs.String("hash-key-format", "decimal", "LevelDB hash key format: decimal or hex")

    fs.Usage = func() {
        printMakeBookUsage(fs.Output())
    }

    if err := fs.Parse(args); err != nil {
        os.Exit(2)
    }

    if strings.TrimSpace(*pgnPath) == "" {
        log.Printf(`make-book: missing required flag "-pgn"`)
        fmt.Fprintln(os.Stderr)
        printMakeBookUsage(os.Stderr)
        os.Exit(2)
    }

    if *minGame < 1 {
        log.Printf(`make-book: "-min-game" must be >= 1`)
        os.Exit(2)
    }
    if *maxPly < 0 {
        log.Printf(`make-book: "-max-ply" must be >= 0`)
        os.Exit(2)
    }

    finalOut, err := resolveBookOutput(*outPath, *binPath)
    if err != nil {
        log.Fatal(err)
    }

    seekMode, err := parseSeekMode(*seekModeText)
    if err != nil {
        log.Fatal(err)
    }

    hashFormat, err := parseHashKeyFormat(*hashKeyFormatText)
    if err != nil {
        log.Fatal(err)
    }

    res, err := polyglot.BuildBook(polyglot.BuildBookConfig{
        PGNPath:       strings.TrimSpace(*pgnPath),
        OutPath:       finalOut,
        MinGame:       *minGame,
        MaxPly:        *maxPly,
        LevelDBPath:   strings.TrimSpace(*leveldbDir),
        SeekMode:      seekMode,
        HashKeyFormat: hashFormat,
    })
    if err != nil {
        log.Fatal(err)
    }

    log.Printf("games: %d", res.GameCount)
    log.Printf("book entries: %d", res.EntryCount)
    log.Printf("book file: %s", finalOut)
    if res.LevelDBMade {
        log.Printf("leveldb index: %s", strings.TrimSpace(*leveldbDir))
    }
}

func runMergeBook(args []string) {
    fs := flag.NewFlagSet("merge-book", flag.ContinueOnError)
    fs.SetOutput(os.Stderr)

    in1 := fs.String("in1", "", "first input PolyGlot book (required, has priority)")
    in2 := fs.String("in2", "", "second input PolyGlot book (required)")
    out := fs.String("out", "out.bin", "output merged book")

    fs.Usage = func() {
        printMergeBookUsage(fs.Output())
    }

    if err := fs.Parse(args); err != nil {
        os.Exit(2)
    }

    if strings.TrimSpace(*in1) == "" {
        log.Printf(`merge-book: missing required flag "-in1"`)
        fmt.Fprintln(os.Stderr)
        printMergeBookUsage(os.Stderr)
        os.Exit(2)
    }
    if strings.TrimSpace(*in2) == "" {
        log.Printf(`merge-book: missing required flag "-in2"`)
        fmt.Fprintln(os.Stderr)
        printMergeBookUsage(os.Stderr)
        os.Exit(2)
    }

    res, err := polyglot.MergeBooks(polyglot.MergeBooksConfig{
        In1Path: strings.TrimSpace(*in1),
        In2Path: strings.TrimSpace(*in2),
        OutPath: strings.TrimSpace(*out),
    })
    if err != nil {
        log.Fatal(err)
    }

    switch res.Skipped {
    case 0:
        // nothing
    case 1:
        log.Printf("skipped 1 entry.")
    default:
        log.Printf("skipped %d entries.", res.Skipped)
    }

    log.Printf("merged entries: %d", res.EntryCount)
    log.Printf("output file: %s", strings.TrimSpace(*out))
    log.Printf("done!")
}

func resolveBookOutput(outPath, binPath string) (string, error) {
    outPath = strings.TrimSpace(outPath)
    binPath = strings.TrimSpace(binPath)

    switch {
    case outPath != "" && binPath != "" && outPath != binPath:
        return "", fmt.Errorf(`both "-out" and "-bin" were provided with different values; use one or make them equal`)
    case outPath != "":
        return outPath, nil
    case binPath != "":
        return binPath, nil
    default:
        return "book.bin", nil
    }
}

func parseSeekMode(v string) (pgnscan.SeekMode, error) {
    switch strings.ToLower(strings.TrimSpace(v)) {
    case "", "compat", "exact-compat":
        return pgnscan.SeekExactCompat, nil
    case "clean", "clean-start":
        return pgnscan.SeekCleanStart, nil
    default:
        return 0, fmt.Errorf(`invalid -seek-mode %q (expected "compat" or "clean")`, v)
    }
}

func parseHashKeyFormat(v string) (indexdb.HashKeyFormat, error) {
    switch strings.ToLower(strings.TrimSpace(v)) {
    case "", "decimal", "dec":
        return indexdb.HashKeyDecimal, nil
    case "hex":
        return indexdb.HashKeyHex, nil
    default:
        return 0, fmt.Errorf(`invalid -hash-key-format %q (expected "decimal" or "hex")`, v)
    }
}

func printRootUsage(out io.Writer) {
    fmt.Fprint(out, rootUsageText())
}

func printMakeBookUsage(out io.Writer) {
    fmt.Fprint(out, makeBookUsageText())
}

func printMergeBookUsage(out io.Writer) {
    fmt.Fprint(out, mergeBookUsageText())
}

func rootUsageText() string {
    return `polyglot-go

Usage:
  polyglot make-book  -pgn games.pgn [-out book.bin | -bin book.bin] [-min-game 1] [-max-ply 80] [-leveldb dbdir]
  polyglot merge-book -in1 a.bin -in2 b.bin [-out merged.bin]
  polyglot help
  polyglot version

Commands:
  make-book   Build a PolyGlot .bin opening book from a PGN file
  merge-book  Merge two PolyGlot books using classic PolyGlot priority semantics

Examples:
  polyglot make-book -pgn games.pgn -out book.bin -min-game 1 -max-ply 30
  polyglot make-book -pgn games.pgn -bin book.bin -leveldb games.idx
  polyglot merge-book -in1 w.bin -in2 b.bin -out book.bin

Run:
  polyglot make-book -h
  polyglot merge-book -h
for command-specific help.
`
}

func makeBookUsageText() string {
    return `polyglot make-book

Build a PolyGlot .bin opening book from a PGN file and optionally create
the LevelDB game/position index.

Usage:
  polyglot make-book -pgn games.pgn [-out book.bin | -bin book.bin] [-min-game 1] [-max-ply 80] [-leveldb dbdir]

Options:
  -pgn string
        input PGN file (required)
  -out string
        output PolyGlot .bin file
  -bin string
        alias for -out, for compatibility with common PolyGlot examples
  -min-game int
        minimum total hits for a position to be included (default 1)
  -max-ply int
        maximum plies per game to include (default 80)
  -leveldb string
        optional LevelDB directory for game/position index
  -seek-mode string
        seek offset mode for LevelDB index: compat or clean (default "compat")
  -hash-key-format string
        LevelDB hash key format: decimal or hex (default "decimal")

Notes:
  - If both -out and -bin are provided, they must be equal.
  - "compat" seek mode stores last_stream_position immediately after the opening '['
    of the first PGN tag line, matching the documented historical quirk.
  - "clean" seek mode stores the actual byte offset of '['.
`
}

func mergeBookUsageText() string {
    return `polyglot merge-book

Merge two PolyGlot books using classic PolyGlot priority semantics.

Usage:
  polyglot merge-book -in1 a.bin -in2 b.bin [-out merged.bin]

Options:
  -in1 string
        first input PolyGlot book (required, has priority)
  -in2 string
        second input PolyGlot book (required)
  -out string
        output merged book (default "out.bin")

Notes:
  - Input 1 has priority over input 2.
  - If both books contain the same position key, entries from input 2 for that key
    are skipped rather than reweighted or union-merged.
`
}


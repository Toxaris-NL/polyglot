package polyglot

import (
    "github.com/Toxaris-NL/polyglot/book"
    "github.com/Toxaris-NL/polyglot/indexdb"
    "github.com/Toxaris-NL/polyglot/pgnscan"
)

type BuildBookConfig struct {
    PGNPath        string
    OutPath        string
    MinGame        int
    MaxPly         int
    LevelDBPath    string
    SeekMode       pgnscan.SeekMode
    HashKeyFormat  indexdb.HashKeyFormat
}

type BuildBookResult struct {
    GameCount   int
    EntryCount  int
    LevelDBMade bool
}

type MergeBooksConfig struct {
    In1Path  string
    In2Path  string
    OutPath  string
}

type MergeBooksResult struct {
    EntryCount int
    Skipped    int
}

type Entry = book.Entry

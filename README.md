# polyglot

`polyglot**:`polyglot` is a Go **library and CLI** for working with PolyGlot-compatible chess opening books.

1. **Command-line tool**
   - build books from PGN
   - merge books
   - optionally build a LevelDB index

2. **Reusable Go library**
   - importable by another Go program
   - public packages for high-level and low-level use
   - stable separation between:
     - book writing
     - move encoding
     - PGN scanning
     - LevelDB indexing

---

## Main features

- Build PolyGlot `.bin` books from PGN
- Merge books with **input 1 priority**
- Optional LevelDB index:
  - `game_<n>_data`
  - position hash -> `game ids`
  - `total_game_count`
  - `pgn_filename`
- Seek-offset compatibility mode for `last_stream_position`
- Library-first package structure

---

## Installation

### CLI

```bash
go install github.com/Toxaris-NL/polyglot/cmd/polyglot@latest

It supports:

- building a PolyGlot opening book (`.bin`) from a PGN file
- merging two PolyGlot books with classic PolyGlot priority semantics
- optionally building a LevelDB game/position index compatible with the documented schema of the `sshivaji/polyglot` fork

---

## Goals


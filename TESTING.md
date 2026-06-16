# Testing Notes

This repository includes an expanded test suite for the following areas:

- `book` unit tests
- `poly` unit tests
- `pgnscan` unit tests
- `indexdb` tests
- high-level `polyglot` integration tests
- CLI helper/error-path tests for `cmd/polyglot`

## Coverage overview

### `book`
- round-trip write/read
- big-endian binary layout
- truncated file detection
- classic PolyGlot merge priority behavior

### `poly`
- square/index conversion
- UCI move encode/decode
- promotion handling
- invalid move validation
- hash text formatting

### `pgnscan`
- PGN game splitting
- header extraction
- raw game block capture
- clean vs compatibility seek offsets
- leading blank line handling

### `indexdb`
- LevelDB metadata writes
- `game_<n>_data` content structure
- position hash key creation
- trailing comma game-id lists
- hash key formatting
- seek-mode-specific stored offsets
- invalid database path error handling

### `polyglot` integration
- end-to-end build of `.bin` + LevelDB index
- error handling for missing PGN path
- error handling for empty/no-game PGN
- error handling for invalid output path
- end-to-end merge flow
- merge error handling for missing inputs/files

### `cmd/polyglot`
- output path resolution rules
- seek mode parsing
- hash key format parsing
- invalid parse path coverage

## Running tests

```bash
go test ./...
```

## Notes

These tests assume the package and API structure previously defined for `polyglot-go`:

- `book`
- `poly`
- `pgnscan`
- `indexdb`
- `polyglot`
- `cmd/polyglot`

If your repository differs slightly in exported names or package layout, you may need a small alignment pass.

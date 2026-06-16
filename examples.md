# polyglot-go Examples and Usage Guide

This file is the **single practical reference** for using `polyglot`.

It consolidates:

- command-line examples
- high-level library examples
- low-level package examples
- explanations of `make-book` and `merge-book`
- seek offset behavior (`compat` vs `clean`)
- LevelDB indexing notes
- suggested integration patterns
- package selection guidance
- common pitfalls

If you want to know how to actually use the tool or embed it as a library, start here.

---

# 1. Command-line usage

The CLI exposes two primary commands:

- `make-book`
- `merge-book`

These two commands cover the main workflows most users need.

---

## 1.1 Build a simple PolyGlot book

```bash
polyglot make-book \
  -pgn games.pgn \
  -out book.bin \
  -min-game 1 \
  -max-ply 30
```

This command reads `games.pgn`, parses the contained games, replays them move by move, calculates position hashes, counts position-to-move occurrences, and writes a PolyGlot-compatible opening book to `book.bin`.

Use this when you only need the `.bin` book file and do not need the LevelDB index.

---

## 1.2 Build a PolyGlot book using `-bin`

```bash
polyglot make-book \
  -pgn games.pgn \
  -bin book.bin
```

The `-bin` flag is accepted as an alias for `-out`.

This exists mainly for compatibility with historical PolyGlot usage examples, many of which use `-bin` rather than `-out`.

If both `-out` and `-bin` are supplied, they should either:

- point to the same file, or
- only one of them should be set.

Supplying conflicting values should be treated as an error.

Use `-bin` if you want the CLI syntax to feel closer to older PolyGlot examples. Use `-out` if you prefer slightly clearer flag naming.

---

## 1.3 Build a book and a LevelDB index

```bash
polyglot make-book \
  -pgn games.pgn \
  -out book.bin \
  -leveldb games.idx \
  -min-game 1 \
  -max-ply 30
```

This command does everything the basic `make-book` flow does, but additionally builds a LevelDB database called `games.idx`.

That LevelDB database is intended to store:

- `game_<n>_data`
- position hash -> game ids
- `total_game_count`
- `pgn_filename`

Use this when you want not only the opening book, but also a searchable index that lets another application look up games by position hash and access header metadata efficiently.

This is especially useful if you want to build an offline import step that later supports fast runtime game lookup.

---

## 1.4 Build with compatibility seek offsets

```bash
polyglot make-book \
  -pgn games.pgn \
  -out book.bin \
  -leveldb games.idx \
  -seek-mode compat
```

In `compat` mode, the stored `last_stream_position` is intended to mimic the historical behavior where the seek position points immediately **after** the opening `[` of the first PGN tag line.

That means that if you later seek directly into the PGN file using that offset, the text you retrieve may start with something like:

```text
Event "Tournament"]
[Site "Amsterdam"]
...
```

rather than:

```text
[Event "Tournament"]
[Site "Amsterdam"]
...
```

If your retrieval logic uses `compat` mode and then passes the retrieved text to a strict PGN parser, you will usually need to prepend `[` before parsing.

Use `compat` mode if historical or downstream compatibility matters more than retrieval cleanliness.

---

## 1.5 Build with clean seek offsets

```bash
polyglot make-book \
  -pgn games.pgn \
  -out book.bin \
  -leveldb games.idx \
  -seek-mode clean
```

In `clean` mode, the stored `last_stream_position` points directly at the opening `[` of the first PGN tag line.

That means retrieval from the stored offset should begin with:

```text
[Event "Tournament"]
[Site "Amsterdam"]
...
```

This is generally easier to work with if you control both the indexing side and the retrieval side.

Use `clean` mode if you prefer simpler and more intuitive downstream parsing behavior and do not need to mimic historical quirks.

---

## 1.6 Store LevelDB position hash keys as hex

```bash
polyglot make-book \
  -pgn games.pgn \
  -out book.bin \
  -leveldb games.idx \
  -hash-key-format hex
```

This stores position-hash keys in LevelDB as hexadecimal text.

Use this if:

- you prefer fixed-width textual hash values
- your debugging workflow is easier with hex
- downstream tooling expects hex strings

Hex keys are often easier to visually compare when working with hash-oriented systems.

---

## 1.7 Store LevelDB position hash keys as decimal

```bash
polyglot make-book \
  -pgn games.pgn \
  -out book.bin \
  -leveldb games.idx \
  -hash-key-format decimal
```

This stores position-hash keys in LevelDB as decimal text.

Use this if:

- you want a simple string representation
- you do not care about hex formatting
- downstream logic already treats keys as plain textual numbers

Decimal text is usually the simplest representation when interoperability is more important than compact visual formatting.

---

## 1.8 Merge two books

```bash
polyglot merge-book \
  -in1 repertoire.bin \
  -in2 master.bin \
  -out combined.bin
```

This merges two PolyGlot books using classic priority semantics.

That means:

- `repertoire.bin` has priority
- if both books contain the same position key
- entries from `master.bin` for that key are skipped

This is **not** a statistical merge.

It does **not**:

- combine duplicate positions across inputs into a union of moves
- recalculate weights
- merge two books “intelligently”

Use this when you want one book to act as the authoritative source and the second book only to fill gaps.

---

## 1.9 Merge with default output name

```bash
polyglot merge-book \
  -in1 a.bin \
  -in2 b.bin
```

If `-out` is omitted, the default output file name is:

```text
out.bin
```

This is convenient for quick testing, but for real workflows you will usually want to provide a more explicit output file name.

---

## 1.10 Show help

```bash
polyglot help
```

Command-specific help:

```bash
polyglot make-book -h
polyglot merge-book -h
```

Use command-specific help if you only want the exact flags and notes for one command.

---

## 1.11 Show version

```bash
polyglot version
```

Use this when you want to verify which build of the CLI you are running, especially in automation, containers, or CI/CD pipelines.

---

# 2. High-level library usage

For most applications, the easiest way to use this project programmatically is through the `polyglot` package.

The `polyglot` package is intended to provide a simple, stable high-level API for the most common workflows:

- build a book
- merge books
- optionally build the LevelDB index

Start there unless you have a specific reason to use lower-level packages directly.

---

## 2.1 Build a book from Go

```go
package main

import (
	"log"

	"github.com/Toxaris-NL/polyglot/indexdb"
	"github.com/Toxaris-NL/polyglot/pgnscan"
	"github.com/Toxaris-NL/polyglot/polyglot"
)

func main() {
	res, err := polyglot.BuildBook(polyglot.BuildBookConfig{
		PGNPath:       "games.pgn",
		OutPath:       "book.bin",
		MinGame:       1,
		MaxPly:        30,
		LevelDBPath:   "games.idx",
		SeekMode:      pgnscan.SeekExactCompat,
		HashKeyFormat: indexdb.HashKeyDecimal,
	})
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("games=%d entries=%d leveldb=%v",
		res.GameCount, res.EntryCount, res.LevelDBMade)
}
```

Use this when your application wants a single high-level entry point that handles both book generation and optional indexing.

This is a good choice for:

- offline imports
- preprocessing pipelines
- batch generation jobs
- simple backend services

---

## 2.2 Build a book without LevelDB indexing

```go
package main

import (
	"log"

	"github.com/Toxaris-NL/polyglot/polyglot"
)

func main() {
	res, err := polyglot.BuildBook(polyglot.BuildBookConfig{
		PGNPath: "games.pgn",
		OutPath: "book.bin",
		MinGame: 1,
		MaxPly:  30,
	})
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("games=%d entries=%d", res.GameCount, res.EntryCount)
}
```

Use this when you only want the PolyGlot `.bin` file and do not need the additional LevelDB metadata/index database.

This is the simplest library integration path.

---

## 2.3 Merge books from Go

```go
package main

import (
	"log"

	"github.com/Toxaris-NL/polyglot/polyglot"
)

func main() {
	res, err := polyglot.MergeBooks(polyglot.MergeBooksConfig{
		In1Path: "repertoire.bin",
		In2Path: "master.bin",
		OutPath: "combined.bin",
	})
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("entries=%d skipped=%d", res.EntryCount, res.Skipped)
}
```

Use this when:

- you want to merge books programmatically
- you want the same priority semantics as the CLI
- you do not want to parse raw `.bin` files yourself

---

# 3. Low-level `poly` package usage

Use the `poly` package if you specifically need move packing/unpacking, UCI conversion, square conversion, or textual formatting of hashes.

Most users do **not** need this package directly unless they are implementing lower-level book or index logic.

---

## 3.1 Encode a UCI move into PolyGlot move format

```go
package main

import (
	"fmt"
	"log"

	"github.com/Toxaris-NL/polyglot/poly"
)

func main() {
	raw, err := poly.EncodeMoveUCI("e2e4")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(raw)
}
```

This converts a UCI move string into the 16-bit PolyGlot move encoding used inside `.bin` entries.

Use this when you need explicit control over PolyGlot move values.

---

## 3.2 Decode a PolyGlot move back to UCI

```go
package main

import (
	"fmt"
	"log"

	"github.com/Toxaris-NL/polyglot/poly"
)

func main() {
	raw, err := poly.EncodeMoveUCI("e2e4")
	if err != nil {
		log.Fatal(err)
	}

	uci, err := poly.DecodeMoveUCI(raw)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(uci)
}
```

Use this when debugging or when displaying raw book entries in a human-readable form.

---

## 3.3 Pack a promotion move manually

```go
package main

import (
	"fmt"
	"log"

	"github.com/Toxaris-NL/polyglot/poly"
)

func main() {
	from, err := poly.SquareToIndex("e7")
	if err != nil {
		log.Fatal(err)
	}
	to, err := poly.SquareToIndex("e8")
	if err != nil {
		log.Fatal(err)
	}

	raw, err := poly.PackMove(from, to, poly.PromoQueen)
	if err != nil {
		log.Fatal(err)
	}

	uci, err := poly.DecodeMoveUCI(raw)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(uci) // e7e8q
}
```

Use this when you need to construct a PolyGlot move from components rather than from a ready-made UCI string.

---

## 3.4 Convert squares to and from PolyGlot indices

```go
package main

import (
	"fmt"
	"log"

	"github.com/Toxaris-NL/polyglot/poly"
)

func main() {
	idx, err := poly.SquareToIndex("e4")
	if err != nil {
		log.Fatal(err)
	}

	sq, err := poly.IndexToSquare(idx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("idx=%d sq=%s\n", idx, sq)
}
```

Use this when implementing custom move encoding or inspecting internal square values.

---

## 3.5 Render position hashes as text

```go
package main

import (
	"fmt"

	"github.com/Toxaris-NL/polyglot/poly"
)

func main() {
	var hash uint64 = 123456789

	fmt.Println(poly.FormatHashKeyText(hash, poly.HashKeyTextDecimal))
	fmt.Println(poly.FormatHashKeyText(hash, poly.HashKeyTextHex))
}
```

Use this when building custom key strategies, debugging LevelDB contents, or comparing representations.

---

# 4. Working with the `book` package

Use the `book` package if you need direct control over `.bin` files.

This is appropriate if you want to inspect, manipulate, read, or write PolyGlot entries directly rather than going through the high-level `polyglot` API.

---

## 4.1 Read a PolyGlot book

```go
package main

import (
	"log"

	"github.com/Toxaris-NL/polyglot/book"
)

func main() {
	entries, err := book.Read("book.bin")
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("entries=%d", len(entries))
}
```

Use this when you want to inspect a generated book, build your own reporting around it, or feed the entries into another process.

---

## 4.2 Write a PolyGlot book

```go
package main

import (
	"log"

	"github.com/Toxaris-NL/polyglot/book"
)

func main() {
	entries := []book.Entry{
		{
			Key:    123,
			Move:   456,
			Weight: 10,
			Learn:  0,
		},
	}

	if err := book.Write("book.bin", entries); err != nil {
		log.Fatal(err)
	}
}
```

Use this when producing book entries from your own logic rather than from PGN import.

---

## 4.3 Merge books manually at the `.bin` level

```go
package main

import (
	"log"

	"github.com/Toxaris-NL/polyglot/book"
)

func main() {
	a, err := book.Read("a.bin")
	if err != nil {
		log.Fatal(err)
	}
	b, err := book.Read("b.bin")
	if err != nil {
		log.Fatal(err)
	}

	merged, skipped := book.MergePriority(a, b)

	if err := book.Write("merged.bin", merged); err != nil {
		log.Fatal(err)
	}

	log.Printf("merged=%d skipped=%d", len(merged), skipped)
}
```

Use this when you want the merge behavior but do not want or need the higher-level `polyglot.MergeBooks` wrapper.

---

# 5. Working with the `pgnscan` package

Use the `pgnscan` package when you need:

- raw game blocks
- extracted PGN headers
- exact or compatibility-oriented seek offsets
- a basis for your own retrieval/indexing logic

This package is useful if your application needs more than just book generation.

---

## 5.1 Scan games from a PGN file

```go
package main

import (
	"log"

	"github.com/Toxaris-NL/polyglot/pgnscan"
)

func main() {
	games, err := pgnscan.ReadGames("games.pgn")
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("games=%d", len(games))
}
```

Use this when you want raw game boundaries and metadata without necessarily generating a book.

---

## 5.2 Read seek offsets

```go
package main

import (
	"fmt"
	"log"

	"github.com/Toxaris-NL/polyglot/pgnscan"
)

func main() {
	games, err := pgnscan.ReadGames("games.pgn")
	if err != nil {
		log.Fatal(err)
	}

	if len(games) == 0 {
		return
	}

	g := games[0]

	fmt.Println("start offset:", g.StartOffset)
	fmt.Println("compat offset:", g.CompatOffset)
}
```

Use this when building or verifying your own retrieval logic.

---

## 5.3 Choose a seek offset explicitly

```go
package main

import (
	"fmt"
	"log"

	"github.com/Toxaris-NL/polyglot/pgnscan"
)

func main() {
	games, err := pgnscan.ReadGames("games.pgn")
	if err != nil {
		log.Fatal(err)
	}

	if len(games) == 0 {
		return
	}

	offset := pgnscan.SeekOffset(games[0], pgnscan.SeekExactCompat)
	fmt.Println(offset)
}
```

Use this when your application explicitly needs one seek mode or the other rather than using the high-level defaults.

---

# 6. Seek mode behavior

This is important if your application uses `game_<n>_data` from the LevelDB index and later seeks back into the original PGN file.

If you ignore the indexing mode, you may retrieve text in a form your parser does not expect.

---

## 6.1 `compat` mode

In this mode, `last_stream_position` points immediately **after** the opening `[` of the first tag line.

That means after seeking you may read content like:

```text
Event "My Event"]
[Site "Amsterdam"]
...
```

If you pass that directly into a strict PGN parser, it may reject the content or misinterpret it.

### Recommendation

When using `compat` mode:

- seek to the stored offset
- prepend `[` to the text before parsing if needed

Use this mode when you want historical behavior or compatibility with workflows that expect this quirk.

---

## 6.2 `clean` mode

In this mode, `last_stream_position` points directly at the actual `[` of the first tag line.

That means after seeking you should read content like:

```text
[Event "My Event"]
[Site "Amsterdam"]
...
```

This is simpler for newly built systems and easier to reason about.

### Recommendation

Use `clean` mode when:

- you control both indexing and retrieval
- you want simpler parsing
- you do not need to mimic historical seek behavior

---

# 7. LevelDB schema overview

When the LevelDB index is enabled, the database contains several classes of keys.

Understanding these keys is useful if another program will consume the index directly.

---

## 7.1 `game_<n>_data`

This key stores a pipe-separated string with the following fields:

1. White player name
2. White player Elo
3. Black player name
4. Black player Elo
5. Result
6. Date
7. Site
8. ECO
9. `last_stream_position`
10. Start FEN

Example key:

```text
game_42_data
```

Example value:

```text
Carlsen, Magnus|2855|Nepomniachtchi, Ian|2792|1-0|2021.11.26|Dubai|C88|182743|
```

If the game starts from the normal initial position, the FEN field is often empty.

Use this key when you need header-level metadata and the stored seek position for later retrieval.

---

## 7.2 Position hash keys

Each position hash key maps to a comma-separated list of game ids, including a trailing comma.

Example value:

```text
1,3,17,42,
```

Use these keys when you want to look up which games contain a particular position.

---

## 7.3 Metadata keys

The index also stores:

- `total_game_count`
- `pgn_filename`

Use these keys when you want basic index-level metadata without reading the entire database.

---

# 8. Suggested integration patterns

Most applications should not combine indexing, retrieval, querying, and runtime chess logic in one large block of code.

A cleaner architecture is usually better.

---

## 8.1 Offline import + runtime query pattern

A common architecture looks like this:

1. run an offline import step using `polyglot-go`
2. generate:
   - `book.bin`
   - `games.idx`
3. let your runtime service:
   - query LevelDB by position hash
   - retrieve matching game ids
   - inspect `game_<n>_data`
   - seek into the original PGN file only when needed

This pattern keeps generation/indexing separate from runtime querying and is usually easier to operate and test.

---

## 8.2 Book-only workflow

If your application only needs an opening book, keep things simple:

1. build `book.bin`
2. skip LevelDB entirely
3. use the `.bin` file wherever the book is needed

Use this if you do not need game lookup or PGN retrieval.

---

## 8.3 Custom retrieval workflow

If your application needs to retrieve PGN snippets or full games efficiently:

1. build the LevelDB index
2. store the original PGN file somewhere stable
3. decide whether your retrieval logic expects `compat` or `clean` offsets
4. implement PGN rehydration on top of `game_<n>_data` and seek offsets

Use this when your application needs runtime access to underlying games, not just the opening book.

---

# 9. Which package should I use?

This quick guide helps decide where to start.

---

## 9.1 Use `polyglot` if

- you want the simplest API
- you want to build books
- you want to merge books
- you want to optionally build the LevelDB index

This is the recommended starting point for most users.

---

## 9.2 Use `book` if

- you need direct `.bin` reading/writing
- you want your own merge workflow
- you want to inspect или manipulate raw PolyGlot entries

Use this if you need lower-level control over book files.

---

## 9.3 Use `poly` if

- you need move packing/unpacking
- you need UCI conversion helpers
- you need square/index conversion helpers
- you need formatted hash strings

Use this when implementing lower-level book or debugging utilities.

---

## 9.4 Use `pgnscan` if

- you need raw PGN blocks
- you need extracted headers
- you need clean vs compatibility seek offsets
- you are building your own retrieval or indexing logic

Use this when the PGN file itself is part of your runtime workflow.

---

## 9.5 Use `indexdb` if

- you want to build the LevelDB index separately
- you want finer control over indexing behavior
- you do not want to go through the high-level `polyglot` wrapper

Use this when you are composing your own pipeline from lower-level building blocks.

---

# 10. Common pitfalls

These are the things most likely to trip people up.

---

## 10.1 Expecting `merge-book` to recalculate weights

It does not.

The classic merge behavior is:

- input 1 wins
- overlapping input-2 entries are skipped

If you want a true union or a merge that recalculates weights, that should be implemented as a separate merge mode.

---

## 10.2 Mixing `compat` indexing with `clean` retrieval assumptions

If you build the index using `compat` mode but later assume the stored offset points at `[`, your retrieval logic may malfunction.

Always make sure the retrieval side knows which seek mode was used during indexing.

---

## 10.3 Forgetting that `-out` and `-bin` refer to the same thing

They should not be used with conflicting values.

If you use both, keep them identical.

---

## 10.4 Using lower-level packages too early

If your goal is simply to:

- build a book
- merge a book
- optionally build the LevelDB index

start with the `polyglot` package first.

Only drop down to `book`, `poly`, `pgnscan`, or `indexdb` when you actually need the extra control.

---

# 11. Minimal recommended workflows

If you just want a sensible starting point, use one of these.

---

## 11.1 CLI workflow

```bash
polyglot make-book \
  -pgn games.pgn \
  -out book.bin \
  -leveldb games.idx \
  -min-game 1 \
  -max-ply 30
```

This gives you:

- a PolyGlot opening book
- a LevelDB game/position index
- a practical default starting point

---

## 11.2 Library workflow

```go
res, err := polyglot.BuildBook(polyglot.BuildBookConfig{
	PGNPath:       "games.pgn",
	OutPath:       "book.bin",
	MinGame:       1,
	MaxPly:        30,
	LevelDBPath:   "games.idx",
	SeekMode:      pgnscan.SeekExactCompat,
	HashKeyFormat: indexdb.HashKeyDecimal,
})
```

This gives you the same practical outcome as the CLI while fitting naturally into an existing Go application.

---

# 12. Final advice

If you are new to the project:

1. start with the high-level `polyglot` API
2. use `make-book` from the CLI to validate the workflow
3. only move to lower-level packages when you know exactly what extra control you need

For most use cases, that will keep your integration simpler, more maintainable, and easier to explain to future you.

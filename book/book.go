package book

import (
    "encoding/binary"
    "fmt"
    "io"
    "os"
    "sort"
)

type Entry struct {
    Key    uint64
    Move   uint16
    Weight uint16
    Learn  uint32
}

func Read(path string) ([]Entry, error) {
    f, err := os.Open(path)
    if err != nil {
        return nil, err
    }
    defer f.Close()

    var entries []Entry
    var buf [16]byte

    for {
        _, err := io.ReadFull(f, buf[:])
        if err == io.EOF {
            break
        }
        if err == io.ErrUnexpectedEOF {
            return nil, fmt.Errorf("truncated polyglot book: %s", path)
        }
        if err != nil {
            return nil, err
        }

        entries = append(entries, Entry{
            Key:    binary.BigEndian.Uint64(buf[0:8]),
            Move:   binary.BigEndian.Uint16(buf[8:10]),
            Weight: binary.BigEndian.Uint16(buf[10:12]),
            Learn:  binary.BigEndian.Uint32(buf[12:16]),
        })
    }

    return entries, nil
}

func Write(path string, entries []Entry) error {
    sort.Slice(entries, func(i, j int) bool {
        if entries[i].Key != entries[j].Key {
            return entries[i].Key < entries[j].Key
        }
        if entries[i].Move != entries[j].Move {
            return entries[i].Move < entries[j].Move
        }
        if entries[i].Weight != entries[j].Weight {
            return entries[i].Weight < entries[j].Weight
        }
        return entries[i].Learn < entries[j].Learn
    })

    f, err := os.Create(path)
    if err != nil {
        return err
    }
    defer f.Close()

    var buf [16]byte
    for _, e := range entries {
        binary.BigEndian.PutUint64(buf[0:8], e.Key)
        binary.BigEndian.PutUint16(buf[8:10], e.Move)
        binary.BigEndian.PutUint16(buf[10:12], e.Weight)
        binary.BigEndian.PutUint32(buf[12:16], e.Learn)

        if _, err := f.Write(buf[:]); err != nil {
            return err
        }
    }

    return nil
}

// MergePriority reproduces classic PolyGlot merge-book semantics:
// input1 has priority; if a key exists in both books, entries from input2
// for that key are skipped rather than merged/reweighted.
func MergePriority(in1, in2 []Entry) (merged []Entry, skipped int) {
    i, j := 0, 0
    merged = make([]Entry, 0, len(in1)+len(in2))

    for i < len(in1) || j < len(in2) {
        switch {
        case i >= len(in1):
            merged = append(merged, in2[j])
            j++

        case j >= len(in2):
            merged = append(merged, in1[i])
            i++

        case in1[i].Key < in2[j].Key:
            merged = append(merged, in1[i])
            i++

        case in1[i].Key > in2[j].Key:
            merged = append(merged, in2[j])
            j++

        default:
            // Same position key: input1 wins, input2 skipped.
            skipped++
            j++
        }
    }

    return merged, skipped
}
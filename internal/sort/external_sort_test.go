package sort

import (
	"bytes"
	"os"
	"path/filepath"
	testingsort "sort"
	"testing"

	"md5-phone-system/internal/model"
)

func TestChunkRoundTrip(t *testing.T) {
	records := []model.Record{{Phone: 2}, {Phone: 1}}
	copy(records[0].MD5[:], []byte{2})
	copy(records[1].MD5[:], []byte{1})

	path := filepath.Join(t.TempDir(), "chunk.bin")
	if err := WriteChunk(path, records); err != nil {
		t.Fatal(err)
	}

	got, err := ReadChunk(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(records) {
		t.Fatalf("got %d records want %d", len(got), len(records))
	}
	for i := range records {
		if got[i] != records[i] {
			t.Fatalf("record %d mismatch: got %+v want %+v", i, got[i], records[i])
		}
	}
}

func TestExternalSortOrdersByMD5(t *testing.T) {
	records := []model.Record{{Phone: 3}, {Phone: 1}, {Phone: 2}, {Phone: 4}}
	copy(records[0].MD5[:], []byte{3})
	copy(records[1].MD5[:], []byte{1})
	copy(records[2].MD5[:], []byte{2})
	copy(records[3].MD5[:], []byte{4})

	input := filepath.Join(t.TempDir(), "input.bin")
	if err := WriteChunk(input, records); err != nil {
		t.Fatal(err)
	}

	tempDir := filepath.Join(t.TempDir(), "chunks")
	output := filepath.Join(t.TempDir(), "output.bin")
	if err := ExternalSort(input, tempDir, output, 2); err != nil {
		t.Fatal(err)
	}

	sortedRecords, err := ReadChunk(output)
	if err != nil {
		t.Fatal(err)
	}
	if len(sortedRecords) != len(records) {
		t.Fatalf("got %d records want %d", len(sortedRecords), len(records))
	}
	if !testingsort.SliceIsSorted(sortedRecords, func(i, j int) bool {
		return bytes.Compare(sortedRecords[i].MD5[:], sortedRecords[j].MD5[:]) < 0
	}) {
		t.Fatal("records are not sorted by md5")
	}

	entries, err := os.ReadDir(tempDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected temp dir cleanup, found %d entries", len(entries))
	}
}

package generator

import (
	"os"
	"testing"

	"md5-phone-system/internal/model"
)

func TestGenerateSequentialPhones(t *testing.T) {
	records, err := GenerateBatch(13800000000, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 3 {
		t.Fatalf("got %d", len(records))
	}
	if records[0].Phone != 13800000000 {
		t.Fatal("bad first phone")
	}
	if records[2].Phone != 13800000002 {
		t.Fatal("bad last phone")
	}
}

func TestWriteRecords(t *testing.T) {
	records, err := GenerateBatch(13800000000, 2)
	if err != nil {
		t.Fatal(err)
	}

	file, err := os.CreateTemp(t.TempDir(), "records-*.bin")
	if err != nil {
		t.Fatal(err)
	}
	file.Close()

	if err := WriteRecords(file.Name(), records); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() != int64(2*model.EncodedRecordSize) {
		t.Fatalf("unexpected file size: %d", info.Size())
	}
}

//go:build rocksdb

package sst

import (
	"crypto/md5"
	"path/filepath"
	"testing"

	"md5-phone-system/internal/config"
	"md5-phone-system/internal/db"
	"md5-phone-system/internal/model"
	sortpkg "md5-phone-system/internal/sort"
)

func TestBuildAndIngestSST(t *testing.T) {
	sortedPath := filepath.Join(t.TempDir(), "sorted.bin")
	sstPath := filepath.Join(t.TempDir(), "data.sst")
	dbPath := filepath.Join(t.TempDir(), "db")

	records := []model.Record{{Phone: 13800000000}, {Phone: 13800000001}}
	records[0].MD5 = md5.Sum([]byte("13800000000"))
	records[1].MD5 = md5.Sum([]byte("13800000001"))
	if err := sortpkg.WriteChunk(sortedPath, records); err != nil {
		t.Fatal(err)
	}

	if err := BuildSST(sortedPath, sstPath); err != nil {
		t.Fatal(err)
	}

	database, err := db.Open(dbPath, config.RocksDBConfig{Compression: "none", BlockCacheMB: 8, WriteBufferSizeMB: 8, BloomFilterBits: 10, TargetFileSizeBaseMB: 8})
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	if err := IngestSST(database, sstPath); err != nil {
		t.Fatal(err)
	}

	phone, ok, err := database.Get(records[0].MD5[:])
	if err != nil {
		t.Fatal(err)
	}
	if !ok || phone != "13800000000" {
		t.Fatalf("unexpected result ok=%v phone=%s", ok, phone)
	}
}

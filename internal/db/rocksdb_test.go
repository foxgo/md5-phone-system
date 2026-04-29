//go:build rocksdb

package db

import (
	"crypto/md5"
	"path/filepath"
	"testing"

	"md5-phone-system/internal/config"
)

func TestOpenPutGet(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "rocksdb")
	database, err := Open(dbPath, config.RocksDBConfig{
		BlockCacheMB:         8,
		WriteBufferSizeMB:    8,
		MaxBackgroundJobs:    2,
		Compression:          "none",
		BloomFilterBits:      10,
		TargetFileSizeBaseMB: 8,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	key := md5.Sum([]byte("13800000000"))
	if err := database.Put(key[:], 13800000000); err != nil {
		t.Fatal(err)
	}

	phone, ok, err := database.Get(key[:])
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("expected record")
	}
	if phone != "13800000000" {
		t.Fatalf("got %s", phone)
	}
}

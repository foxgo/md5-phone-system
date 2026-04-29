//go:build !rocksdb

package sst

import (
	"errors"

	"md5-phone-system/internal/db"
)

var errRocksDBDisabled = errors.New("rocksdb support not enabled; rebuild with -tags rocksdb or use Docker")

func BuildSST(sortedPath, sstPath string) error {
	return errRocksDBDisabled
}

func IngestSST(database *db.DB, sstPath string) error {
	return errRocksDBDisabled
}

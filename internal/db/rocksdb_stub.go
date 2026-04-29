//go:build !rocksdb

package db

import (
	"errors"

	"md5-phone-system/internal/config"
)

var errRocksDBDisabled = errors.New("rocksdb support not enabled; rebuild with -tags rocksdb or use Docker")

type DB struct{}

func Open(path string, cfg config.RocksDBConfig) (*DB, error) {
	return nil, errRocksDBDisabled
}

func (db *DB) Get(md5 []byte) (string, bool, error) {
	return "", false, errRocksDBDisabled
}

func (db *DB) Put(md5 []byte, phone uint64) error {
	return errRocksDBDisabled
}

func (db *DB) IngestSST(path string) error {
	return errRocksDBDisabled
}

func (db *DB) Close() error {
	return nil
}

//go:build !rocksdb

package main

import "errors"

var errRocksDBDisabled = errors.New("rocksdb support not enabled; rebuild with -tags rocksdb or use Docker")

func run(input, sstOutput, dbPath, configPath string) error {
	return errRocksDBDisabled
}

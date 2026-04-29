//go:build rocksdb

package main

import (
	"md5-phone-system/internal/config"
	"md5-phone-system/internal/db"
	"md5-phone-system/internal/sst"
)

func run(input, sstOutput, dbPath, configPath string) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}

	if err := sst.BuildSST(input, sstOutput); err != nil {
		return err
	}

	database, err := db.Open(dbPath, cfg.RocksDB)
	if err != nil {
		return err
	}
	defer database.Close()

	return sst.IngestSST(database, sstOutput)
}

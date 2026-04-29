//go:build rocksdb

package db

import (
	"encoding/binary"
	"errors"
	"fmt"
	"strconv"

	"github.com/linxGnu/grocksdb"

	"md5-phone-system/internal/config"
)

type DB struct {
	db           *grocksdb.DB
	readOptions  *grocksdb.ReadOptions
	writeOptions *grocksdb.WriteOptions
	options      *grocksdb.Options
	cache        *grocksdb.Cache
	filterPolicy *grocksdb.NativeFilterPolicy
	bbto         *grocksdb.BlockBasedTableOptions
}

func Open(path string, cfg config.RocksDBConfig) (*DB, error) {
	opts := grocksdb.NewDefaultOptions()
	opts.SetCreateIfMissing(true)
	if cfg.MaxBackgroundJobs > 0 {
		opts.SetMaxBackgroundJobs(cfg.MaxBackgroundJobs)
	}
	if cfg.WriteBufferSizeMB > 0 {
		opts.SetWriteBufferSize(uint64(cfg.WriteBufferSizeMB * 1024 * 1024))
	}
	if compression, err := parseCompression(cfg.Compression); err == nil {
		opts.SetCompression(compression)
	}
	if cfg.TargetFileSizeBaseMB > 0 {
		opts.SetTargetFileSizeBase(uint64(cfg.TargetFileSizeBaseMB * 1024 * 1024))
	}

	cache := grocksdb.NewLRUCache(uint64(max(cfg.BlockCacheMB, 1) * 1024 * 1024))
	filterPolicy := grocksdb.NewBloomFilter(float64(max(cfg.BloomFilterBits, 1)))
	bbto := grocksdb.NewDefaultBlockBasedTableOptions()
	bbto.SetBlockCache(cache)
	bbto.SetFilterPolicy(filterPolicy)
	bbto.SetWholeKeyFiltering(true)
	opts.SetBlockBasedTableFactory(bbto)

	dbHandle, err := grocksdb.OpenDb(opts, path)
	if err != nil {
		bbto.Destroy()
		filterPolicy.Destroy()
		cache.Destroy()
		opts.Destroy()
		return nil, err
	}

	return &DB{
		db:           dbHandle,
		readOptions:  grocksdb.NewDefaultReadOptions(),
		writeOptions: grocksdb.NewDefaultWriteOptions(),
		options:      opts,
		cache:        cache,
		filterPolicy: filterPolicy,
		bbto:         bbto,
	}, nil
}

func (db *DB) Get(md5 []byte) (string, bool, error) {
	slice, err := db.db.Get(db.readOptions, md5)
	if err != nil {
		return "", false, err
	}
	defer slice.Free()
	if !slice.Exists() {
		return "", false, nil
	}
	value := slice.Data()
	if len(value) != 8 {
		return "", false, errors.New("invalid phone payload length")
	}
	phone := binary.BigEndian.Uint64(value)
	return strconv.FormatUint(phone, 10), true, nil
}

func (db *DB) Put(md5 []byte, phone uint64) error {
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, phone)
	return db.db.Put(db.writeOptions, md5, buf)
}

func (db *DB) IngestSST(path string) error {
	ingestOptions := grocksdb.NewDefaultIngestExternalFileOptions()
	defer ingestOptions.Destroy()
	return db.db.IngestExternalFile([]string{path}, ingestOptions)
}

func (db *DB) Close() error {
	if db.db != nil {
		db.db.Close()
	}
	if db.readOptions != nil {
		db.readOptions.Destroy()
	}
	if db.writeOptions != nil {
		db.writeOptions.Destroy()
	}
	if db.bbto != nil {
		db.bbto.Destroy()
	}
	if db.filterPolicy != nil {
		db.filterPolicy.Destroy()
	}
	if db.cache != nil {
		db.cache.Destroy()
	}
	if db.options != nil {
		db.options.Destroy()
	}
	return nil
}

func parseCompression(value string) (grocksdb.CompressionType, error) {
	switch value {
	case "", "snappy":
		return grocksdb.SnappyCompression, nil
	case "none":
		return grocksdb.NoCompression, nil
	case "lz4":
		return grocksdb.LZ4Compression, nil
	case "zstd":
		return grocksdb.ZSTDCompression, nil
	default:
		return grocksdb.NoCompression, fmt.Errorf("unsupported compression %q", value)
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

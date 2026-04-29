//go:build rocksdb

package sst

import (
	"encoding/binary"

	"github.com/linxGnu/grocksdb"

	"md5-phone-system/internal/db"
	sortpkg "md5-phone-system/internal/sort"
)

func BuildSST(sortedPath, sstPath string) error {
	options := grocksdb.NewDefaultOptions()
	defer options.Destroy()
	envOptions := grocksdb.NewDefaultEnvOptions()
	defer envOptions.Destroy()

	writer := grocksdb.NewSSTFileWriter(envOptions, options)
	defer writer.Destroy()

	if err := writer.Open(sstPath); err != nil {
		return err
	}

	reader, err := sortpkg.NewRecordReader(sortedPath)
	if err != nil {
		return err
	}
	defer reader.Close()

	value := make([]byte, 8)
	for {
		record, ok, err := reader.Next()
		if err != nil {
			return err
		}
		if !ok {
			break
		}
		binary.BigEndian.PutUint64(value, record.Phone)
		if err := writer.Put(record.MD5[:], value); err != nil {
			return err
		}
	}

	return writer.Finish()
}

func IngestSST(database *db.DB, sstPath string) error {
	return database.IngestSST(sstPath)
}

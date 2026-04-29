package sort

import (
	"bufio"
	"io"
	"os"

	"md5-phone-system/internal/model"
)

type RecordReader struct {
	file   *os.File
	reader *bufio.Reader
	buf    []byte
}

func NewRecordReader(path string) (*RecordReader, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	return &RecordReader{
		file:   file,
		reader: bufio.NewReader(file),
		buf:    make([]byte, model.EncodedRecordSize),
	}, nil
}

func (r *RecordReader) Next() (model.Record, bool, error) {
	var record model.Record
	_, err := io.ReadFull(r.reader, r.buf)
	if err != nil {
		if err == io.EOF {
			return record, false, nil
		}
		if err == io.ErrUnexpectedEOF {
			return record, false, io.ErrUnexpectedEOF
		}
		return record, false, err
	}
	if err := record.Unmarshal(r.buf); err != nil {
		return record, false, err
	}
	return record, true, nil
}

func (r *RecordReader) Close() error {
	return r.file.Close()
}

func ReadChunk(path string) ([]model.Record, error) {
	reader, err := NewRecordReader(path)
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	var records []model.Record
	for {
		record, ok, err := reader.Next()
		if err != nil {
			return nil, err
		}
		if !ok {
			break
		}
		records = append(records, record)
	}
	return records, nil
}

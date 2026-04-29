package sort

import (
	"bufio"
	"os"

	"md5-phone-system/internal/model"
)

func WriteChunk(path string, records []model.Record) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	buf := make([]byte, model.EncodedRecordSize)
	for _, record := range records {
		if err := record.MarshalTo(buf); err != nil {
			return err
		}
		if _, err := writer.Write(buf); err != nil {
			return err
		}
	}
	return writer.Flush()
}

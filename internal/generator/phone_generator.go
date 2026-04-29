package generator

import (
	"bufio"
	"os"

	"md5-phone-system/internal/hash"
	"md5-phone-system/internal/model"
)

func GenerateBatch(start uint64, count int) ([]model.Record, error) {
	records := make([]model.Record, count)
	for i := 0; i < count; i++ {
		phone := start + uint64(i)
		records[i] = model.Record{
			MD5:   hash.SumPhone(hash.PhoneString(phone)),
			Phone: phone,
		}
	}
	return records, nil
}

func WriteRecords(path string, records []model.Record) error {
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

func GenerateToFile(start uint64, count, batchSize int, output string) error {
	file, err := os.Create(output)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	buf := make([]byte, model.EncodedRecordSize)
	for generated := 0; generated < count; generated += batchSize {
		remaining := count - generated
		currentBatchSize := batchSize
		if remaining < currentBatchSize {
			currentBatchSize = remaining
		}

		records, err := GenerateBatch(start+uint64(generated), currentBatchSize)
		if err != nil {
			return err
		}

		for _, record := range records {
			if err := record.MarshalTo(buf); err != nil {
				return err
			}
			if _, err := writer.Write(buf); err != nil {
				return err
			}
		}
	}

	return nil
}
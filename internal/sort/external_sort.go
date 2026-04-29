package sort

import (
	"bytes"
	"container/heap"
	"fmt"
	"os"
	"path/filepath"
	sortstd "sort"

	"md5-phone-system/internal/model"
)

type mergeItem struct {
	record model.Record
	index  int
}

type mergeHeap []mergeItem

func (h mergeHeap) Len() int { return len(h) }
func (h mergeHeap) Less(i, j int) bool {
	return bytes.Compare(h[i].record.MD5[:], h[j].record.MD5[:]) < 0
}
func (h mergeHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *mergeHeap) Push(x any) { *h = append(*h, x.(mergeItem)) }
func (h *mergeHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

func ExternalSort(inputPath, tempDir, outputPath string, recordsPerChunk int) error {
	if recordsPerChunk <= 0 {
		return fmt.Errorf("recordsPerChunk must be positive")
	}
	if err := os.MkdirAll(tempDir, 0o755); err != nil {
		return err
	}

	reader, err := NewRecordReader(inputPath)
	if err != nil {
		return err
	}
	defer reader.Close()

	var chunkPaths []string
	chunkIndex := 0
	for {
		records := make([]model.Record, 0, recordsPerChunk)
		for len(records) < recordsPerChunk {
			record, ok, err := reader.Next()
			if err != nil {
				return err
			}
			if !ok {
				break
			}
			records = append(records, record)
		}
		if len(records) == 0 {
			break
		}

		sortstd.Slice(records, func(i, j int) bool {
			return bytes.Compare(records[i].MD5[:], records[j].MD5[:]) < 0
		})

		chunkPath := filepath.Join(tempDir, fmt.Sprintf("chunk-%06d.bin", chunkIndex))
		if err := WriteChunk(chunkPath, records); err != nil {
			return err
		}
		chunkPaths = append(chunkPaths, chunkPath)
		chunkIndex++
	}

	if err := mergeChunks(chunkPaths, outputPath); err != nil {
		return err
	}

	for _, path := range chunkPaths {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func mergeChunks(chunkPaths []string, outputPath string) error {
	readers := make([]*RecordReader, 0, len(chunkPaths))
	defer func() {
		for _, reader := range readers {
			_ = reader.Close()
		}
	}()

	var h mergeHeap
	for i, path := range chunkPaths {
		reader, err := NewRecordReader(path)
		if err != nil {
			return err
		}
		readers = append(readers, reader)

		record, ok, err := reader.Next()
		if err != nil {
			return err
		}
		if ok {
			heap.Push(&h, mergeItem{record: record, index: i})
		}
	}
	heap.Init(&h)

	output, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer output.Close()

	buf := make([]byte, model.EncodedRecordSize)
	for h.Len() > 0 {
		item := heap.Pop(&h).(mergeItem)
		if err := item.record.MarshalTo(buf); err != nil {
			return err
		}
		if _, err := output.Write(buf); err != nil {
			return err
		}

		nextRecord, ok, err := readers[item.index].Next()
		if err != nil {
			return err
		}
		if ok {
			heap.Push(&h, mergeItem{record: nextRecord, index: item.index})
		}
	}

	return nil
}

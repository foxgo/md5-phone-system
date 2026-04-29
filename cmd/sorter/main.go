package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	sortpkg "md5-phone-system/internal/sort"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "MD5 Phone System sorter\n\n")
		fmt.Fprintf(flag.CommandLine.Output(), "对固定宽度记录执行 external sort。\n\n")
		fmt.Fprintf(flag.CommandLine.Output(), "Usage:\n  %s -input <file> -temp-dir <dir> -output <file> [-records-per-chunk <n>]\n\n", os.Args[0])
		fmt.Fprintf(flag.CommandLine.Output(), "Flags:\n")
		flag.PrintDefaults()
	}

	input := flag.String("input", "", "input file path")
	tempDir := flag.String("temp-dir", "", "temporary chunk directory")
	output := flag.String("output", "", "sorted output file path")
	recordsPerChunk := flag.Int("records-per-chunk", 100000, "records per chunk")
	flag.Parse()

	if *input == "" || *tempDir == "" || *output == "" {
		flag.Usage()
		log.Fatal("input, temp-dir, and output are required")
	}

	if err := sortpkg.ExternalSort(*input, *tempDir, *output, *recordsPerChunk); err != nil {
		log.Fatal(err)
	}
}

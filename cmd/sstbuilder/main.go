package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "MD5 Phone System sstbuilder\n\n")
		fmt.Fprintf(flag.CommandLine.Output(), "从有序记录构建 SST 并导入 RocksDB。\n\n")
		fmt.Fprintf(flag.CommandLine.Output(), "Usage:\n  %s -input <file> -sst-output <file> -db-path <dir> [-config <file>]\n\n", os.Args[0])
		fmt.Fprintf(flag.CommandLine.Output(), "Flags:\n")
		flag.PrintDefaults()
	}

	input := flag.String("input", "", "sorted input file path")
	sstOutput := flag.String("sst-output", "", "sst output path")
	dbPath := flag.String("db-path", "", "rocksdb data path")
	configPath := flag.String("config", "configs/rocksdb.yaml", "config file path")
	flag.Parse()

	if *input == "" || *sstOutput == "" || *dbPath == "" {
		flag.Usage()
		log.Fatal("input, sst-output, and db-path are required")
	}

	if err := run(*input, *sstOutput, *dbPath, *configPath); err != nil {
		log.Fatal(err)
	}
}

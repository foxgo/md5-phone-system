package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"md5-phone-system/internal/generator"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "MD5 Phone System generator\n\n")
		fmt.Fprintf(flag.CommandLine.Output(), "生成固定宽度二进制记录文件。\n\n")
		fmt.Fprintf(flag.CommandLine.Output(), "Usage:\n  %s -start-phone <phone> -count <n> -output <file> [-batch-size <n>]\n\n", os.Args[0])
		fmt.Fprintf(flag.CommandLine.Output(), "Flags:\n")
		flag.PrintDefaults()
	}

	startPhone := flag.Uint64("start-phone", 13800000000, "start phone number")
	count := flag.Int("count", 0, "number of records to generate")
	output := flag.String("output", "", "output file path")
	batchSize := flag.Int("batch-size", 100000, "records per batch")
	flag.Parse()

	if *count <= 0 || *output == "" {
		flag.Usage()
		log.Fatal("count and output are required")
	}

	if err := generator.GenerateToFile(*startPhone, *count, *batchSize, *output); err != nil {
		log.Fatal(err)
	}
}

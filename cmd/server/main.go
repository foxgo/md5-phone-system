package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"md5-phone-system/internal/config"
	"md5-phone-system/internal/db"
	serverpkg "md5-phone-system/internal/server"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "MD5 Phone System server\n\n")
		fmt.Fprintf(flag.CommandLine.Output(), "启动 Hertz 查询服务，提供 /query 接口。\n\n")
		fmt.Fprintf(flag.CommandLine.Output(), "Usage:\n  %s -db-path <dir> [-config <file>] [-addr <listen>]\n\n", os.Args[0])
		fmt.Fprintf(flag.CommandLine.Output(), "Flags:\n")
		flag.PrintDefaults()
	}

	configPath := flag.String("config", "configs/rocksdb.yaml", "config file path")
	dbPath := flag.String("db-path", "", "rocksdb data path")
	addr := flag.String("addr", "", "listen address override")
	flag.Parse()

	if *dbPath == "" {
		flag.Usage()
		log.Fatal("db-path is required")
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatal(err)
	}

	listenAddr := cfg.Server.Addr
	if *addr != "" {
		listenAddr = *addr
	}

	database, err := db.Open(*dbPath, cfg.RocksDB)
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	h := serverpkg.NewServer(listenAddr, database)
	h.Spin()
}

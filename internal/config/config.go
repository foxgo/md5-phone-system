package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server  ServerConfig  `yaml:"server"`
	Sort    SortConfig    `yaml:"sort"`
	Work    WorkConfig    `yaml:"work"`
	RocksDB RocksDBConfig `yaml:"rocksdb"`
}

type ServerConfig struct {
	Addr string `yaml:"addr"`
}

type SortConfig struct {
	RecordsPerChunk int `yaml:"records_per_chunk"`
}

type WorkConfig struct {
	BatchSize int `yaml:"batch_size"`
}

type RocksDBConfig struct {
	BlockCacheMB         int    `yaml:"block_cache_mb"`
	WriteBufferSizeMB    int    `yaml:"write_buffer_size_mb"`
	MaxBackgroundJobs    int    `yaml:"max_background_jobs"`
	Compression          string `yaml:"compression"`
	BloomFilterBits      int    `yaml:"bloom_filter_bits"`
	TargetFileSizeBaseMB int    `yaml:"target_file_size_base_mb"`
}

func Load(path string) (Config, error) {
	var cfg Config
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}
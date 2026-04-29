#!/usr/bin/env bash
set -euo pipefail

if [ "$#" -ne 4 ]; then
  echo "usage: $0 <start_phone> <count> <work_dir> <db_dir>" >&2
  exit 1
fi

START_PHONE="$1"
COUNT="$2"
WORK_DIR="$3"
DB_DIR="$4"

mkdir -p "$WORK_DIR" "$DB_DIR"

RAW_FILE="$WORK_DIR/raw.bin"
SORTED_FILE="$WORK_DIR/sorted.bin"
SST_FILE="$WORK_DIR/data.sst"
CHUNK_DIR="$WORK_DIR/chunks"

rm -f "$RAW_FILE" "$SORTED_FILE" "$SST_FILE"
rm -rf "$CHUNK_DIR"
mkdir -p "$CHUNK_DIR"

go run ./cmd/generator -start-phone "$START_PHONE" -count "$COUNT" -output "$RAW_FILE"
go run ./cmd/sorter -input "$RAW_FILE" -temp-dir "$CHUNK_DIR" -output "$SORTED_FILE" -records-per-chunk 1000
go run -tags rocksdb ./cmd/sstbuilder -input "$SORTED_FILE" -sst-output "$SST_FILE" -db-path "$DB_DIR" -config configs/rocksdb.yaml

echo "pipeline complete"
echo "next: go run -tags rocksdb ./cmd/server -config configs/rocksdb.yaml -db-path $DB_DIR -addr :8080"

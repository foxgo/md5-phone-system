# MD5 Phone System Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a real end-to-end MD5 → phone lookup system in Go with Hertz and RocksDB, including generator, external sorter, SST builder/ingest, HTTP query service, and Docker-based runtime.

**Architecture:** Use a single Go module with four CLI entrypoints under `cmd/` and reusable logic under `internal/`. Records flow through a fixed pipeline: generator writes fixed-width binary records, sorter performs external sort into globally ordered data, sstbuilder converts sorted records into RocksDB SST files and ingests them, and server exposes a Hertz HTTP query API over the loaded database.

**Tech Stack:** Go, CloudWeGo Hertz, RocksDB Go binding, Docker, docker-compose, YAML config

---

## Preconditions

- The repository currently has no Go code; create files exactly at the paths below.
- Keep the first iteration focused on a small dataset that proves the full pipeline.
- Prefer fixed-width binary records (`16-byte md5 + 8-byte phone`) everywhere except HTTP JSON responses.
- Do not optimize for 10^9 records in code structure beyond chunking, streaming, and parameterization.
- Because the directory is not yet a git repo, run `git init` before the first commit if commits are desired.

### Task 1: Initialize module and project skeleton

**Files:**
- Create: `go.mod`
- Create: `go.sum`
- Create: `cmd/generator/main.go`
- Create: `cmd/sorter/main.go`
- Create: `cmd/sstbuilder/main.go`
- Create: `cmd/server/main.go`
- Create: `internal/model/record.go`
- Create: `internal/hash/md5.go`
- Create: `internal/config/config.go`
- Create: `configs/rocksdb.yaml`

**Step 1: Write the failing smoke test**

Create `internal/model/record_test.go` with a compile-targeted test:

```go
package model

import "testing"

func TestRecordBinarySize(t *testing.T) {
	var r Record
	if got := r.Size(); got != 24 {
		t.Fatalf("expected 24 bytes, got %d", got)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/model -v`
Expected: FAIL because `Record` and `Size` do not exist.

**Step 3: Write minimal implementation**

- Initialize module, for example `module md5-phone-system`
- Add `Record` with fields:

```go
type Record struct {
	MD5   [16]byte
	Phone uint64
}

func (Record) Size() int { return 24 }
```

- Add placeholder `main.go` files that parse flags and return a clear `todo` error until later tasks fill them in.
- Add `internal/hash/md5.go` with a helper:

```go
func SumPhone(phone string) [16]byte
```

- Add `internal/config/config.go` with structs mapping to `configs/rocksdb.yaml`.

**Step 4: Run test to verify it passes**

Run: `go test ./internal/model -v`
Expected: PASS

**Step 5: Commit**

Run:

```bash
git init
git add go.mod go.sum cmd internal configs
git commit -m "chore: initialize md5 phone project skeleton"
```

### Task 2: Implement record binary encoding helpers

**Files:**
- Modify: `internal/model/record.go`
- Create: `internal/model/record_test.go`

**Step 1: Write the failing tests**

Add tests for round-trip binary encoding:

```go
func TestRecordMarshalUnmarshal(t *testing.T) {
	want := Record{Phone: 13800000000}
	copy(want.MD5[:], []byte{1, 2, 3, 4})

	buf := make([]byte, 24)
	want.MarshalTo(buf)

	var got Record
	if err := got.Unmarshal(buf); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("got %+v want %+v", got, want)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/model -v`
Expected: FAIL because marshal helpers are missing.

**Step 3: Write minimal implementation**

Implement:

```go
func (r Record) MarshalTo(dst []byte)
func (r *Record) Unmarshal(src []byte) error
```

Requirements:
- Use first 16 bytes for MD5
- Use little-endian or big-endian consistently for phone; document choice in code names, not comments
- Return an error if buffer length is not 24

**Step 4: Run test to verify it passes**

Run: `go test ./internal/model -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/model/record.go internal/model/record_test.go
git commit -m "feat: add binary record serialization"
```

### Task 3: Implement generator for phone → MD5 records

**Files:**
- Create: `internal/generator/phone_generator.go`
- Create: `internal/generator/phone_generator_test.go`
- Modify: `cmd/generator/main.go`
- Modify: `internal/hash/md5.go`

**Step 1: Write the failing tests**

Create tests for deterministic generation:

```go
func TestGenerateSequentialPhones(t *testing.T) {
	records, err := GenerateBatch(13800000000, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 3 { t.Fatalf("got %d", len(records)) }
	if records[0].Phone != 13800000000 { t.Fatal("bad first phone") }
	if records[2].Phone != 13800000002 { t.Fatal("bad last phone") }
}
```

Add a file-output test that writes records and reads back exact byte count.

**Step 2: Run test to verify it fails**

Run: `go test ./internal/generator -v`
Expected: FAIL because generator functions do not exist.

**Step 3: Write minimal implementation**

Implement:

```go
func GenerateBatch(start uint64, count int) ([]model.Record, error)
func WriteRecords(path string, records []model.Record) error
```

`cmd/generator/main.go` must support flags such as:
- `-start-phone`
- `-count`
- `-output`
- `-batch-size`

The command should stream batches to disk rather than holding the entire dataset when count is large.

**Step 4: Run tests to verify they pass**

Run: `go test ./internal/generator -v`
Expected: PASS

**Step 5: Manual smoke check**

Run: `go run ./cmd/generator -start-phone 13800000000 -count 10 -output /tmp/raw.bin`
Expected: file created with size `10 * 24 = 240` bytes.

**Step 6: Commit**

```bash
git add internal/generator internal/hash/md5.go cmd/generator/main.go
git commit -m "feat: generate md5 phone binary records"
```

### Task 4: Implement chunk read/write helpers for sorting

**Files:**
- Create: `internal/sort/chunk_reader.go`
- Create: `internal/sort/chunk_writer.go`
- Create: `internal/sort/chunk_io_test.go`

**Step 1: Write the failing tests**

Add round-trip tests for writing a slice of `model.Record` to a chunk file and reading it back exactly.

**Step 2: Run test to verify it fails**

Run: `go test ./internal/sort -run TestChunk -v`
Expected: FAIL because chunk helpers do not exist.

**Step 3: Write minimal implementation**

Implement:

```go
func WriteChunk(path string, records []model.Record) error
func ReadChunk(path string) ([]model.Record, error)
```

Also add a streaming reader abstraction if it simplifies later merge work:

```go
type RecordReader struct { ... }
func NewRecordReader(path string) (*RecordReader, error)
func (r *RecordReader) Next() (model.Record, bool, error)
```

**Step 4: Run test to verify it passes**

Run: `go test ./internal/sort -run TestChunk -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/sort/chunk_reader.go internal/sort/chunk_writer.go internal/sort/chunk_io_test.go
git commit -m "feat: add sorting chunk io helpers"
```

### Task 5: Implement external sort with chunk sort and k-way merge

**Files:**
- Create: `internal/sort/external_sort.go`
- Create: `internal/sort/external_sort_test.go`
- Modify: `cmd/sorter/main.go`

**Step 1: Write the failing tests**

Add tests for:
- Sorting an unsorted binary input into ordered output by MD5 bytes
- Sorting input larger than one chunk size so multiple chunk files are created
- Preserving all records in output

Example assertion:

```go
func TestExternalSortOrdersByMD5(t *testing.T) {
	// create raw file with shuffled records
	// run sorter with tiny chunk size
	// assert output file is globally ordered
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/sort -run TestExternalSort -v`
Expected: FAIL because sorter is not implemented.

**Step 3: Write minimal implementation**

Implement:

```go
func ExternalSort(inputPath, tempDir, outputPath string, recordsPerChunk int) error
```

Requirements:
- Read fixed-size records from input
- Sort each chunk using bytewise compare on `Record.MD5`
- Write sorted chunk files to temp dir
- Merge chunk files using a min-heap
- Clean up temp chunk files after success

`cmd/sorter/main.go` flags:
- `-input`
- `-temp-dir`
- `-output`
- `-records-per-chunk`

**Step 4: Run test to verify it passes**

Run: `go test ./internal/sort -run TestExternalSort -v`
Expected: PASS

**Step 5: Manual smoke check**

Run:

```bash
go run ./cmd/sorter -input /tmp/raw.bin -temp-dir /tmp/chunks -output /tmp/sorted.bin -records-per-chunk 3
```

Expected: output file exists and can be verified ordered by a small helper test.

**Step 6: Commit**

```bash
git add internal/sort/external_sort.go internal/sort/external_sort_test.go cmd/sorter/main.go
git commit -m "feat: add external sort pipeline"
```

### Task 6: Implement RocksDB config and open/query helpers

**Files:**
- Create: `internal/db/rocksdb.go`
- Create: `internal/db/rocksdb_test.go`
- Modify: `internal/config/config.go`
- Modify: `configs/rocksdb.yaml`

**Step 1: Write the failing tests**

Add tests that:
- Load YAML config successfully
- Open a temporary RocksDB database
- Put one known key/value pair and read it back

If the binding makes unit tests awkward, write an integration-style test guarded by Docker/CGO availability and keep a narrow config-loader unit test.

**Step 2: Run test to verify it fails**

Run: `go test ./internal/db -v`
Expected: FAIL because DB wrapper does not exist.

**Step 3: Write minimal implementation**

Implement wrappers such as:

```go
type DB struct { ... }
func Open(path string, cfg config.RocksDBConfig) (*DB, error)
func (db *DB) Get(md5 []byte) (string, bool, error)
func (db *DB) Put(md5 []byte, phone uint64) error
func (db *DB) Close() error
```

Requirements:
- Configure bloom filter, block cache, compression, and write buffer size from YAML
- Store phone as 8-byte binary or ASCII string; prefer 8-byte binary for consistency
- Convert to string only at HTTP boundary

**Step 4: Run test to verify it passes**

Run: `go test ./internal/db -v`
Expected: PASS in Docker build env.

**Step 5: Commit**

```bash
git add internal/db/rocksdb.go internal/db/rocksdb_test.go internal/config/config.go configs/rocksdb.yaml
git commit -m "feat: add rocksdb wrapper and config"
```

### Task 7: Implement SST builder and ingest flow

**Files:**
- Create: `internal/sst/sst_writer.go`
- Create: `internal/sst/sst_writer_test.go`
- Modify: `internal/db/rocksdb.go`
- Modify: `cmd/sstbuilder/main.go`

**Step 1: Write the failing tests**

Add an integration test that:
- Creates a sorted binary input file
- Builds an SST file from it
- Ingests the SST into a temp RocksDB instance
- Reads back at least one known key successfully

**Step 2: Run test to verify it fails**

Run: `go test ./internal/sst -v`
Expected: FAIL because SST builder is missing.

**Step 3: Write minimal implementation**

Implement:

```go
func BuildSST(sortedPath, sstPath string) error
func IngestSST(db *db.DB, sstPath string) error
```

`cmd/sstbuilder/main.go` flags:
- `-input`
- `-sst-output`
- `-db-path`
- `-config`

Requirements:
- Input must already be sorted by MD5
- Write keys in strictly increasing order
- Use RocksDB SST file writer / ingest API provided by binding

**Step 4: Run test to verify it passes**

Run: `go test ./internal/sst -v`
Expected: PASS in Docker build env.

**Step 5: Manual smoke check**

Run:

```bash
go run ./cmd/sstbuilder -input /tmp/sorted.bin -sst-output /tmp/data.sst -db-path /tmp/md5db -config configs/rocksdb.yaml
```

Expected: DB path created and at least one record queryable with a tiny helper or later server task.

**Step 6: Commit**

```bash
git add internal/sst/sst_writer.go internal/sst/sst_writer_test.go internal/db/rocksdb.go cmd/sstbuilder/main.go
git commit -m "feat: add sst build and ingest pipeline"
```

### Task 8: Implement Hertz HTTP query API

**Files:**
- Create: `internal/api/handler.go`
- Create: `internal/api/handler_test.go`
- Create: `internal/server/hertz_server.go`
- Modify: `cmd/server/main.go`

**Step 1: Write the failing tests**

Add handler tests for:
- Valid md5 and found record → `200` with phone string
- Valid md5 and missing record → `404`
- Invalid md5 length/hex → `400`

Example assertion:

```go
func TestQueryHandlerInvalidMD5(t *testing.T) {
	// issue request GET /query?md5=bad
	// assert status code 400
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/api -v`
Expected: FAIL because server and handler are missing.

**Step 3: Write minimal implementation**

Implement:

```go
func QueryHandler(store QueryStore) app.HandlerFunc
func NewServer(addr string, store QueryStore) *server.Hertz
```

Requirements:
- Decode `md5` from 32-char hex to 16 bytes
- Query RocksDB wrapper
- Return JSON:
  - `{"phone":"13800000000"}` on hit
  - `{"error":"not found"}` on miss
  - `{"error":"invalid md5"}` on bad input

`cmd/server/main.go` flags:
- `-config`
- `-db-path`
- `-addr`

**Step 4: Run test to verify it passes**

Run: `go test ./internal/api -v`
Expected: PASS

**Step 5: Manual smoke check**

Run:

```bash
go run ./cmd/server -config configs/rocksdb.yaml -db-path /tmp/md5db -addr :8080
curl "http://127.0.0.1:8080/query?md5=<known-md5>"
```

Expected: JSON response with phone string.

**Step 6: Commit**

```bash
git add internal/api internal/server cmd/server/main.go
git commit -m "feat: add hertz query service"
```

### Task 9: Add Dockerfile and docker-compose runtime

**Files:**
- Create: `Dockerfile`
- Create: `docker-compose.yml`
- Create: `scripts/pipeline.sh`

**Step 1: Write the failing smoke check**

Define a manual validation target:
- `docker compose build` should complete successfully
- `docker compose up server` should start the HTTP service

**Step 2: Run build to verify it fails**

Run: `docker compose build`
Expected: FAIL because Docker assets do not exist.

**Step 3: Write minimal implementation**

Requirements:
- Use a build image with Go and RocksDB development libraries
- Build project binaries inside container
- Provide a service that runs `server`
- Mount local `configs/` and data directories
- Add optional commands or services for `generator`, `sorter`, `sstbuilder`

`scripts/pipeline.sh` should chain the happy-path example:

```bash
./scripts/pipeline.sh 13800000000 1000 /data/work /data/db
```

It should:
1. generate raw file
2. sort raw file
3. build+ingest SST
4. print next command to start server

**Step 4: Run build to verify it passes**

Run: `docker compose build`
Expected: PASS

**Step 5: Manual smoke check**

Run:

```bash
docker compose run --rm generator
docker compose run --rm sorter
docker compose run --rm sstbuilder
docker compose up server
```

Expected: all commands succeed and server starts.

**Step 6: Commit**

```bash
git add Dockerfile docker-compose.yml scripts/pipeline.sh
git commit -m "feat: add dockerized runtime workflow"
```

### Task 10: Add end-to-end verification tests

**Files:**
- Create: `tests/e2e/pipeline_test.go`
- Modify: `scripts/pipeline.sh`

**Step 1: Write the failing test**

Create an integration test that:
- Generates a small dataset
- Sorts it
- Builds and ingests SST
- Opens DB and verifies one known key

If HTTP can be started cheaply in-process, extend it to perform one real `/query` request too.

**Step 2: Run test to verify it fails**

Run: `go test ./tests/e2e -v`
Expected: FAIL because the pipeline is not fully wired.

**Step 3: Write minimal implementation**

Wire together already-built components without adding new abstractions. Reuse the exact public functions exposed by prior tasks.

**Step 4: Run test to verify it passes**

Run: `go test ./tests/e2e -v`
Expected: PASS in Docker build env.

**Step 5: Commit**

```bash
git add tests/e2e/pipeline_test.go scripts/pipeline.sh
git commit -m "test: add end-to-end pipeline verification"
```

### Task 11: Add benchmark helper and usage docs

**Files:**
- Create: `scripts/benchmark.sh`
- Create: `README.md`

**Step 1: Write the failing smoke check**

Manual expectation:
- README includes exact commands to run the pipeline and server
- benchmark script accepts host and duration arguments

**Step 2: Run verification to confirm missing docs**

Run: `ls README.md scripts/benchmark.sh`
Expected: missing files.

**Step 3: Write minimal implementation**

`README.md` should include:
- project purpose
- architecture diagram in text
- exact local and Docker commands
- example `/query` request
- note that first release validates small-scale functionality, not tuned billion-scale benchmarks

`scripts/benchmark.sh` should wrap `wrk` with flags like:

```bash
./scripts/benchmark.sh http://127.0.0.1:8080/query?md5=<known-md5> 30s
```

**Step 4: Run smoke verification**

Run:

```bash
bash scripts/benchmark.sh "http://127.0.0.1:8080/query?md5=test" 5s
```

Expected: wrapper prints and executes a `wrk` command.

**Step 5: Commit**

```bash
git add README.md scripts/benchmark.sh
git commit -m "docs: add usage guide and benchmark helper"
```

## Final verification checklist

Run all of the following before calling the project done:

```bash
go test ./...
docker compose build
docker compose run --rm generator
docker compose run --rm sorter
docker compose run --rm sstbuilder
docker compose up -d server
curl "http://127.0.0.1:8080/query?md5=<known-md5>"
```

Expected results:
- unit/integration tests pass
- containers build successfully
- full data pipeline completes on a small dataset
- server answers valid requests correctly
- invalid md5 returns 400
- missing md5 returns 404

## Implementation notes

- Keep APIs small and explicit; do not introduce extra interfaces unless they are needed for a test seam.
- Prefer streaming file IO over reading whole files where practical.
- Store phone values as binary until the JSON response boundary.
- Keep record ordering logic centralized in one comparison helper to avoid sort/merge drift.
- If RocksDB tests are hard to run on the host, make Docker the canonical environment and document that clearly in README.

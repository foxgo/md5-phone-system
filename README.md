# MD5 Phone System

一个基于 Go + Hertz + RocksDB 的 MD5 → 手机号查询系统，包含数据生成、外部排序、SST 构建、RocksDB 导入与 HTTP 查询服务。

## 架构

```text
generator -> sorter -> sstbuilder -> RocksDB -> Hertz /query
```

- `cmd/generator`：生成固定宽度二进制记录
- `cmd/sorter`：对记录做 external sort
- `cmd/sstbuilder`：从有序记录构建 SST 并导入 RocksDB
- `cmd/server`：提供 `GET /query?md5=<32hex>` 查询接口

## 已验证能力

当前版本已经实际验证：

- `docker compose build` 可成功构建
- `generator -> sorter -> sstbuilder -> server` 全链路可运行
- 命中查询返回 `200`
- 未命中查询返回 `404`
- 非法 md5 返回 `400`

## 本地开发

不带 RocksDB tag 时，可以运行生成、排序和 API 层非 RocksDB 测试：

```bash
go test ./internal/model ./internal/generator ./internal/sort ./internal/api ./tests/e2e -v
go run ./cmd/generator -start-phone 13800000000 -count 10 -output /tmp/raw.bin
go run ./cmd/sorter -input /tmp/raw.bin -temp-dir /tmp/chunks -output /tmp/sorted.bin -records-per-chunk 3
```

## Docker 方式

Docker 是 RocksDB 的标准运行方式。

### 构建镜像

```bash
docker compose build
```

### 逐步运行

```bash
docker compose run --rm generator
docker compose run --rm sorter
docker compose run --rm sstbuilder
docker compose up -d server
```

### 一键跑主链路

```bash
bash scripts/pipeline.sh 13800000000 1000 ./data/work ./data/db
```

然后启动服务：

```bash
docker compose up -d server
```

停止服务：

```bash
docker compose down
```

## 脚本参数说明

### `scripts/pipeline.sh`

用途：本地串联执行 `generator -> sorter -> sstbuilder`。

```bash
bash scripts/pipeline.sh <start_phone> <count> <work_dir> <db_dir>
```

参数：

- `start_phone`：起始手机号，例如 `13800000000`
- `count`：生成记录数，例如 `1000`
- `work_dir`：中间文件目录，会产生 `raw.bin`、`sorted.bin`、`data.sst`、`chunks/`
- `db_dir`：RocksDB 数据目录

示例：

```bash
bash scripts/pipeline.sh 13800000000 1000 ./data/work ./data/db
```

说明：

- 脚本会清理并重建 `work_dir` 下的中间产物
- `sstbuilder` 通过 `go run -tags rocksdb` 执行，要求本机具备 RocksDB 开发环境；如果只想走标准方式，优先使用 Docker

### `scripts/benchmark.sh`

用途：对查询接口执行 `wrk` 压测。

```bash
bash scripts/benchmark.sh <url> [duration]
```

参数：

- `url`：完整查询地址，例如 `http://127.0.0.1:8080/query?md5=<32位md5>`
- `duration`：压测时长，可选，默认 `30s`

示例：

```bash
bash scripts/benchmark.sh "http://127.0.0.1:8080/query?md5=<32位md5>" 30s
```

说明：

- 运行前需要本机已安装 `wrk`
- 当前脚本固定使用 `4` 线程、`100` 连接

## 命令行 help

可以直接查看各入口命令的用法：

```bash
go run ./cmd/generator -h
go run ./cmd/sorter -h
go run ./cmd/server -h
go run ./cmd/sstbuilder -h
```

其中：

- `generator`：生成固定宽度二进制记录
- `sorter`：对记录做 external sort
- `server`：启动查询服务
- `sstbuilder`：构建 SST 并导入 RocksDB

说明：

- `go run ./cmd/sstbuilder -h` 现在可以在宿主机直接查看 help，不再要求本机先装 RocksDB 头文件
- 真正执行 `sstbuilder` 仍然需要 `-tags rocksdb` 和可用的 RocksDB 环境；标准运行方式仍然是 Docker

## 查询示例

先计算一个手机号的 MD5，例如 `13800000000`：

```bash
python3 - <<'PY'
import hashlib
print(hashlib.md5(b'13800000000').hexdigest())
PY
```

然后请求：

```bash
curl "http://127.0.0.1:8080/query?md5=<32位md5>"
```

命中返回：

```json
{"phone":"13800000000"}
```

未命中返回：

```json
{"error":"not found"}
```

非法参数返回：

```json
{"error":"invalid md5"}
```

## Benchmark

```bash
bash scripts/benchmark.sh "http://127.0.0.1:8080/query?md5=<32位md5>" 30s
```

## 当前交付边界

当前版本目标是：

- 全链路真实可运行
- 小规模数据可验证
- 大规模参数和模块边界已预留

当前版本不承诺已经完成 10 亿级数据压测与最终性能调优。

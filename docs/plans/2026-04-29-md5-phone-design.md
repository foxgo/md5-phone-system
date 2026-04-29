# 2026-04-29 MD5 → 手机号查询系统设计

## 目标

按需求文档实现一个基于 Go + Hertz + RocksDB 的 MD5 → 手机号查询系统，覆盖数据生成、外部排序、SST 构建、RocksDB 导入与 HTTP 查询服务的完整链路。首版交付以真实可运行为目标，支持小规模数据验证，并为 10 亿级数据场景预留结构和参数。

## 交付范围

本次实现采用一次性完整开发策略，偏向尽量做全功能：

- 建立与需求文档一致的 Go 单仓目录结构
- 提供 `generator`、`sorter`、`sstbuilder`、`server` 四个命令行入口
- 使用 Hertz 提供 HTTP 查询接口
- 使用 RocksDB 作为真实存储
- 提供 Dockerfile 与 `docker-compose.yml` 统一运行环境
- 打通 `generator -> sorter -> sstbuilder -> ingest/load -> server query` 主链路

不将本次交付目标限定为 10 亿级性能调优完成，而是保证：

- 小规模数据全链路真实可运行
- 大规模场景所需的模块边界、文件格式、参数化配置和执行流程具备可扩展性

## 方案选择

采用“纯 Go + RocksDB binding + Docker 编译运行”的方案。

### 原因

- 最贴合需求文档的真实落地方式
- 查询链路完整，避免用 mock 或替代存储偏离目标
- 通过 Docker 统一 RocksDB/CGO 依赖环境，减少宿主机配置成本

## 系统结构

项目采用如下模块划分：

- `cmd/generator`：生成手机号与 MD5 映射数据
- `cmd/sorter`：执行外部排序
- `cmd/sstbuilder`：从有序数据生成 SST 文件并导入数据库
- `cmd/server`：启动 Hertz HTTP 查询服务
- `internal/model`：核心数据结构定义
- `internal/generator`：手机号生成与记录写出
- `internal/hash`：MD5 计算
- `internal/sort`：分块排序、chunk 读写、多路归并
- `internal/sst`：SST 生成逻辑
- `internal/db`：RocksDB 打开、写入、查询、配置封装
- `internal/api`：HTTP handler
- `internal/server`：Hertz server 启动与路由注册
- `configs`：配置文件
- `scripts`：benchmark 或辅助脚本

## 核心数据流

主流程固定为：

`generator -> sorter -> sstbuilder -> ingest/load -> server query`

### 各模块职责

#### generator

- 根据起始手机号和数量生成手机号
- 计算手机号 MD5
- 输出原始记录文件
- 支持批量和并发写出

#### sorter

- 读取原始记录文件
- 按块切分到内存中排序
- 将排序后的 chunk 写入磁盘
- 执行多路归并，输出全局有序文件

#### sstbuilder

- 读取按 MD5 排序后的记录文件
- 按顺序生成 RocksDB 可导入的 SST 文件
- 调用 RocksDB ingest/bulk load 机制导入目标数据库

#### server

- 加载配置
- 打开 RocksDB 数据目录
- 暴露 `GET /query?md5=...` 接口
- 查询命中时返回手机号，未命中或参数非法时返回明确错误

## 数据格式设计

核心记录采用定长二进制结构：

- MD5：16 bytes
- Phone：8 bytes（uint64）
- Total：24 bytes

### 选择原因

- 定长记录方便顺序读写
- 便于 chunk 排序和多路归并
- 降低中间文件解析成本
- 与需求文档容量估算保持一致

## 接口约定

### HTTP 查询接口

`GET /query?md5=<32位十六进制>`

返回规则：

- 命中：`200 {"phone":"13800000000"}`
- 未命中：`404 {"error":"not found"}`
- 非法参数：`400 {"error":"invalid md5"}`

## CLI 与配置设计

每个命令行入口都支持显式参数，至少包括：

- 输入路径
- 输出路径
- 配置文件路径
- 并发数
- chunk 大小或批处理大小
- RocksDB 数据目录 / SST 目录 / 服务端口（按命令不同提供）

配置文件用于集中管理：

- RocksDB 参数
- HTTP 监听端口
- 工作目录
- 并发度
- 排序块大小
- 文件路径

## Docker 运行设计

通过 Dockerfile 和 `docker-compose.yml` 提供统一运行环境。

### 目标

- 解决 RocksDB 和 CGO 依赖问题
- 支持构建 server 镜像
- 尽量支持以容器命令执行 generator/sorter/sstbuilder
- 支持挂载数据目录与配置目录，便于本机调试和验证

## 测试与验证策略

首版重点验证小规模真实链路：

1. 生成一批测试手机号记录
2. 排序输出有序文件
3. 构建 SST 并导入 RocksDB
4. 启动 Hertz 服务
5. 通过 HTTP 查询验证命中、未命中、非法参数三类结果

同时保留：

- benchmark 脚本入口
- 参数化配置
- 为大规模数据场景准备的模块边界

## 非目标

以下内容不作为本次必须完成项：

- 10 亿级真实数据压测完成
- 生产级别性能调优全部完成
- 多节点分片与路由实现
- 复杂运维能力、监控告警、自动恢复编排

## 推荐实现顺序

1. 初始化 Go 项目与目录结构
2. 实现 Record、MD5 和 generator
3. 实现 external sort
4. 实现 SST builder 与 RocksDB ingest
5. 实现 Hertz server 和 query handler
6. 补充配置、Dockerfile、docker-compose.yml
7. 进行全链路联调与小规模验证

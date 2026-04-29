FROM golang:1.24-bookworm

RUN apt-get update && apt-get install -y --no-install-recommends \
    build-essential \
    ca-certificates \
    cmake \
    git \
    perl \
    wget \
    xz-utils \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
ENV GOPROXY=https://goproxy.cn,direct
ENV GOSUMDB=sum.golang.google.cn
COPY go.mod go.sum ./
RUN go mod download && \
    MODDIR=$(go list -m -f '{{.Dir}}' github.com/linxGnu/grocksdb) && \
    cp "$MODDIR/build.sh" /tmp/grocksdb-build.sh && \
    perl -0pi -e "s/-Wno-array-bounds'/-Wno-array-bounds -Wno-error=restrict'/" /tmp/grocksdb-build.sh && \
    bash /tmp/grocksdb-build.sh /usr/local && \
    mkdir -p /usr/local/include/rocksdb && \
    cp "$MODDIR/c.h" /usr/local/include/rocksdb/c.h

COPY . .

ENV CGO_CFLAGS="-I/usr/local/include"
ENV CGO_LDFLAGS="-L/usr/local/lib -L/usr/local/lib64 -lrocksdb -pthread -lstdc++ -ldl -lm -lz -lsnappy -llz4 -lzstd"

RUN CGO_ENABLED=1 go build -tags "rocksdb grocksdb_no_link" -o /usr/local/bin/generator ./cmd/generator && \
    CGO_ENABLED=1 go build -tags "rocksdb grocksdb_no_link" -o /usr/local/bin/sorter ./cmd/sorter && \
    CGO_ENABLED=1 go build -tags "rocksdb grocksdb_no_link" -o /usr/local/bin/sstbuilder ./cmd/sstbuilder && \
    CGO_ENABLED=1 go build -tags "rocksdb grocksdb_no_link" -o /usr/local/bin/server ./cmd/server

RUN chmod +x /app/scripts/pipeline.sh /app/scripts/benchmark.sh

CMD ["server", "-config", "/app/configs/rocksdb.yaml", "-db-path", "/data/db", "-addr", ":8080"]

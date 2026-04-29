package api

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"testing"

	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/ut"
)

type stubStore struct {
	values map[string]string
}

func (s stubStore) Get(md5 []byte) (string, bool, error) {
	value, ok := s.values[hex.EncodeToString(md5)]
	return value, ok, nil
}

func newTestEngine(store QueryStore) *server.Hertz {
	h := server.New()
	h.GET("/query", QueryHandler(store))
	return h
}

func TestQueryHandlerFound(t *testing.T) {
	key := md5.Sum([]byte("13800000000"))
	engine := newTestEngine(stubStore{values: map[string]string{hex.EncodeToString(key[:]): "13800000000"}})
	resp := ut.PerformRequest(engine.Engine, "GET", "/query?md5="+hex.EncodeToString(key[:]), nil)

	if resp.Code != 200 {
		t.Fatalf("got status %d", resp.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["phone"] != "13800000000" {
		t.Fatalf("got phone %q", body["phone"])
	}
}

func TestQueryHandlerNotFound(t *testing.T) {
	key := md5.Sum([]byte("13800000000"))
	engine := newTestEngine(stubStore{values: map[string]string{}})
	resp := ut.PerformRequest(engine.Engine, "GET", "/query?md5="+hex.EncodeToString(key[:]), nil)

	if resp.Code != 404 {
		t.Fatalf("got status %d", resp.Code)
	}
}

func TestQueryHandlerInvalidMD5(t *testing.T) {
	engine := newTestEngine(stubStore{values: map[string]string{}})
	resp := ut.PerformRequest(engine.Engine, "GET", "/query?md5=bad", nil)

	if resp.Code != 400 {
		t.Fatalf("got status %d", resp.Code)
	}
}

func BenchmarkQueryHandler(b *testing.B) {
	key := md5.Sum([]byte("13800000000"))
	handler := QueryHandler(stubStore{values: map[string]string{hex.EncodeToString(key[:]): "13800000000"}})
	ctx := context.Background()
	for i := 0; i < b.N; i++ {
		handler(ctx, nil)
	}
}

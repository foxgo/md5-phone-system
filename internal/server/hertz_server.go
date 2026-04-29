package server

import (
	"github.com/cloudwego/hertz/pkg/app/server"

	"md5-phone-system/internal/api"
)

func NewServer(addr string, store api.QueryStore) *server.Hertz {
	h := server.Default(server.WithHostPorts(addr))
	h.GET("/query", api.QueryHandler(store))
	return h
}

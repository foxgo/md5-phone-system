package api

import (
	"context"
	"encoding/hex"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
)

type QueryStore interface {
	Get(md5 []byte) (string, bool, error)
}

func QueryHandler(store QueryStore) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		md5Str := c.Query("md5")
		if len(md5Str) != 32 {
			c.JSON(400, utils.H{"error": "invalid md5"})
			return
		}

		key, err := hex.DecodeString(md5Str)
		if err != nil || len(key) != 16 {
			c.JSON(400, utils.H{"error": "invalid md5"})
			return
		}

		phone, ok, err := store.Get(key)
		if err != nil {
			c.JSON(500, utils.H{"error": "internal error"})
			return
		}
		if !ok {
			c.JSON(404, utils.H{"error": "not found"})
			return
		}

		c.JSON(200, utils.H{"phone": phone})
	}
}
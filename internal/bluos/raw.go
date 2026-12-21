package bluos

import (
	"context"
	"net/url"
)

func (c *Client) RawGet(ctx context.Context, path string, params map[string]string, mutating bool) ([]byte, error) {
	q := url.Values{}
	for k, v := range params {
		q.Set(k, v)
	}
	return c.get(ctx, path, q, mutating)
}

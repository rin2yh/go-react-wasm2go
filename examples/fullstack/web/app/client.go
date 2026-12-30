package app

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/rin2yh/go-react-wasm2go/examples/fullstack/message"
)

const timeout = 10 * time.Second

func list(ctx context.Context, q string) (found []message.Message, err error) {
	err = send(ctx, http.MethodGet, message.Path+"?q="+url.QueryEscape(q), nil, map[int]any{http.StatusOK: &found})
	return found, err
}

func create(ctx context.Context, d message.Draft) (m message.Message, p message.Problems, err error) {
	err = send(ctx, http.MethodPost, message.Path, d, map[int]any{http.StatusCreated: &m, http.StatusUnprocessableEntity: &p})
	return m, p, err
}

func send(ctx context.Context, method, target string, body any, replies map[int]any) error {
	var data []byte
	if body != nil {
		var err error
		if data, err = json.Marshal(body); err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, target, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	defer context.AfterFunc(ctx, func() { res.Body.Close() })()
	into, ok := replies[res.StatusCode]
	if !ok {
		return fmt.Errorf("the server responded %s", res.Status)
	}
	if err := json.NewDecoder(res.Body).Decode(into); err != nil {
		return cmp.Or(ctx.Err(), err)
	}
	return nil
}

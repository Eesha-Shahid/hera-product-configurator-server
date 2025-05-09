package httputil

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
)

var ErrHttpNon200Error = fault.New("err_http_non_200_error")

type HTTPClient struct {
	Name    string
	Client  *http.Client
	BaseURL string
	Token   string
}

func NewHTTPClient(
	name string,
	timeout time.Duration,
	baseURL string,
	token string,
) *HTTPClient {
	return &HTTPClient{
		Name: name,
		Client: &http.Client{
			Timeout: timeout,
		},
		BaseURL: baseURL,
		Token:   token,
	}
}

func extractErrorMessage(b []byte) string {
	var r struct{ Message string }
	if err := json.Unmarshal(b, &r); err == nil && r.Message != "" {
		return r.Message
	}
	return string(b)
}

func (h *HTTPClient) Request(ctx context.Context, method, endpoint string, payload interface{}) ([]byte, error) {
	startTime := time.Now()
	var body io.Reader
	var bodyJSON []byte
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return nil, fault.Wrap(fmt.Errorf("marshal failed: %w", err))
		}
		bodyJSON = data
		body = bytes.NewBuffer(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, h.BaseURL+endpoint, body)
	if err != nil {
		return nil, fault.Wrap(fmt.Errorf("request creation failed: %w", err))
	}

	req.Header = http.Header{
		"Authorization": []string{"Bearer " + h.Token},
		"Content-Type":  []string{"application/json"},
	}

	resp, err := h.Client.Do(req)
	if err != nil {
		return nil, fault.Wrap(fmt.Errorf("HTTP request failed: %w", err))
	}
	defer resp.Body.Close()
	elapsed := time.Since(startTime)

	respBody, _ := io.ReadAll(resp.Body)

	logger := LoggerFromContext(ctx)
	logAttrs := []slog.Attr{
		slog.String("name", h.Name),
		slog.String("method", req.Method),
		slog.String("url", req.URL.String()),
		slog.String("status_code", strconv.Itoa(resp.StatusCode)),
		slog.String("request_body", string(bodyJSON)),
		slog.String("response_body", string(respBody)),
		slog.Int64("elapsed_ms", elapsed.Milliseconds()),
	}
	logger.LogAttrs(ctx, slog.LevelInfo, "[http]", logAttrs...)

	if resp.StatusCode >= 300 {
		ctx = fctx.WithMeta(ctx, "name", h.Name)
		ctx = fctx.WithMeta(ctx, "message", extractErrorMessage(respBody))
		return nil, fault.Wrap(ErrHttpNon200Error, fctx.With(ctx))
	}

	return respBody, nil
}

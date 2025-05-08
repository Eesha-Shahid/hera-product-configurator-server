package httputil

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"log/slog"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
)

type HTTPClient struct {
	Client  *http.Client
	BaseURL string
	Token   string
}

func NewHTTPClient(timeout time.Duration, baseURL string, token string) *HTTPClient {
	return &HTTPClient{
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
	var body io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return nil, fault.Wrap(fmt.Errorf("marshal failed: %w", err))
		}
		body = bytes.NewBuffer(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, h.BaseURL+endpoint, body)
	if err != nil {
		return nil, fault.Wrap(fmt.Errorf("request creation failed: %w", err))
	}

	// Set headers
	req.Header = http.Header{
		"Authorization": []string{"Bearer " + h.Token},
		"Content-Type":  []string{"application/json"},
	}

	// Logging
	logger := LoggerFromContext(ctx)
	logger.LogAttrs(ctx, slog.LevelInfo, "",
		slog.String("method", req.Method),
		slog.String("url", req.URL.String()),
		slog.String("api", "respond_io"),
	)

	resp, err := h.Client.Do(req)
	if err != nil {
		return nil, fault.Wrap(fmt.Errorf("HTTP request failed: %w", err))
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		ctx = fctx.WithMeta(ctx, "body", string(respBody))
		ctx = fctx.WithMeta(ctx, "status_code", strconv.Itoa(resp.StatusCode))
		msg := extractErrorMessage(respBody)
		return nil, fault.Wrap(fault.New(msg), fctx.With(ctx))
	}

	return respBody, nil
}

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func request(t *testing.T, handler http.Handler, method, path, body, contentType string, wantStatus int) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)

	if resp.Code != wantStatus {
		t.Fatalf("%s %s: status = %d, want %d, body = %q", method, path, resp.Code, wantStatus, resp.Body.String())
	}

	if wantStatus >= http.StatusBadRequest {
		var payload map[string]string
		if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil || payload["error"] == "" {
			t.Fatalf("%s %s: invalid error response %q", method, path, resp.Body.String())
		}
	}

	return resp
}

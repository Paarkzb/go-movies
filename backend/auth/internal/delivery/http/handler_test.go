package http

import (
	"bytes"
	"encoding/json"
	"io"
	"movies-auth.paarkz/tests/assert"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealthcheck(t *testing.T) {
	handler := newMockTestHandler(t, false)

	rr := httptest.NewRecorder()
	req, err := http.NewRequest("GET", "/v1/healthcheck", nil)
	if err != nil {
		t.Fatal(err)
	}

	handler.healthcheckHandler(rr, req)

	resp := rr.Result()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, resp.StatusCode, http.StatusOK)
	assert.Equal(t, resp.Header.Get("Content-Type"), "application/json")
	assert.StringContains(t, string(body), `"status":"available"`)
}

func TestRatelimit(t *testing.T) {
	handler := newMockTestHandler(t, true)

	r, err := http.NewRequest(http.MethodGet, "/", nil)
	if err != nil {
		t.Fatal(err)
	}
	r.RemoteAddr = "175.123.212.32:2354"

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})

	limiterHandler := handler.rateLimit(next)

	for i := 0; i < 4; i++ {
		rr := httptest.NewRecorder()
		limiterHandler.ServeHTTP(rr, r)

		rs := rr.Result()

		assert.Equal(t, rs.StatusCode, http.StatusOK)

		body, err := io.ReadAll(rs.Body)
		if err != nil {
			t.Fatal(err)
		}
		body = bytes.TrimSpace(body)

		assert.Equal(t, string(body), `ok`)

		rs.Body.Close()
	}

	rr := httptest.NewRecorder()
	limiterHandler.ServeHTTP(rr, r)
	rs := rr.Result()

	assert.Equal(t, rs.StatusCode, http.StatusTooManyRequests)

	body, err := io.ReadAll(rs.Body)
	if err != nil {
		t.Fatal(err)
	}
	body = bytes.TrimSpace(body)

	assert.Equal(t, string(body), `{"error":"rate limit exceeded"}`)
	rs.Body.Close()

	time.Sleep(1 * time.Second)

	rr = httptest.NewRecorder()
	limiterHandler.ServeHTTP(rr, r)
	rs = rr.Result()

	assert.Equal(t, rs.StatusCode, http.StatusOK)

	body, err = io.ReadAll(rs.Body)
	if err != nil {
		t.Fatal(err)
	}
	body = bytes.TrimSpace(body)

	assert.Equal(t, string(body), `ok`)
	rs.Body.Close()
}

func TestAuthenticateMiddleware(t *testing.T) {
	t.Skip()
	handler := newTestHandler(t, false)

	ts := newTestServer(t, handler.Routes())
	defer ts.Close()

	tests := []struct {
		name          string
		url           string
		email         string
		password      string
		wantReadCode  int
		wantWriteCode int
	}{
		{
			name:          "Valid permissions",
			email:         "all@example.com",
			password:      "pa55word",
			wantReadCode:  http.StatusOK,
			wantWriteCode: http.StatusOK,
		},
		{
			name:          "Valid read",
			email:         "read@example.com",
			password:      "pa55word",
			wantReadCode:  http.StatusOK,
			wantWriteCode: http.StatusForbidden,
		},
		{
			name:          "Valid write",
			email:         "write@example.com",
			password:      "pa55word",
			wantReadCode:  http.StatusForbidden,
			wantWriteCode: http.StatusOK,
		},
		{
			name:          "No permissions",
			email:         "empty@example.com",
			password:      "pa55word",
			wantReadCode:  http.StatusForbidden,
			wantWriteCode: http.StatusForbidden,
		},
		{
			name:          "Inactive user",
			email:         "inactive@example.com",
			password:      "pa55word",
			wantReadCode:  http.StatusForbidden,
			wantWriteCode: http.StatusForbidden,
		},
		{
			name:          "Wrong user",
			email:         "wrong@example.com",
			password:      "pa55word",
			wantReadCode:  http.StatusUnauthorized,
			wantWriteCode: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authToken := ts.auth(t, tt.email, tt.password)

			code, _, _ := ts.get(t, "/v1/movies/1", http.Header{"Authorization": {"Bearer " + authToken}})
			assert.Equal(t, code, tt.wantReadCode)

			var reqBody struct {
				Title string `json:"title"`
			}
			reqBody.Title = "Changed title"

			reqBodyRaw, err := json.Marshal(reqBody)
			if err != nil {
				t.Fatal(err)
			}

			code, _, body := ts.patch(t, "/v1/movies/1", reqBodyRaw, http.Header{"Authorization": {"Bearer " + authToken}})
			assert.Equal(t, code, tt.wantWriteCode)
			if tt.wantWriteCode == http.StatusOK {
				assert.StringContains(t, body, `"title":"Changed title"`)
			}
		})
	}
}

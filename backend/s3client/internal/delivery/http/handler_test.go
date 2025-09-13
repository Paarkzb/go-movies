package http

import (
	"bytes"
	"encoding/json"
	"io"
	"movies-s3client.paarkz/tests/assert"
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

func TestMovieView(t *testing.T) {
	handler := newMockTestHandler(t, false)

	ts := newTestServer(t, handler.Routes())
	defer ts.Close()

	tests := []struct {
		name     string
		url      string
		wantCode int
		wantBody string
	}{
		{
			name:     "Valid ID",
			url:      "/v1/movies/1",
			wantCode: http.StatusOK,
			wantBody: `{"movie":{"id":1,"title":"Movie","year":2025,"runtime":"122 mins","genres":["Movie","Film"],"version":1}}`,
		},
		{
			name:     "Non-existent ID",
			url:      "/v1/movies/2",
			wantCode: http.StatusNotFound,
		},
		{
			name:     "Negative ID",
			url:      "/v1/movies/-1",
			wantCode: http.StatusNotFound,
		},
		{
			name:     "Decimal ID",
			url:      "/v1/movies/1.11",
			wantCode: http.StatusNotFound,
		},
		{
			name:     "String ID",
			url:      "/v1/movies/foo",
			wantCode: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, _, body := ts.get(t, tt.url, nil)

			assert.Equal(t, code, tt.wantCode)

			if tt.wantBody != "" {
				assert.StringContains(t, body, tt.wantBody)
			}
		})
	}
}

func TestChangingTitle(t *testing.T) {
	handler := newTestHandler(t, false)

	ts := newTestServer(t, handler.Routes())
	defer ts.Close()

	code, _, _ := ts.get(t, "/v1/movies/1", nil)
	assert.Equal(t, code, http.StatusOK)

	var reqBody struct {
		Title string `json:"title"`
	}
	reqBody.Title = "Changed title"

	reqBodyRaw, err := json.Marshal(reqBody)
	if err != nil {
		t.Fatal(err)
	}

	code, _, body := ts.patch(t, "/v1/movies/1", reqBodyRaw, http.Header{"x-user-permissions": {"movies:write"}})
	assert.Equal(t, code, http.StatusOK)
	if code == http.StatusOK {
		assert.StringContains(t, body, `"title":"Changed title"`)
	}
}

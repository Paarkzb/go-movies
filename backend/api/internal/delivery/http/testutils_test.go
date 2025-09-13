package http

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"movies-api.paarkz/internal/config"
	repositoryPostgres "movies-api.paarkz/internal/repository/postgres"
	"movies-api.paarkz/internal/services"
	mockPostgres "movies-api.paarkz/tests/mocks/postgres"

	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func newMockTestHandler(t *testing.T, limitEnabled bool) *Handler {
	cfg := config.MustRead("../../../configs/test_config.yaml")
	cfg.Limiter.Enabled = limitEnabled

	log := slog.New(slog.DiscardHandler)

	service := &services.Services{
		MoviesService: services.NewMovieService(log, mockPostgres.MoviePostgres{}),
	}
	handler := NewHandler(log, cfg, service, nil, nil)

	return handler
}

func newTestHandler(t *testing.T, limitEnabled bool) *Handler {
	cfg := config.MustRead("../../../configs/test_config.yaml")
	cfg.Limiter.Enabled = limitEnabled

	log := slog.New(slog.DiscardHandler)

	db := newTestDB(t, cfg.PostgresDB.DSN)
	testMigrationRun(t, db)

	service := &services.Services{
		MoviesService: services.NewMovieService(log, repositoryPostgres.NewMoviePostgres(db)),
	}
	handler := NewHandler(log, cfg, service, nil, nil)

	return handler
}

type testServer struct {
	*httptest.Server
}

func newTestServer(t *testing.T, h http.Handler) *testServer {
	ts := httptest.NewTLSServer(h)

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}

	ts.Client().Jar = jar

	ts.Client().CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}

	return &testServer{ts}
}

func (ts *testServer) get(t *testing.T, urlPath string, headers http.Header) (int, http.Header, string) {
	req, err := http.NewRequest("GET", ts.URL+urlPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header = headers

	rs, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}

	defer rs.Body.Close()
	body, err := io.ReadAll(rs.Body)
	if err != nil {
		t.Fatal(err)
	}
	body = bytes.TrimSpace(body)

	return rs.StatusCode, rs.Header, string(body)
}

//func (ts *testServer) post(t *testing.T, urlPath string, body []byte, headers http.Header) (int, http.Header, string) {
//	req, err := http.NewRequest("POST", ts.URL+urlPath, bytes.NewBuffer(body))
//	if err != nil {
//		t.Fatal(err)
//	}
//	req.Header = headers
//
//	rs, err := ts.Client().Do(req)
//	if err != nil {
//		t.Fatal(err)
//	}
//
//	defer rs.Body.Close()
//	respBody, err := io.ReadAll(rs.Body)
//	if err != nil {
//		t.Fatal(err)
//	}
//	respBody = bytes.TrimSpace(respBody)
//
//	return rs.StatusCode, rs.Header, string(respBody)
//}

func (ts *testServer) patch(t *testing.T, urlPath string, body []byte, headers http.Header) (int, http.Header, string) {
	req, err := http.NewRequest("PATCH", ts.URL+urlPath, bytes.NewBuffer(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header = headers

	rs, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}

	defer rs.Body.Close()
	respBody, err := io.ReadAll(rs.Body)
	if err != nil {
		t.Fatal(err)
	}
	respBody = bytes.TrimSpace(respBody)

	return rs.StatusCode, rs.Header, string(respBody)
}

func newTestDB(t *testing.T, dsn string) *sql.DB {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return db
}

func testMigrationRun(t *testing.T, db *sql.DB) {
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		db.Close()
		t.Fatal(err)
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://../../../migrations",
		"test_movies",
		driver,
	)
	if err != nil {
		db.Close()
		t.Fatal(err)
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		db.Close()
		m.Close()
		t.Fatal(err)
	}

	script, err := os.ReadFile("../../../migrations/testdata/setup.sql")
	if err != nil {
		db.Close()
		m.Close()
		t.Fatal(err)
	}

	_, err = db.Exec(string(script))
	if err != nil {
		db.Close()
		m.Close()
		t.Fatal(err)
	}

	t.Cleanup(func() {
		defer m.Close()
		defer db.Close()

		if err := m.Down(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			t.Fatal(err)
		}
	})
}

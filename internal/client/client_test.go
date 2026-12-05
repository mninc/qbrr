package client

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

const testAPIKey = "qbt_0123456789abcdefghijklmnop"

func newFakeQbt(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v2/auth/login" {
			t.Errorf("auth/login must not be called when an API key is set")
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if r.Header.Get("Authorization") != "Bearer "+testAPIKey {
			w.Header().Set("WWW-Authenticate", `Bearer realm="qBittorrent", error="invalid_token"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/api/v2/app/version" {
			_, _ = w.Write([]byte("v5.2.0"))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestNewClientWithAPIKey(t *testing.T) {
	srv := newFakeQbt(t)
	t.Setenv("QBITTORRENT_HOST", srv.URL)
	t.Setenv("QBITTORRENT_USERNAME", "")
	t.Setenv("QBITTORRENT_PASSWORD", "")
	t.Setenv("QBITTORRENT_API_KEY", testAPIKey+"\n")

	if _, err := NewClient(); err != nil {
		t.Fatalf("NewClient() with valid API key: %v", err)
	}
}

func TestNewClientWithInvalidAPIKey(t *testing.T) {
	srv := newFakeQbt(t)
	t.Setenv("QBITTORRENT_HOST", srv.URL)
	t.Setenv("QBITTORRENT_API_KEY", "qbt_wrong")

	if _, err := NewClient(); err == nil {
		t.Fatal("NewClient() with invalid API key: expected error, got nil")
	}
}

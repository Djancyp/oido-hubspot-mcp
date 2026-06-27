package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestClient covers the request/response path: bearer auth, JSON encode of
// properties, success decode, and HubSpot error extraction on non-2xx.
func TestClient(t *testing.T) {
	t.Run("create encodes properties and decodes record", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if got := r.Header.Get("Authorization"); got != "Bearer tok123" {
				t.Errorf("auth header = %q", got)
			}
			var body struct {
				Properties map[string]string `json:"properties"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body.Properties["email"] != "a@b.com" {
				t.Errorf("email = %q", body.Properties["email"])
			}
			w.WriteHeader(http.StatusCreated)
			io.WriteString(w, `{"id":"42","properties":{"email":"a@b.com"}}`)
		}))
		defer srv.Close()
		baseURL = srv.URL

		c := &client{token: "tok123", http: srv.Client()}
		rec, err := c.Create(context.Background(), "contacts", map[string]string{"email": "a@b.com"})
		if err != nil {
			t.Fatal(err)
		}
		if rec.ID != "42" {
			t.Errorf("id = %q", rec.ID)
		}
	})

	t.Run("non-2xx surfaces hubspot message", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, `{"message":"Property values were not valid"}`)
		}))
		defer srv.Close()
		baseURL = srv.URL

		c := &client{token: "x", http: srv.Client()}
		_, err := c.Get(context.Background(), "contacts", "1", "")
		if err == nil || !strings.Contains(err.Error(), "Property values were not valid") {
			t.Fatalf("want hubspot message in error, got %v", err)
		}
	})
}

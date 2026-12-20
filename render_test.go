package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/csrf"
)

func TestCSRFTokenHandler_RecoversExpiredCookie(t *testing.T) {
	app := &App{}
	mux := http.NewServeMux()
	mux.HandleFunc("/csrf-token", app.csrfTokenHandler)
	mux.HandleFunc("/save", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	h := csrf.Protect(
		[]byte("01234567890123456789012345678901"),
		csrf.Secure(false),
		csrf.CookieName("csrf_token"),
		csrf.RequestHeader("X-CSRF-Token"),
	)(mux)

	serve := func(method, path, token string, cookie *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, nil)
		if token != "" {
			r.Header.Set("X-CSRF-Token", token)
		}
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, csrf.PlaintextHTTPRequest(r))
		return w
	}
	csrfCookie := func(w *httptest.ResponseRecorder) *http.Cookie {
		for _, c := range w.Result().Cookies() {
			if c.Name == "csrf_token" {
				return c
			}
		}
		t.Fatal("response did not set a CSRF cookie")
		return nil
	}
	fetchToken := func(cookie *http.Cookie) (string, *httptest.ResponseRecorder) {
		w := serve(http.MethodGet, "/csrf-token", "", cookie)
		if w.Code != http.StatusOK {
			t.Fatalf("token status %d, want 200", w.Code)
		}
		if got := w.Header().Get("Cache-Control"); got != "no-store" {
			t.Fatalf("Cache-Control %q, want no-store", got)
		}
		var body struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.Token == "" {
			t.Fatal("empty token")
		}
		return body.Token, w
	}

	oldToken, w := fetchToken(nil)
	oldCookie := csrfCookie(w)
	if w := serve(http.MethodPost, "/save", oldToken, oldCookie); w.Code != http.StatusOK {
		t.Fatalf("save with fresh token: status %d, want 200", w.Code)
	}

	// The browser drops the cookie once it expires; the page still holds the old token.
	w = serve(http.MethodPost, "/save", oldToken, nil)
	if w.Code != http.StatusForbidden {
		t.Fatalf("save after cookie expiry: status %d, want 403", w.Code)
	}
	newCookie := csrfCookie(w)

	newToken, _ := fetchToken(newCookie)
	if w := serve(http.MethodPost, "/save", newToken, newCookie); w.Code != http.StatusOK {
		t.Fatalf("save with refreshed token: status %d, want 200", w.Code)
	}
}

func TestCSRFTokenHandler_RejectsPost(t *testing.T) {
	app := &App{}
	w := httptest.NewRecorder()
	app.csrfTokenHandler(w, httptest.NewRequest(http.MethodPost, "/csrf-token", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status %d, want 405", w.Code)
	}
}

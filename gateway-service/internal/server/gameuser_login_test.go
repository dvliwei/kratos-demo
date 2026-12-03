package server

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
)

func TestGameUserLoginIsPublicOnlyAtExactPOST(t *testing.T) {
	for _, tt := range []struct {
		method, path string
		want         bool
	}{
		{"POST", "/v1/game_users/login", true}, {"GET", "/v1/game_users/login", false}, {"POST", "/v1/game_users/login/", false}, {"POST", "/v1/game_users", false}, {"POST", "/v1/login", true},
	} {
		if got := skipAuth(httptest.NewRequest(tt.method, tt.path, nil)); got != tt.want {
			t.Fatalf("%s %s bypass=%v want=%v", tt.method, tt.path, got, tt.want)
		}
	}
	called := false
	h := authMiddleware(nil, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true; w.WriteHeader(200) }))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/v1/game_users/login", nil))
	if !called || w.Code != 200 {
		t.Fatalf("anonymous login blocked: %d", w.Code)
	}
}

func TestLoginSecretsNeverReachAccessLogs(t *testing.T) {
	for _, path := range []string{"/v1/game_users/login", "/v1/login"} {
		t.Run(path, func(t *testing.T) {
			var logs bytes.Buffer
			p := &AccessLogPublisher{bodyCh: make(chan []byte, 1)}
			h := accessLogMiddleware(log.NewStdLogger(&logs), p)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				if !bytes.Contains(body, []byte("secret-password")) {
					t.Fatal("request body was changed")
				}
				_, _ = w.Write([]byte(`{"token":"secret-token"}`))
			}))
			r := httptest.NewRequest("POST", path+"?password=secret-query", strings.NewReader(`{"account":"g101","password":"secret-password"}`))
			r.Header.Set("user-token", "secret-header")
			r.Header.Set("Authorization", "Bearer secret-auth")
			r.Header.Set("Cookie", "session=secret-cookie")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			published := <-p.bodyCh
			for _, secret := range []string{"secret-password", "secret-token", "secret-query", "secret-header", "secret-auth", "secret-cookie"} {
				if bytes.Contains(published, []byte(secret)) || strings.Contains(logs.String(), secret) {
					t.Fatalf("leaked %s", secret)
				}
			}
			var event networkRequest
			if err := json.Unmarshal(published, &event); err != nil {
				t.Fatal(err)
			}
			if event.Status != 200 || event.RequestBody == "" || !strings.Contains(w.Body.String(), "secret-token") {
				t.Fatal("response or useful metadata was lost")
			}
		})
	}
}

func TestEmptyFirstAuthHeaderStillRedactsAllValues(t *testing.T) {
	p := &AccessLogPublisher{bodyCh: make(chan []byte, 1)}
	h := accessLogMiddleware(log.NewStdLogger(io.Discard), p)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) }))
	r := httptest.NewRequest("POST", "/v1/game_users/login", nil)
	for _, name := range []string{"Authorization", "Cookie", "user-token", "game-user-token"} {
		r.Header[http.CanonicalHeaderKey(name)] = []string{"", "secret-second-value"}
	}
	h.ServeHTTP(httptest.NewRecorder(), r)
	if bytes.Contains(<-p.bodyCh, []byte("secret-second-value")) {
		t.Fatal("multi-value authentication header leaked")
	}
}

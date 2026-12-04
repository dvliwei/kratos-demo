package server

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"gateway-service/internal/pkg/clientip"
	"gateway-service/internal/pkg/jwt"
	"github.com/redis/go-redis/v9"
)

func TestAuthMiddlewarePreservesIdentityAndAddsClientIP(t *testing.T) {
	manager, err := jwt.NewManager(strings.Repeat("s", 32), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	token, err := manager.GenerateToken(42, "tester")
	if err != nil {
		t.Fatal(err)
	}
	clientConn, serverConn := net.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer serverConn.Close()
		serveTokenRedis(serverConn, userTokenKey(42), token)
	}()
	client := redis.NewClient(&redis.Options{
		Protocol: 2, DisableIdentity: true, PoolSize: 1, MaxRetries: -1,
		Dialer: func(context.Context, string, string) (net.Conn, error) { return clientConn, nil },
	})
	t.Cleanup(func() {
		_ = client.Close()
		_ = clientConn.Close()
		_ = serverConn.Close()
		<-done
	})
	called := false
	handler := authMiddleware(manager, client)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		identity, ok := r.Context().Value(authUserContextKey{}).(authUser)
		if !ok || identity.ID != 42 {
			t.Errorf("authenticated identity was lost: %+v", identity)
		}
		if got := clientip.FromContext(r.Context()); got != "198.51.100.10" {
			t.Errorf("client IP = %q", got)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	r := httptest.NewRequest("POST", "/v1/game_pay/1/orders", nil)
	r.RemoteAddr = "198.51.100.10:1234"
	r.Header.Set(userTokenHeader, token)
	r.Header.Set("X-Real-IP", "203.0.113.99")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if !called || w.Code != http.StatusNoContent {
		t.Fatalf("authenticated request failed: status=%d body=%s", w.Code, w.Body.String())
	}
}

func serveTokenRedis(conn net.Conn, key, token string) {
	reader := bufio.NewReader(conn)
	for {
		line, err := reader.ReadString('\n')
		if err != nil || !strings.HasPrefix(line, "*") {
			return
		}
		count, err := strconv.Atoi(strings.TrimSpace(line[1:]))
		if err != nil || count < 1 {
			return
		}
		args := make([]string, count)
		for i := range args {
			line, err = reader.ReadString('\n')
			if err != nil || !strings.HasPrefix(line, "$") {
				return
			}
			size, err := strconv.Atoi(strings.TrimSpace(line[1:]))
			if err != nil || size < 0 {
				return
			}
			value := make([]byte, size+2)
			if _, err := io.ReadFull(reader, value); err != nil {
				return
			}
			args[i] = string(value[:size])
		}
		switch strings.ToLower(args[0]) {
		case "hello":
			_, err = io.WriteString(conn, "%0\r\n")
		case "get":
			if len(args) == 2 && args[1] == key {
				_, err = fmt.Fprintf(conn, "$%d\r\n%s\r\n", len(token), token)
			} else {
				_, err = io.WriteString(conn, "$-1\r\n")
			}
		default:
			_, err = io.WriteString(conn, "+OK\r\n")
		}
		if err != nil {
			return
		}
	}
}

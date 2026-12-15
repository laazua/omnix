package app

import (
	"net/http"
	"testing"
	"time"
)

func TestNewHTTPServerTimeouts(t *testing.T) {
	h := http.NewServeMux()
	srv := newHTTPServer(":1234", h)
	if srv.Addr != ":1234" {
		t.Fatalf("addr=%s", srv.Addr)
	}
	if srv.Handler == nil {
		t.Fatal("handler nil")
	}
	if srv.ReadHeaderTimeout != 5*time.Second {
		t.Fatalf("read header timeout=%s", srv.ReadHeaderTimeout)
	}
	if srv.ReadTimeout != 30*time.Second {
		t.Fatalf("read timeout=%s", srv.ReadTimeout)
	}
	if srv.WriteTimeout != 60*time.Second {
		t.Fatalf("write timeout=%s", srv.WriteTimeout)
	}
	if srv.IdleTimeout != 120*time.Second {
		t.Fatalf("idle timeout=%s", srv.IdleTimeout)
	}
}

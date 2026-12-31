package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestServeFinishesInFlightRequestsOnShutdown(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	started := make(chan struct{})
	srv := &http.Server{Addr: addr, Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		time.Sleep(300 * time.Millisecond)
		_, _ = io.WriteString(w, "done")
	})}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	served := make(chan error, 1)
	go func() { served <- serve(ctx, srv, zap.NewNop()) }()

	body := make(chan string, 1)
	go func() {
		for range 50 {
			res, err := http.Get("http://" + addr)
			if err != nil {
				time.Sleep(10 * time.Millisecond)
				continue
			}
			defer func() { _ = res.Body.Close() }()
			b, _ := io.ReadAll(res.Body)
			body <- string(b)
			return
		}
		body <- "never connected"
	}()

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("server did not receive the request")
	}
	cancel()

	if err := <-served; err != nil {
		t.Errorf("serve = %v, want nil", err)
	}
	if got := <-body; got != "done" {
		t.Errorf("in-flight response = %q, want done", got)
	}
}

func TestServeReturnsListenError(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()

	if err := serve(context.Background(), &http.Server{Addr: ln.Addr().String()}, zap.NewNop()); err == nil {
		t.Error("serve on a busy port returned nil")
	}
}

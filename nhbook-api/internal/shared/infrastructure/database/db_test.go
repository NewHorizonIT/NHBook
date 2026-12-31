package database_test

import (
	"net"
	"testing"
	"time"

	"github.com/NewHorizonIT/nhbook-api/internal/shared/config"
	"github.com/NewHorizonIT/nhbook-api/internal/shared/infrastructure/database"
)

// A server that accepts the connection but never answers must not block startup.
func TestInitDBTimesOutOnSilentServer(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()

	done := make(chan error, 1)
	go func() {
		_, err := database.InitDB(&config.DbConfig{
			Host: "127.0.0.1", Port: ln.Addr().(*net.TCPAddr).Port,
			User: "root", Password: "root", Name: "nhbook", MaxIdle: 1, MaxOpen: 1,
		})
		done <- err
	}()

	select {
	case err := <-done:
		if err == nil {
			t.Error("InitDB succeeded against a silent server")
		}
	case <-time.After(8 * time.Second):
		t.Fatal("InitDB is still waiting after 8s")
	}
}

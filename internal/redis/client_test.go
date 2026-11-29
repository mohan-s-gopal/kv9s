package redis

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mohan-s-gopal/kv9s/internal/config"
)

// newIntegrationClient connects to REDIS_TEST_ADDR (host:port, default
// localhost:6379) and skips the test when no server is reachable. It uses
// DB 15 and flushes only that database.
func newIntegrationClient(t *testing.T) *Client {
	t.Helper()
	addr := os.Getenv("REDIS_TEST_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	host, portStr, _ := strings.Cut(addr, ":")
	port, _ := strconv.Atoi(portStr)

	c, err := New(&config.RedisConfig{Host: host, Port: port, DB: 15})
	if err != nil {
		t.Skipf("no Redis/Valkey at %s: %v", addr, err)
	}
	if err := c.rdb.FlushDB(c.ctx).Err(); err != nil {
		t.Fatalf("flush test db: %v", err)
	}
	t.Cleanup(func() {
		c.rdb.FlushDB(c.ctx)
		c.Close()
	})
	return c
}

func TestReadOnlyBlocksWrites(t *testing.T) {
	c := newIntegrationClient(t)
	if err := c.SetValue("k", "v"); err != nil {
		t.Fatalf("SetValue in read-write mode: %v", err)
	}

	c.SetReadOnly(true)

	if err := c.SetValue("k", "changed"); !errors.Is(err, ErrReadOnly) {
		t.Errorf("SetValue err = %v, want ErrReadOnly", err)
	}
	if err := c.DeleteKey("k"); !errors.Is(err, ErrReadOnly) {
		t.Errorf("DeleteKey err = %v, want ErrReadOnly", err)
	}
	if err := c.SetTTL("k", time.Minute); !errors.Is(err, ErrReadOnly) {
		t.Errorf("SetTTL err = %v, want ErrReadOnly", err)
	}
	if _, err := c.ExecuteCommand("DEL", "k"); !errors.Is(err, ErrReadOnly) {
		t.Errorf("ExecuteCommand(DEL) err = %v, want ErrReadOnly", err)
	}
	if _, err := c.ExecuteCommand("FLUSHDB"); !errors.Is(err, ErrReadOnly) {
		t.Errorf("ExecuteCommand(FLUSHDB) err = %v, want ErrReadOnly", err)
	}

	got, err := c.ExecuteCommand("GET", "k")
	if err != nil || got != "v" {
		t.Errorf("GET in read-only mode = %v, %v; want v, nil", got, err)
	}

	c.SetReadOnly(false)
	if err := c.DeleteKey("k"); err != nil {
		t.Errorf("DeleteKey after leaving read-only: %v", err)
	}
}

func TestSetValueKeepsTTL(t *testing.T) {
	c := newIntegrationClient(t)
	if err := c.SetValue("k", "v1"); err != nil {
		t.Fatal(err)
	}
	if err := c.SetTTL("k", 100*time.Second); err != nil {
		t.Fatal(err)
	}
	if err := c.SetValue("k", "v2"); err != nil {
		t.Fatal(err)
	}
	ttl, err := c.TTL("k")
	if err != nil {
		t.Fatal(err)
	}
	if ttl <= 0 {
		t.Errorf("TTL after SetValue = %d, want it preserved (> 0)", ttl)
	}
}

func TestSetTTLZeroPersists(t *testing.T) {
	c := newIntegrationClient(t)
	if err := c.SetValue("k", "v"); err != nil {
		t.Fatal(err)
	}
	if err := c.SetTTL("k", 100*time.Second); err != nil {
		t.Fatal(err)
	}
	if err := c.SetTTL("k", 0); err != nil {
		t.Fatal(err)
	}
	ttl, err := c.TTL("k")
	if err != nil {
		t.Fatal(err)
	}
	if ttl != -1 {
		t.Errorf("TTL after SetTTL(0) = %d, want -1 (persistent)", ttl)
	}
}

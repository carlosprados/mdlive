package serve

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"net"
	"net/http"
	"strconv"
	"syscall"
	"time"
)

// Ports are the ports key is served on, the same on every run: a tab or a
// bookmark outlives the server, and the next serve of the same file comes
// back to them. The first is free almost always; the rest are for a port
// another program holds. They stay below Linux's ephemeral range
// (32768-60999), where the system hands out ports to anything that asks.
func Ports(key string) []int {
	h := fnv.New32a()
	h.Write([]byte(key))
	sum := h.Sum32()
	out := make([]int, 8)
	for i := range out {
		out[i] = 20000 + int((sum+uint32(i)*7919)%12768)
	}
	return out
}

// Running is the URL where another mdlive already serves key on this
// machine, or "".
func Running(key string) string {
	c := http.Client{Timeout: 400 * time.Millisecond}
	for _, p := range Ports(key) {
		url := fmt.Sprintf("http://127.0.0.1:%d/", p)
		resp, err := c.Get(url + SourcePath[1:])
		if err != nil {
			continue
		}
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		resp.Body.Close()
		if resp.StatusCode == http.StatusOK && string(b) == key {
			return url
		}
	}
	return ""
}

// ListenOwn binds host on key's own port (see Ports), the first of them not
// held by another program, and a free one if all are.
func (s *Server) ListenOwn(ctx context.Context, host, key string) (string, error) {
	return ListenHandlerOwn(ctx, s, host, key)
}

// ListenHandlerOwn is ListenOwn for any handler (a Hub).
func ListenHandlerOwn(ctx context.Context, h http.Handler, host, key string) (string, error) {
	for _, p := range Ports(key) {
		url, err := ListenHandler(ctx, h, net.JoinHostPort(host, strconv.Itoa(p)))
		if err == nil || !errors.Is(err, syscall.EADDRINUSE) {
			return url, err
		}
	}
	return ListenHandler(ctx, h, net.JoinHostPort(host, "0"))
}

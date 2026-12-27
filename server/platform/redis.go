package platform

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// RedisClient is a minimal zero-dependency RESP2 client for real-time queues, pub/sub, and delta sync versions.
type RedisClient struct {
	addr     string
	password string
	mu       sync.Mutex
}

// NewRedisClient parses REDIS_URL (e.g. redis://redis:6379/0) and returns a lightweight client.
func NewRedisClient(rawURL string) *RedisClient {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return nil
	}
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return nil
	}
	host := u.Host
	if !strings.Contains(host, ":") {
		host += ":6379"
	}
	pass, _ := u.User.Password()
	return &RedisClient{addr: host, password: pass}
}

func (c *RedisClient) exec(ctx context.Context, args ...string) (string, error) {
	if c == nil {
		return "", fmt.Errorf("redis not configured")
	}
	d := net.Dialer{Timeout: 2 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", c.addr)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))

	rw := bufio.NewReadWriter(bufio.NewReader(conn), bufio.NewWriter(conn))
	writeCmd := func(cmd ...string) error {
		if _, err := fmt.Fprintf(rw, "*%d\r\n", len(cmd)); err != nil {
			return err
		}
		for _, a := range cmd {
			if _, err := fmt.Fprintf(rw, "$%d\r\n%s\r\n", len(a), a); err != nil {
				return err
			}
		}
		return rw.Flush()
	}
	if c.password != "" {
		if err := writeCmd("AUTH", c.password); err != nil {
			return "", err
		}
		if _, err := rw.ReadString('\n'); err != nil {
			return "", err
		}
	}
	if err := writeCmd(args...); err != nil {
		return "", err
	}
	line, err := rw.ReadString('\n')
	if err != nil {
		return "", err
	}
	line = strings.TrimRight(line, "\r\n")
	if strings.HasPrefix(line, "-") {
		return "", fmt.Errorf("redis error: %s", line)
	}
	if strings.HasPrefix(line, "$") {
		n, _ := strconv.Atoi(line[1:])
		if n < 0 {
			return "", nil
		}
		buf := make([]byte, n+2)
		if _, err := rw.Read(buf); err != nil {
			return "", err
		}
		return string(buf[:n]), nil
	}
	return line, nil
}

// Ping verifies connectivity to Redis.
func (c *RedisClient) Ping(ctx context.Context) error {
	if c == nil {
		return fmt.Errorf("redis not configured")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	res, err := c.exec(ctx, "PING")
	if err != nil {
		return err
	}
	if !strings.Contains(strings.ToUpper(res), "PONG") {
		return fmt.Errorf("unexpected PING response: %s", res)
	}
	return nil
}

// Publish emits a real-time event onto a Redis channel (best-effort).
func (c *RedisClient) Publish(ctx context.Context, channel, payload string) error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	_, err := c.exec(ctx, "PUBLISH", channel, payload)
	return err
}

// NextToken atomically increments a per-tenant daily OPD queue counter.
func (c *RedisClient) NextToken(ctx context.Context, tenantID, doctorID, day string) (int64, error) {
	if c == nil {
		return 0, fmt.Errorf("redis not configured")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	key := fmt.Sprintf("queue:%s:%s:%s", tenantID, doctorID, day)
	res, err := c.exec(ctx, "INCR", key)
	if err != nil {
		return 0, err
	}
	_, _ = c.exec(ctx, "EXPIRE", key, "172800")
	return strconv.ParseInt(strings.TrimPrefix(res, ":"), 10, 64)
}

// Subscribe opens a dedicated RESP2 Pub/Sub connection and invokes onMessage for each payload
// until ctx is cancelled or the connection closes.
func (c *RedisClient) Subscribe(ctx context.Context, channel string, onMessage func(payload string)) error {
	if c == nil {
		return fmt.Errorf("redis not configured")
	}
	d := net.Dialer{Timeout: 3 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", c.addr)
	if err != nil {
		return err
	}
	defer conn.Close()
	go func() {
		<-ctx.Done()
		_ = conn.Close()
	}()

	rw := bufio.NewReadWriter(bufio.NewReader(conn), bufio.NewWriter(conn))
	writeCmd := func(cmd ...string) error {
		if _, err := fmt.Fprintf(rw, "*%d\r\n", len(cmd)); err != nil {
			return err
		}
		for _, a := range cmd {
			if _, err := fmt.Fprintf(rw, "$%d\r\n%s\r\n", len(a), a); err != nil {
				return err
			}
		}
		return rw.Flush()
	}
	if c.password != "" {
		if err := writeCmd("AUTH", c.password); err != nil {
			return err
		}
		if _, err := rw.ReadString('\n'); err != nil {
			return err
		}
	}
	if err := writeCmd("SUBSCRIBE", channel); err != nil {
		return err
	}

	readBulk := func() (string, error) {
		hdr, err := rw.ReadString('\n')
		if err != nil {
			return "", err
		}
		hdr = strings.TrimRight(hdr, "\r\n")
		if strings.HasPrefix(hdr, ":") {
			return hdr[1:], nil
		}
		if !strings.HasPrefix(hdr, "$") {
			return hdr, nil
		}
		n, err := strconv.Atoi(hdr[1:])
		if err != nil || n < 0 {
			return "", err
		}
		buf := make([]byte, n+2)
		read := 0
		for read < len(buf) {
			k, err := rw.Read(buf[read:])
			if err != nil {
				return "", err
			}
			read += k
		}
		return string(buf[:n]), nil
	}

	for {
		line, err := rw.ReadString('\n')
		if err != nil {
			return err
		}
		line = strings.TrimRight(line, "\r\n")
		if !strings.HasPrefix(line, "*") {
			continue
		}
		count, err := strconv.Atoi(line[1:])
		if err != nil || count < 3 {
			continue
		}
		parts := make([]string, count)
		for i := 0; i < count; i++ {
			p, err := readBulk()
			if err != nil {
				return err
			}
			parts[i] = p
		}
		if parts[0] == "message" && parts[1] == channel {
			onMessage(parts[2])
		}
	}
}

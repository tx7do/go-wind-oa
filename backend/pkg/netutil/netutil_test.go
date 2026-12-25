package netutil

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClientIPFromRequest(t *testing.T) {
	// 确保测试结束恢复默认可信代理网段
	t.Cleanup(func() {
		SetTrustedProxies(defaultTrustedProxyCIDRs())
	})
	SetTrustedProxies(defaultTrustedProxyCIDRs())

	if got := ClientIPFromRequest(nil); got != "" {
		t.Fatalf("nil req = %q, want empty", got)
	}

	// 直连公网 IP：忽略伪造的 XFF 和 X-Real-IP
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "203.0.113.10:12345"
	req.Header.Set("X-Forwarded-For", "1.2.3.4, 5.6.7.8")
	req.Header.Set("X-Real-IP", "9.9.9.9")
	if got := ClientIPFromRequest(req); got != "203.0.113.10" {
		t.Fatalf("untrusted peer with spoofed XFF = %q, want 203.0.113.10", got)
	}

	// 直连可信代理：从右向左跳过可信跳，取第一个公网 IP
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.1:8080"
	req.Header.Set("X-Forwarded-For", "1.1.1.1, 198.51.100.42, 172.16.0.5")
	if got := ClientIPFromRequest(req); got != "198.51.100.42" {
		t.Fatalf("trusted peer XFF = %q, want 198.51.100.42", got)
	}

	// 整条 XFF 都是可信跳：取最左侧 IP
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "127.0.0.1:8080"
	req.Header.Set("X-Forwarded-For", "10.1.1.1, 192.168.1.1")
	if got := ClientIPFromRequest(req); got != "10.1.1.1" {
		t.Fatalf("all-trusted XFF = %q, want 10.1.1.1", got)
	}

	// XFF 为空时回退到 X-Real-IP（可信代理前提下）
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "127.0.0.1:8080"
	req.Header.Set("X-Real-IP", "198.51.100.7")
	if got := ClientIPFromRequest(req); got != "198.51.100.7" {
		t.Fatalf("trusted peer X-Real-IP = %q, want 198.51.100.7", got)
	}

	// SetTrustedProxies 传空切片表示不信任任何代理
	SetTrustedProxies([]string{})
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "127.0.0.1:8080"
	req.Header.Set("X-Forwarded-For", "198.51.100.7")
	if got := ClientIPFromRequest(req); got != "127.0.0.1" {
		t.Fatalf("empty trusted proxies = %q, want 127.0.0.1", got)
	}

	// 支持单 IP（无掩码）与忽略非法 CIDR
	SetTrustedProxies([]string{"127.0.0.1", "::1", "not-a-cidr", ""})
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "127.0.0.1:8080"
	req.Header.Set("X-Forwarded-For", "198.51.100.9")
	if got := ClientIPFromRequest(req); got != "198.51.100.9" {
		t.Fatalf("single IP trusted proxy = %q, want 198.51.100.9", got)
	}
}

func TestIsBlockedIP(t *testing.T) {
	blocked := []string{
		"127.0.0.1",
		"10.0.0.1",
		"172.16.0.1",
		"192.168.1.1",
		"169.254.169.254",
		"0.0.0.0",
		"224.0.0.1",
		"::1",
		"fc00::1",
	}
	for _, s := range blocked {
		if !isBlockedIP(net.ParseIP(s)) {
			t.Fatalf("expected %s to be blocked", s)
		}
	}
	if !isBlockedIP(nil) {
		t.Fatal("nil IP must be blocked")
	}
	allowed := []string{"8.8.8.8", "1.1.1.1", "203.0.113.5"}
	for _, s := range allowed {
		if isBlockedIP(net.ParseIP(s)) {
			t.Fatalf("expected %s to be allowed", s)
		}
	}
}

func TestValidateURL(t *testing.T) {
	if _, err := ValidateURL("https://example.com/path"); err != nil {
		t.Fatalf("valid https failed: %v", err)
	}
	if _, err := ValidateURL("http://example.com"); err != nil {
		t.Fatalf("valid http failed: %v", err)
	}
	for _, bad := range []string{
		"file:///etc/passwd",
		"ftp://example.com",
		"javascript:alert(1)",
		"http://",
		"://bad",
	} {
		if _, err := ValidateURL(bad); err == nil {
			t.Fatalf("expected error for %q", bad)
		}
	}
}

func TestSafeHTTPClientAndLimitReader(t *testing.T) {
	cli := SafeHTTPClient()
	if cli == nil || cli.Timeout != safeHTTPTimeout {
		t.Fatalf("unexpected SafeHTTPClient: %+v", cli)
	}
	r := LimitReader(strings.NewReader("hello"))
	b, err := io.ReadAll(r)
	if err != nil || string(b) != "hello" {
		t.Fatalf("LimitReader got %q, err=%v", string(b), err)
	}
}

package netutil

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-kratos/kratos/v2/transport"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/stretchr/testify/assert"
)

type fakeNonHTTPTransport struct{}

func (f *fakeNonHTTPTransport) Kind() transport.Kind            { return transport.KindGRPC }
func (f *fakeNonHTTPTransport) Endpoint() string                { return "" }
func (f *fakeNonHTTPTransport) Operation() string               { return "" }
func (f *fakeNonHTTPTransport) RequestHeader() transport.Header { return nil }
func (f *fakeNonHTTPTransport) ReplyHeader() transport.Header   { return nil }

type fakeHTTPTransport struct {
	req *http.Request
}

func (f *fakeHTTPTransport) Kind() transport.Kind            { return transport.KindHTTP }
func (f *fakeHTTPTransport) Endpoint() string                { return "" }
func (f *fakeHTTPTransport) Operation() string               { return "" }
func (f *fakeHTTPTransport) RequestHeader() transport.Header { return nil }
func (f *fakeHTTPTransport) ReplyHeader() transport.Header   { return nil }
func (f *fakeHTTPTransport) Request() *http.Request          { return f.req }
func (f *fakeHTTPTransport) PathTemplate() string            { return "/" }

var _ khttp.Transporter = (*fakeHTTPTransport)(nil)

func TestClientIPFromContext_AndHeaderFromContext(t *testing.T) {
	// Empty context
	assert.Equal(t, "", ClientIPFromContext(context.Background()))
	assert.Nil(t, HeaderFromContext(context.Background()))

	// Non-HTTP transport
	grpcCtx := transport.NewServerContext(context.Background(), &fakeNonHTTPTransport{})
	assert.Equal(t, "", ClientIPFromContext(grpcCtx))
	assert.Nil(t, HeaderFromContext(grpcCtx))

	// HTTP transport with nil request
	nilReqCtx := transport.NewServerContext(context.Background(), &fakeHTTPTransport{req: nil})
	assert.Equal(t, "", ClientIPFromContext(nilReqCtx))
	assert.Nil(t, HeaderFromContext(nilReqCtx))

	// Valid HTTP transport
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "203.0.113.9:4321"
	req.Header.Set("X-Test-Header", "hello")
	httpCtx := transport.NewServerContext(context.Background(), &fakeHTTPTransport{req: req})

	assert.Equal(t, "203.0.113.9", ClientIPFromContext(httpCtx))
	hdr := HeaderFromContext(httpCtx)
	if assert.NotNil(t, hdr) {
		assert.Equal(t, "hello", hdr.Get("X-Test-Header"))
	}
}

func TestIPFromRemoteAddr_EdgeCases(t *testing.T) {
	assert.Equal(t, "", ipFromRemoteAddr(""))
	assert.Equal(t, "203.0.113.5", ipFromRemoteAddr("203.0.113.5"))
	assert.Equal(t, "::1", ipFromRemoteAddr("[::1]:8080"))
	assert.Equal(t, "bad:addr:port", ipFromRemoteAddr("bad:addr:port"))
}

func TestClientIPFromRequest_TrustedProxyFallbacks(t *testing.T) {
	t.Cleanup(func() { SetTrustedProxies(defaultTrustedProxyCIDRs()) })
	SetTrustedProxies(defaultTrustedProxyCIDRs())

	// Trusted proxy with invalid XFF and valid X-Real-IP
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "127.0.0.1:8080"
	req.Header.Set("X-Forwarded-For", "not-an-ip, , also-bad")
	req.Header.Set("X-Real-IP", "198.51.100.55")
	assert.Equal(t, "198.51.100.55", ClientIPFromRequest(req))

	// Trusted proxy with no XFF and no X-Real-IP falls back to peer IP
	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	req2.RemoteAddr = "127.0.0.1:8080"
	assert.Equal(t, "127.0.0.1", ClientIPFromRequest(req2))
}

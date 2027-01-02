package driver

import (
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKratosDriver_NameAndRegisterAddrResolver(t *testing.T) {
	d := new(kratosDriver)
	assert.Equal(t, Name, d.GetName())
	d.RegisterAddrResolver()
}

func TestKratosDriver_RegisterService_OfflineCases(t *testing.T) {
	d := new(kratosDriver)

	// Empty target is a no-op
	require.NoError(t, d.RegisterService("", "localhost:36790"))

	// Invalid URL
	require.Error(t, d.RegisterService("://bad-url", "localhost:36790"))

	// Consul is explicitly unimplemented
	err := d.RegisterService("consul://127.0.0.1:8500/dtm-service", "localhost:36790")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "consul")

	// Unknown scheme
	err = d.RegisterService("zookeeper://127.0.0.1:2181/dtm-service", "localhost:36790")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown scheme")
}

func TestKratosDriver_RegisterGrpcService_Etcd(t *testing.T) {
	// Skip when local etcd is not reachable instead of hanging/sleeping 60s.
	conn, err := net.DialTimeout("tcp", "127.0.0.1:2379", 300*time.Millisecond)
	if err != nil {
		t.Skipf("local etcd unreachable at 127.0.0.1:2379: %v", err)
	}
	_ = conn.Close()

	d := new(kratosDriver)
	require.NoError(t, d.RegisterService("etcd://127.0.0.1:2379/dtm-service", "localhost:36790"))
}

func TestKratosDriver_ParseServerMethod(t *testing.T) {
	d := new(kratosDriver)

	server, method, err := d.ParseServerMethod("127.0.0.1:8080/pkg.Service/Method")
	require.NoError(t, err)
	assert.Equal(t, "127.0.0.1:8080", server)
	assert.Equal(t, "/pkg.Service/Method", method)

	_, _, err = d.ParseServerMethod("no-slash-here")
	require.Error(t, err)

	server, method, err = d.ParseServerMethod("discovery:///dtm-service/pkg.Service/Method")
	require.NoError(t, err)
	assert.Equal(t, "discovery:///dtm-service", server)
	assert.Equal(t, "/pkg.Service/Method", method)

	server, method, err = d.ParseServerMethod("http://[::1]:bad")
	require.NoError(t, err)
	assert.Equal(t, "", server)
	assert.Equal(t, "", method)
}

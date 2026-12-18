package certinfo

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// tlsServer starts a TLS server with a self-signed certificate valid for the given
// names/IPs and validity window. It returns the address and the certificate (as roots pool).
func tlsServer(t *testing.T, notBefore, notAfter time.Time, dns []string, ips []net.IP) (addr string, pool *x509.CertPool, pemBytes []byte) {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)

	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(4242),
		Subject:               pkix.Name{CommonName: "certinfo test"},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
		DNSNames:              dns,
		IPAddresses:           ips,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	require.NoError(t, err)
	cert, err := x509.ParseCertificate(der)
	require.NoError(t, err)

	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
	srv.StartTLS()
	t.Cleanup(srv.Close)

	pool = x509.NewCertPool()
	pool.AddCert(cert)

	return srv.Listener.Addr().String(), pool, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}

var (
	localIPs = []net.IP{net.ParseIP("127.0.0.1")}
	now      = time.Now()
)

func TestValidCertificate(t *testing.T) {

	addr, pool, _ := tlsServer(t, now.Add(-time.Hour), now.Add(30*24*time.Hour), nil, localIPs)

	info, err := NewFromURLContext(context.Background(), addr, Options{RootCAs: pool})
	require.NoError(t, err)
	assert.NoError(t, info.VerifyError())

	cert, ok := info.Certificate()
	require.True(t, ok)
	assert.Equal(t, "certinfo test", cert.CommonName)
	assert.Equal(t, "1092", cert.Serial) // 4242 in hex
	assert.Len(t, cert.Fingerprint, 64)
	assert.Equal(t, []string{"127.0.0.1"}, cert.IPAddresses)
	assert.True(t, cert.IsCA)
	assert.False(t, cert.Expired(now))
	assert.InDelta(t, 30, cert.DaysLeft(now), 1)
}

func TestUnknownAuthority(t *testing.T) {

	addr, _, _ := tlsServer(t, now.Add(-time.Hour), now.Add(time.Hour), nil, localIPs)

	// no RootCAs: the self-signed certificate is not trusted, but data is still returned
	info, err := NewFromURLContext(context.Background(), addr, Options{})
	require.NoError(t, err)
	assert.Error(t, info.VerifyError())
	assert.Len(t, info.Certificates(), 1)
}

func TestExpiredCertificate(t *testing.T) {

	addr, pool, _ := tlsServer(t, now.Add(-48*time.Hour), now.Add(-24*time.Hour), nil, localIPs)

	info, err := NewFromURLContext(context.Background(), addr, Options{RootCAs: pool})
	require.NoError(t, err)
	require.Error(t, info.VerifyError())

	cert, _ := info.Certificate()
	assert.True(t, cert.Expired(now))
	assert.Negative(t, cert.DaysLeft(now))
}

func TestHostnameMismatch(t *testing.T) {

	addr, pool, _ := tlsServer(t, now.Add(-time.Hour), now.Add(time.Hour), []string{"other.example"}, nil)

	info, err := NewFromURLContext(context.Background(), addr, Options{RootCAs: pool})
	require.NoError(t, err)
	var hostErr x509.HostnameError
	assert.ErrorAs(t, info.VerifyError(), &hostErr)
}

func TestInsecureSkipsVerification(t *testing.T) {

	addr, _, _ := tlsServer(t, now.Add(-time.Hour), now.Add(time.Hour), nil, localIPs)

	info, err := NewFromURLContext(context.Background(), addr, Options{Insecure: true})
	require.NoError(t, err)
	assert.NoError(t, info.VerifyError())
	assert.Len(t, info.Certificates(), 1)
}

func TestNotTLS(t *testing.T) {

	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()

	_, err := NewFromURLContext(context.Background(), srv.Listener.Addr().String(), Options{})
	assert.ErrorIs(t, err, ErrNoTLSConnection)
}

func TestTimeout(t *testing.T) {

	// accepts connections but never answers the handshake
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer l.Close()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			defer c.Close()
		}
	}()

	start := time.Now()
	_, err = NewFromURLContext(context.Background(), l.Addr().String(), Options{Timeout: 200 * time.Millisecond})
	assert.Error(t, err)
	assert.Less(t, time.Since(start), 3*time.Second)
}

func TestConnectionRefused(t *testing.T) {

	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := l.Addr().String()
	l.Close()

	_, err = NewFromURL(addr, 2, false)
	assert.Error(t, err)
}

func TestFromBytesAndFile(t *testing.T) {

	_, _, pemBytes := tlsServer(t, now.Add(-time.Hour), now.Add(time.Hour), nil, localIPs)

	info, err := NewFromBytes(pemBytes)
	require.NoError(t, err)
	assert.Len(t, info.Summaries(), 1)

	file := filepath.Join(t.TempDir(), "cert.pem")
	require.NoError(t, os.WriteFile(file, pemBytes, 0600))
	info, err = NewFromFile(file)
	require.NoError(t, err)
	assert.Len(t, info.Summaries(), 1)

	_, err = NewFromBytes([]byte("nope"))
	assert.ErrorIs(t, err, ErrUnparseableFile)

	_, err = NewFromFile(filepath.Join(t.TempDir(), "missing"))
	assert.Error(t, err)
}

func TestCleanURI(t *testing.T) {
	for in, want := range map[string]string{
		"example.com":              "example.com:443",
		"https://example.com/path": "example.com:443",
		"example.com:8443":         "example.com:8443",
		"https://[::1]:9000":       "[::1]:9000",
		"https://[::1]":            "[::1]:443",
	} {
		got, err := cleanURI(in)
		require.NoError(t, err, in)
		assert.Equal(t, want, got, in)
	}
}

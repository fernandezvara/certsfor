// Package certinfo reads X.509 certificates from remote TLS servers, PEM files
// or PEM bytes and exposes their data. It does no rendering: presentation is
// up to the caller.
package certinfo

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"net"
	"net/url"
	"os"
	"strings"
	"time"
)

// errors
var (
	ErrNoTLSConnection = errors.New("URL is not a TLS connection")
	ErrUnparseableFile = errors.New("unparseable file")
)

const defaultTimeout = 5 * time.Second

// Options modify how a remote server is queried.
type Options struct {
	// Timeout for the whole network operation (default 5s).
	Timeout time.Duration
	// Insecure skips the chain/hostname verification. VerifyError is then never set.
	Insecure bool
	// RootCAs is the pool used to verify the chain (default: system roots).
	RootCAs *x509.CertPool
}

// Certificate is the summary of one X.509 certificate.
type Certificate struct {
	CommonName  string
	Subject     string
	Issuer      string
	Serial      string // hexadecimal
	Fingerprint string // SHA-256 of the DER encoding, lowercase hexadecimal
	NotBefore   time.Time
	NotAfter    time.Time
	DNSNames    []string
	IPAddresses []string
	IsCA        bool
}

// DaysLeft returns the whole days until the certificate expires, negative if already expired.
func (c Certificate) DaysLeft(now time.Time) int {
	return int(c.NotAfter.Sub(now).Hours() / 24)
}

// Expired reports whether the certificate is expired at the given time.
func (c Certificate) Expired(now time.Time) bool {
	return !now.Before(c.NotAfter)
}

// CertInfo holds the certificate/s read from a source.
type CertInfo struct {
	certs       []*x509.Certificate
	verifyError error
}

// NewFromURL returns a CertInfo for a URL or host[:port] (port defaults to 443).
// timeout is expressed in seconds.
func NewFromURL(uri string, timeout int64, insecure bool) (CertInfo, error) {
	return NewFromURLContext(context.Background(), uri, Options{
		Timeout:  time.Duration(timeout) * time.Second,
		Insecure: insecure,
	})
}

// NewFromURLContext connects to the server and reads its certificate chain.
//
// A verified handshake is tried first. If the certificate does not verify
// (expired, unknown issuer, hostname mismatch...) the chain is read again
// without verification and the reason is available through VerifyError, so a
// bad certificate is data, not an error. Network, DNS or non-TLS failures are
// returned as errors.
func NewFromURLContext(ctx context.Context, uri string, opts Options) (CertInfo, error) {

	hostPort, err := cleanURI(uri)
	if err != nil {
		return CertInfo{}, err
	}

	if opts.Timeout <= 0 {
		opts.Timeout = defaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, opts.Timeout)
	defer cancel()

	if !opts.Insecure {
		certs, err := dial(ctx, hostPort, false, opts.RootCAs)
		if err == nil {
			return CertInfo{certs: certs}, nil
		}
		var verr *tls.CertificateVerificationError
		if !errors.As(err, &verr) {
			return CertInfo{}, mapDialError(err)
		}
		certs, err2 := dial(ctx, hostPort, true, opts.RootCAs)
		if err2 != nil {
			return CertInfo{}, mapDialError(err2)
		}
		return CertInfo{certs: certs, verifyError: verr}, nil
	}

	certs, err := dial(ctx, hostPort, true, opts.RootCAs)
	if err != nil {
		return CertInfo{}, mapDialError(err)
	}
	return CertInfo{certs: certs}, nil
}

func dial(ctx context.Context, hostPort string, skipVerify bool, roots *x509.CertPool) ([]*x509.Certificate, error) {

	d := tls.Dialer{
		Config: &tls.Config{
			InsecureSkipVerify: skipVerify, // #nosec G402 -- explicit, reported through VerifyError
			RootCAs:            roots,
		},
	}

	conn, err := d.DialContext(ctx, "tcp", hostPort)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	return conn.(*tls.Conn).ConnectionState().PeerCertificates, nil
}

func mapDialError(err error) error {
	var rh tls.RecordHeaderError
	if errors.As(err, &rh) {
		return ErrNoTLSConnection
	}
	return err
}

// NewFromBytes returns a CertInfo from certificate bytes (PEM)
func NewFromBytes(certBytes []byte) (CertInfo, error) {

	var c CertInfo
	err := c.fromBytes(certBytes)
	return c, err
}

// NewFromFile returns a CertInfo from a certificate file (PEM)
func NewFromFile(filename string) (CertInfo, error) {

	certBytes, err := os.ReadFile(filename)
	if err != nil {
		return CertInfo{}, err
	}

	return NewFromBytes(certBytes)
}

func cleanURI(input string) (string, error) {

	if !strings.Contains(input, "://") {
		input = "https://" + input
	}

	u, err := url.Parse(input)
	if err != nil {
		return "", err
	}

	port := u.Port()
	if port == "" {
		port = "443"
	}

	return net.JoinHostPort(u.Hostname(), port), nil
}

func (c *CertInfo) fromBytes(certBytes []byte) error {

	block, _ := pem.Decode(certBytes)
	if block == nil {
		return ErrUnparseableFile
	}

	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return err
	}
	c.certs = append(c.certs, cert)

	return nil
}

// Certificates returns the raw certificates (leaf first when read from a server)
func (c *CertInfo) Certificates() []*x509.Certificate {
	return c.certs
}

// VerifyError is the reason why the server certificate did not verify (nil if
// it verified, or if no verification was done: files, Insecure option).
func (c *CertInfo) VerifyError() error {
	return c.verifyError
}

// Certificate returns the summary of the first (leaf) certificate; ok is false when there is none.
func (c *CertInfo) Certificate() (cert Certificate, ok bool) {
	if len(c.certs) == 0 {
		return Certificate{}, false
	}
	return summarize(c.certs[0]), true
}

// Summaries returns the summary of every certificate, in order.
func (c *CertInfo) Summaries() []Certificate {

	out := make([]Certificate, 0, len(c.certs))
	for _, cert := range c.certs {
		out = append(out, summarize(cert))
	}
	return out
}

func summarize(cert *x509.Certificate) Certificate {

	sum := sha256.Sum256(cert.Raw)
	ips := make([]string, 0, len(cert.IPAddresses))
	for _, ip := range cert.IPAddresses {
		ips = append(ips, ip.String())
	}

	return Certificate{
		CommonName:  cert.Subject.CommonName,
		Subject:     cert.Subject.String(),
		Issuer:      cert.Issuer.String(),
		Serial:      cert.SerialNumber.Text(16),
		Fingerprint: hex.EncodeToString(sum[:]),
		NotBefore:   cert.NotBefore,
		NotAfter:    cert.NotAfter,
		DNSNames:    cert.DNSNames,
		IPAddresses: ips,
		IsCA:        cert.IsCA,
	}
}

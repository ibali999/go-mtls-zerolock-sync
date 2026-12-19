package mtls

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"strings"
)

var (
	ErrMissingPeerCert     = errors.New("mtls: client certificate required")
	ErrWeakCurve           = errors.New("mtls: ECDSA P-256 or stronger key required")
	ErrFingerprintMismatch = errors.New("mtls: tenant SHA-256 certificate fingerprint mismatch")
)

// CertFingerprintSHA256 computes the canonical lowercase hex SHA-256 digest of a DER X.509 certificate.
func CertFingerprintSHA256(cert *x509.Certificate) string {
	sum := sha256.Sum256(cert.Raw)
	return hex.EncodeToString(sum[:])
}

// VerifyTenantCert validates an ECDSA P-256+ client certificate against an expected pinned SHA-256 fingerprint
// in constant time to prevent timing side-channels at the mTLS edge.
func VerifyTenantCert(cert *x509.Certificate, expectedHexSHA256 string) error {
	if cert == nil || len(cert.Raw) == 0 {
		return ErrMissingPeerCert
	}
	pub, ok := cert.PublicKey.(*ecdsa.PublicKey)
	if !ok || (pub.Curve != elliptic.P256() && pub.Curve != elliptic.P384()) {
		return ErrWeakCurve
	}
	actual := CertFingerprintSHA256(cert)
	expected := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(expectedHexSHA256, ":", "")))
	if len(actual) != len(expected) || subtle.ConstantTimeCompare([]byte(actual), []byte(expected)) != 1 {
		return ErrFingerprintMismatch
	}
	return nil
}

// StrictServerTLSConfig builds a TLS 1.3-only mutual authentication config pinned to a private Root CA pool.
func StrictServerTLSConfig(clientCAPool *x509.CertPool) *tls.Config {
	return &tls.Config{
		MinVersion: tls.VersionTLS13,
		MaxVersion: tls.VersionTLS13,
		ClientAuth: tls.RequireAndVerifyClientCert,
		ClientCAs:  clientCAPool,
		CurvePreferences: []tls.CurveID{
			tls.X25519,
			tls.CurveP256,
		},
	}
}

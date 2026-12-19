package mtls

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"testing"
	"time"
)

func generateTestCert(t *testing.T) *x509.Certificate {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tpl := &x509.Certificate{
		SerialNumber: big.NewInt(20261219),
		Subject:      pkix.Name{CommonName: "warehouse-node-01.alsaeedisoft.com"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return cert
}

func TestVerifyTenantCertConstantTime(t *testing.T) {
	cert := generateTestCert(t)
	fp := CertFingerprintSHA256(cert)
	if err := VerifyTenantCert(cert, fp); err != nil {
		t.Fatalf("expected valid ECDSA-P256 cert fingerprint match, got %v", err)
	}
	if err := VerifyTenantCert(cert, "0000000000000000000000000000000000000000000000000000000000000000"); err != ErrFingerprintMismatch {
		t.Fatalf("expected ErrFingerprintMismatch, got %v", err)
	}
}

func BenchmarkVerifyTenantCert(b *testing.B) {
	priv, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tpl := &x509.Certificate{SerialNumber: big.NewInt(1)}
	der, _ := x509.CreateCertificate(rand.Reader, tpl, tpl, &priv.PublicKey, priv)
	cert, _ := x509.ParseCertificate(der)
	fp := CertFingerprintSHA256(cert)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = VerifyTenantCert(cert, fp)
	}
}

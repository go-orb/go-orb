package tls

import (
	"crypto/x509"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestGenTLSConfigNoEmptyDNSNamesAndValidALPN(t *testing.T) {
	cfg, err := GenTLSConfig("localhost:8080", "127.0.0.1:8080")
	if err != nil {
		t.Fatalf("GenTLSConfig: %v", err)
	}

	if !slices.Contains(cfg.NextProtos, "h2") {
		t.Fatalf("expected h2 in NextProtos, got %v", cfg.NextProtos)
	}

	cert, err := x509.ParseCertificate(cfg.Certificates[0].Certificate[0])
	if err != nil {
		t.Fatalf("ParseCertificate: %v", err)
	}

	for _, name := range cert.DNSNames {
		if name == "" {
			t.Fatalf("found empty DNS SAN in generated cert: %v", cert.DNSNames)
		}
	}

	if !slices.Contains(cert.DNSNames, "localhost") {
		t.Fatalf("expected localhost in DNSNames, got %v", cert.DNSNames)
	}
}

func TestCertificateQuicValidDates(t *testing.T) {
	c, err := CertificateQuic()
	if err != nil {
		t.Fatalf("CertificateQuic: %v", err)
	}

	parsed, err := x509.ParseCertificate(c.Certificate[0])
	if err != nil {
		t.Fatalf("ParseCertificate: %v", err)
	}

	now := time.Now()
	if now.Before(parsed.NotBefore) || now.After(parsed.NotAfter) {
		t.Fatalf("CertificateQuic not valid now (%v): [%v, %v]", now, parsed.NotBefore, parsed.NotAfter)
	}
}

func TestLoadCertPoolRejectsInvalidPEM(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "bad.pem")

	err := os.WriteFile(tmp, []byte("not a pem"), 0o600)
	if err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	_, err = loadCertPool([]string{tmp})
	if err == nil {
		t.Fatal("expected error for invalid PEM CA file")
	}
}

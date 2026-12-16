package caagent

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"strings"
	"time"
)

type PKICertOptions struct {
	CommonName string
	DNSNames   []string
	IPs        []net.IP
	Days       int
	Server     bool
}

func InitRootCA(certPath, keyPath string, opts PKICertOptions) error {
	if opts.CommonName == "" {
		opts.CommonName = "omnix-root-ca"
	}
	if opts.Days <= 0 {
		opts.Days = 3650
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	tmpl := &x509.Certificate{
		SerialNumber:          randomSerialBig(),
		Subject:               pkix.Name{CommonName: opts.CommonName},
		NotBefore:             time.Now().UTC().Add(-5 * time.Minute),
		NotAfter:              time.Now().UTC().Add(time.Duration(opts.Days) * 24 * time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		MaxPathLen:            1,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return err
	}
	return writeCertAndKey(certPath, keyPath, der, key)
}

func IssueIntermediateCA(rootCertPath, rootKeyPath, certPath, keyPath string, opts PKICertOptions) error {
	if opts.CommonName == "" {
		opts.CommonName = "omnix-intermediate-ca"
	}
	if opts.Days <= 0 {
		opts.Days = 1825
	}
	rootCert, rootKey, err := loadCertAndKey(rootCertPath, rootKeyPath)
	if err != nil {
		return err
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	tmpl := &x509.Certificate{
		SerialNumber:          randomSerialBig(),
		Subject:               pkix.Name{CommonName: opts.CommonName},
		NotBefore:             time.Now().UTC().Add(-5 * time.Minute),
		NotAfter:              time.Now().UTC().Add(time.Duration(opts.Days) * 24 * time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		MaxPathLenZero:        false,
		MaxPathLen:            0,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, rootCert, &key.PublicKey, rootKey)
	if err != nil {
		return err
	}
	return writeCertAndKey(certPath, keyPath, der, key)
}

func IssueClientCert(caCertPath, caKeyPath, certPath, keyPath string, opts PKICertOptions) error {
	if opts.CommonName == "" {
		return fmt.Errorf("common name required")
	}
	if opts.Days <= 0 {
		opts.Days = 365
	}
	caCert, caKey, err := loadCertAndKey(caCertPath, caKeyPath)
	if err != nil {
		return err
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	usage := []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}
	if opts.Server {
		usage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
	}
	tmpl := &x509.Certificate{
		SerialNumber: randomSerialBig(),
		Subject:      pkix.Name{CommonName: opts.CommonName},
		NotBefore:    time.Now().UTC().Add(-5 * time.Minute),
		NotAfter:     time.Now().UTC().Add(time.Duration(opts.Days) * 24 * time.Hour),
		ExtKeyUsage:  usage,
		KeyUsage:     x509.KeyUsageDigitalSignature,
		DNSNames:     opts.DNSNames,
		IPAddresses:  opts.IPs,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, caCert, &key.PublicKey, caKey)
	if err != nil {
		return err
	}
	return writeCertAndKey(certPath, keyPath, der, key)
}

func VerifyCertChain(caCertPath, certPath string) error {
	caPEM, err := os.ReadFile(caCertPath)
	if err != nil {
		return fmt.Errorf("read ca: %w", err)
	}
	certPEM, err := os.ReadFile(certPath)
	if err != nil {
		return fmt.Errorf("read cert: %w", err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(caPEM) {
		return fmt.Errorf("invalid ca cert")
	}
	block, _ := pem.Decode(certPEM)
	if block == nil {
		return fmt.Errorf("invalid cert pem")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return fmt.Errorf("parse cert: %w", err)
	}
	_, err = cert.Verify(x509.VerifyOptions{Roots: roots, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageAny}})
	if err != nil {
		// try without specific key usage for CA/intermediate verification
		_, err2 := cert.Verify(x509.VerifyOptions{Roots: roots})
		if err2 != nil {
			return err
		}
	}
	fmt.Printf("ok: subject=%s issuer=%s notAfter=%s\n", cert.Subject.CommonName, cert.Issuer.CommonName, cert.NotAfter.UTC().Format(time.RFC3339))
	return nil
}

func loadCertAndKey(certPath, keyPath string) (*x509.Certificate, *ecdsa.PrivateKey, error) {
	certPEM, err := os.ReadFile(certPath)
	if err != nil {
		return nil, nil, err
	}
	keyPEM, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, nil, err
	}
	certBlock, _ := pem.Decode(certPEM)
	if certBlock == nil {
		return nil, nil, fmt.Errorf("invalid cert pem: %s", certPath)
	}
	cert, err := x509.ParseCertificate(certBlock.Bytes)
	if err != nil {
		return nil, nil, err
	}
	keyBlock, _ := pem.Decode(keyPEM)
	if keyBlock == nil {
		return nil, nil, fmt.Errorf("invalid key pem: %s", keyPath)
	}
	key, err := x509.ParseECPrivateKey(keyBlock.Bytes)
	if err != nil {
		// try PKCS8
		k2, err2 := x509.ParsePKCS8PrivateKey(keyBlock.Bytes)
		if err2 != nil {
			return nil, nil, err
		}
		ec, ok := k2.(*ecdsa.PrivateKey)
		if !ok {
			return nil, nil, fmt.Errorf("unsupported key type")
		}
		return cert, ec, nil
	}
	return cert, key, nil
}

func writeCertAndKey(certPath, keyPath string, certDER []byte, key *ecdsa.PrivateKey) error {
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return err
	}
	if err := os.WriteFile(certPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER}), 0644); err != nil {
		return err
	}
	if err := os.WriteFile(keyPath, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0600); err != nil {
		return err
	}
	return nil
}

func randomSerialBig() *big.Int {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return big.NewInt(time.Now().UnixNano())
	}
	b[0] &= 0x7f
	n := new(big.Int).SetBytes(b)
	if n.Sign() == 0 {
		return big.NewInt(1)
	}
	return n
}

func ParseCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

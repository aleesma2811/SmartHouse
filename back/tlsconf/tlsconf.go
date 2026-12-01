package tlsconf

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"path/filepath"
)

// Carpeta donde se almacena el Secret
func dir() string {
	if d := os.Getenv("TLS_DIR"); d != "" {
		return d
	}
	return "/etc/ssl/certs/grpc"
}

func load() (tls.Certificate, *x509.CertPool, error) {
	d := dir()

	cert, err := tls.LoadX509KeyPair(filepath.Join(d, "tls.crt"), filepath.Join(d, "tls.key"))
	if err != nil {
		return tls.Certificate{}, nil, fmt.Errorf("cargar par de llaves: %w", err)
	}

	caPEM, err := os.ReadFile(filepath.Join(d, "ca.crt"))
	if err != nil {
		return tls.Certificate{}, nil, fmt.Errorf("leer CA: %w", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		return tls.Certificate{}, nil, fmt.Errorf("la CA no contiene certificados válidos")
	}
	return cert, pool, nil
}

// Server: presenta su certificado y exige que el cliente presente uno firmado por la CA.
func Server() (*tls.Config, error) {
	cert, pool, err := load()
	if err != nil {
		return nil, err
	}
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    pool,
		MinVersion:   tls.VersionTLS13,
	}, nil
}

// Client: presenta su certificado y verifica que el servidor sea serverName y esté firmado por la CA.
func Client(serverName string) (*tls.Config, error) {
	cert, pool, err := load()
	if err != nil {
		return nil, err
	}
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		RootCAs:      pool,
		ServerName:   serverName,
		MinVersion:   tls.VersionTLS13,
	}, nil
}

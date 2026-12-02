package certs

import _ "embed"

// RDSCABundle contains the Amazon RDS CA certificate bundle
// used to verify PostgreSQL TLS connections.
//
//go:embed rds-ca-bundle.pem
var RDSCABundle []byte

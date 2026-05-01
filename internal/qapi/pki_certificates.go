// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

package qapi

import (
	"context"
	"fmt"
	"net/http"
)

// PKICertificate is the API view of an issued certificate. It blends the
// IssuedCertificateResponse (returned at issuance — includes PrivateKeyPem)
// and CertificateDetailResponse (subsequent reads, no private key) DTOs in
// src/backend/platform/src/Mislata.Api/Endpoints/CertificateEndpoints.cs.
type PKICertificate struct {
	ID               string   `json:"id"`
	CAID             string   `json:"caId"`
	SubjectDN        string   `json:"subjectDn"`
	CommonName       *string  `json:"commonName,omitempty"`
	SerialNumber     string   `json:"serialNumber"`
	CertificatePEM   string   `json:"certificatePem"`
	PrivateKeyPEM    string   `json:"privateKeyPem,omitempty"` // returned only on issuance
	DNSNames         []string `json:"dnsNames,omitempty"`
	IPAddresses      []string `json:"ipAddresses,omitempty"`
	NotBefore        string   `json:"notBefore"`
	NotAfter         string   `json:"notAfter"`
	Status           string   `json:"status"`
	RevokedAt        *string  `json:"revokedAt,omitempty"`
	RevocationReason *string  `json:"revocationReason,omitempty"`
	CreatedAt        string   `json:"createdAt"`
	CreatedBy        *string  `json:"createdBy,omitempty"`
}

// IssueCertificateInput is the payload accepted by POST /api/v1/pki/certificates.
type IssueCertificateInput struct {
	CAID         string   `json:"caId"`
	CommonName   string   `json:"commonName"`
	SubjectDN    *string  `json:"subjectDn,omitempty"`
	DNSNames     []string `json:"dnsNames,omitempty"`
	IPAddresses  []string `json:"ipAddresses,omitempty"`
	KeySize      *int     `json:"keySize,omitempty"`
	ValidityDays *int     `json:"validityDays,omitempty"`
}

// RevokeCertificateInput is the payload accepted by
// POST /api/v1/pki/certificates/{id}/revoke.
type RevokeCertificateInput struct {
	Reason string `json:"reason,omitempty"`
}

// IssueCertificate issues a new leaf certificate from a CA. The response
// contains the PEM-encoded private key — it is only returned at issuance time.
func (c *Client) IssueCertificate(ctx context.Context, in IssueCertificateInput) (*PKICertificate, error) {
	var out PKICertificate
	if err := c.Do(ctx, http.MethodPost, "/api/v1/pki/certificates", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetCertificate fetches a certificate's metadata and PEM.
func (c *Client) GetCertificate(ctx context.Context, id string) (*PKICertificate, error) {
	var out PKICertificate
	if err := c.Do(ctx, http.MethodGet, fmt.Sprintf("/api/v1/pki/certificates/%s", id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RevokeCertificate revokes an issued certificate. The backend regenerates the
// CRL automatically after revocation.
func (c *Client) RevokeCertificate(ctx context.Context, id, reason string) error {
	var body any
	if reason != "" {
		body = RevokeCertificateInput{Reason: reason}
	}
	return c.Do(ctx, http.MethodPost, fmt.Sprintf("/api/v1/pki/certificates/%s/revoke", id), body, nil)
}

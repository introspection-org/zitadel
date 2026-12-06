//go:build go1.27

package oidc

import "github.com/go-jose/go-jose/v4"

// mldsaWebKeyAlgs are the ML-DSA (FIPS 204, RFC 9964) algorithms of web keys.
// They need crypto/mldsa, which Go provides from 1.27.
var mldsaWebKeyAlgs = []string{
	string(jose.MLDSA44),
	string(jose.MLDSA65),
	string(jose.MLDSA87),
}

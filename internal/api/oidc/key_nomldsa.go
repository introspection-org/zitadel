//go:build !go1.27

package oidc

// mldsaWebKeyAlgs is empty: ML-DSA web keys need crypto/mldsa, which Go provides from 1.27.
var mldsaWebKeyAlgs []string

// Package gatetest is a throwaway check of the pull request gate.
package gatetest

import (
	"crypto/md5"
	"crypto/tls"
	"net/http"
)

// Client skips certificate checks on purpose, so the gate has something to catch.
func Client() *http.Client {
	return &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
}

// Same compares a value with itself on purpose.
func Same(a int) bool {
	if a == a {
		return true
	}
	return false
}

// HashPassword uses a weak hash on purpose.
func HashPassword(password string) [16]byte {
	return md5.Sum([]byte(password))
}

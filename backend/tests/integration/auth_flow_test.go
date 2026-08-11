//go:build integration

package integration

import (
	"testing"
)

// Integration tests require a running PostgreSQL instance.
// Run with: go test -tags=integration ./tests/integration/
//
// TODO: Add testcontainers-go for automated DB lifecycle.

func TestFullLoginFlow(t *testing.T) {
	t.Skip("TODO: implement with testcontainers")
}

func TestRefreshFlow_AfterAccessExpires(t *testing.T) {
	t.Skip("TODO: implement with testcontainers")
}

func TestSessionRevocation_InvalidatesRefresh(t *testing.T) {
	t.Skip("TODO: implement with testcontainers")
}

func TestConcurrentRefresh_OnlyOneWins(t *testing.T) {
	t.Skip("TODO: implement with testcontainers")
}

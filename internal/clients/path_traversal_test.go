package clients

import (
	"context"
	"strings"
	"testing"
)

func TestGetKVSecretRejectsPathTraversal(t *testing.T) {
	c, err := NewVaultClientFromConfig("https://vault.example.com", "tok", true, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewVaultClientFromConfig: %v", err)
	}
	_, err = c.GetKVSecret(context.Background(), "../sys/raw", "secret", nil)
	if err == nil {
		t.Fatal("expected path traversal to be rejected")
	}
	if !strings.Contains(err.Error(), "path traversal") {
		t.Fatalf("error = %v, want path traversal", err)
	}
}

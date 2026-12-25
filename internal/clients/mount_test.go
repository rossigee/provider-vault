package clients

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetMountMissingMountIsNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"errors":["No secret engine mount at pki-missing/"]}`))
	}))
	defer srv.Close()

	c, err := NewVaultClientFromConfig(srv.URL, "token", false, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewVaultClientFromConfig: %v", err)
	}

	_, err = c.GetMount(context.Background(), "pki-missing/")
	if err == nil {
		t.Fatal("GetMount: expected an error for a missing mount")
	}
	if !IsNotFound(err) {
		t.Fatalf("GetMount: expected not-found for a missing mount, got %v", err)
	}
}

func TestGetMountTuneMissingMountInvalidRequestIsNotFound(t *testing.T) {
	// Vault's tune endpoint returns a generic 400 body for a missing mount
	// (see https://github.com/rossigee/provider-vault/issues/32).
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/sys/mounts/pki-missing/tune" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"errors":["invalid request"]}`))
	}))
	defer srv.Close()

	c, err := NewVaultClientFromConfig(srv.URL, "token", false, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewVaultClientFromConfig: %v", err)
	}

	_, err = c.GetMountTune(context.Background(), "pki-missing")
	if err == nil {
		t.Fatal("GetMountTune: expected an error for a missing mount")
	}
	if !IsNotFound(err) {
		t.Fatalf("GetMountTune: expected not-found for a missing mount, got %v", err)
	}
}

func TestGetMountTuneMissingMountExplicitMessageIsNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"errors":["No secret engine mount at pki-missing/"]}`))
	}))
	defer srv.Close()

	c, err := NewVaultClientFromConfig(srv.URL, "token", false, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewVaultClientFromConfig: %v", err)
	}

	_, err = c.GetMountTune(context.Background(), "pki-missing")
	if err == nil {
		t.Fatal("GetMountTune: expected an error for a missing mount")
	}
	if !IsNotFound(err) {
		t.Fatalf("GetMountTune: expected not-found for a missing mount, got %v", err)
	}
}

func TestGetMountOtherErrorIsNotNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"errors":["permission denied"]}`))
	}))
	defer srv.Close()

	c, err := NewVaultClientFromConfig(srv.URL, "token", false, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewVaultClientFromConfig: %v", err)
	}

	_, err = c.GetMount(context.Background(), "pki-x/")
	if err == nil {
		t.Fatal("GetMount: expected an error for a 403")
	}
	if IsNotFound(err) {
		t.Fatalf("GetMount: a 403 must not be reported as not-found: %v", err)
	}
}

func TestGetMountTuneOtherErrorIsNotNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"errors":["permission denied"]}`))
	}))
	defer srv.Close()

	c, err := NewVaultClientFromConfig(srv.URL, "token", false, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewVaultClientFromConfig: %v", err)
	}

	_, err = c.GetMountTune(context.Background(), "pki-x")
	if err == nil {
		t.Fatal("GetMountTune: expected an error for a 403")
	}
	if IsNotFound(err) {
		t.Fatalf("GetMountTune: a 403 must not be reported as not-found: %v", err)
	}
}

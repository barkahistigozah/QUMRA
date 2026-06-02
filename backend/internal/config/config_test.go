package config

import "testing"

func TestValidateRejectsUnauthenticatedAdminInProduction(t *testing.T) {
	cfg := Config{
		AppEnv:            "production",
		APIPort:           "8080",
		DatabaseURL:       "postgres://example",
		FrontendOrigin:    "https://example.com",
		AuthTokenSecret:   "production-secret",
		EnableUnauthAdmin: true,
	}

	if err := cfg.Validate(); err == nil {
		t.Fatalf("expected production unauthenticated admin to be rejected")
	}
}

func TestValidateRejectsWeakAuthSecretInProduction(t *testing.T) {
	cfg := Config{
		AppEnv:          "production",
		APIPort:         "8080",
		DatabaseURL:     "postgres://example",
		FrontendOrigin:  "https://qumra.example",
		AuthTokenSecret: "short-secret",
	}

	if err := cfg.Validate(); err == nil {
		t.Fatalf("expected production weak auth secret to be rejected")
	}
}

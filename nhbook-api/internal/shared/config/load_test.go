package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NewHorizonIT/nhbook-api/internal/shared/config"
)

const examplePath = "../../../configs/config.example.yaml"

func TestLoadExampleConfig(t *testing.T) {
	cnf, err := config.Load(examplePath)
	if err != nil {
		t.Fatal(err)
	}
	if cnf.App.Port != 5555 || !cnf.App.DevelopmentMode {
		t.Errorf("unexpected app config: %+v", cnf.App)
	}
}

func TestEnvOverridesFile(t *testing.T) {
	t.Setenv("APP_PORT", "6000")
	t.Setenv("DB_HOST", "db.internal")

	cnf, err := config.Load(examplePath)
	if err != nil {
		t.Fatal(err)
	}
	if cnf.App.Port != 6000 || cnf.Db.Host != "db.internal" {
		t.Errorf("port=%d db host=%s, want 6000 and db.internal", cnf.App.Port, cnf.Db.Host)
	}
}

func TestDevelopmentModeCanBeDisabled(t *testing.T) {
	t.Setenv("APP_DEVELOPMENT_MODE", "false")
	t.Setenv("JWT_SECRET", "a-real-secret")

	cnf, err := config.Load(examplePath)
	if err != nil {
		t.Fatal(err)
	}
	if cnf.App.DevelopmentMode {
		t.Error("development mode is still on")
	}
}

func TestExampleSecretRejectedOutsideDevelopment(t *testing.T) {
	t.Setenv("APP_DEVELOPMENT_MODE", "false")

	if _, err := config.Load(examplePath); err == nil || !strings.Contains(err.Error(), "jwt.secret") {
		t.Errorf("err = %v, want a jwt.secret error", err)
	}
}

func TestPath(t *testing.T) {
	t.Setenv("APP_CONFIG", "")
	if got := config.Path(); got != "configs/config.yaml" {
		t.Errorf("default path = %q", got)
	}

	// An explicit path is used as is, wherever the file lives.
	content, err := os.ReadFile(examplePath)
	if err != nil {
		t.Fatal(err)
	}
	custom := filepath.Join(t.TempDir(), "custom.yaml")
	if err := os.WriteFile(custom, content, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APP_CONFIG", custom)
	if _, err := config.Load(config.Path()); err != nil {
		t.Error(err)
	}
}

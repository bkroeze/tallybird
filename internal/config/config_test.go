package config_test

import (
	"os"
	"testing"

	"tallybird/internal/config"
)

func TestLoad(t *testing.T) {
	os.Unsetenv("TALLYBIRD_DB")
	os.Unsetenv("TALLYBIRD_NATS_SERVER")

	tests := []struct {
		name     string
		dbFlag   string
		natsFlag string
		wantErr  bool
		errMsg   string
	}{
		{
			name:    "no config",
			wantErr: true,
			errMsg:  "no database or NATS server configured",
		},
		{
			name:    "db flag only",
			dbFlag:  "localhost:test.fdb",
			wantErr: false,
		},
		{
			name:     "nats flag only",
			natsFlag: "nats://localhost:4222",
			wantErr:  false,
		},
		{
			name:     "both flags",
			dbFlag:   "localhost:test.fdb",
			natsFlag: "nats://localhost:4222",
			wantErr:  true,
			errMsg:   "cannot specify both --db and --nats flags",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := config.Load(tt.dbFlag, tt.natsFlag, "false", "")
			if (err != nil) != tt.wantErr {
				t.Errorf("Load() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err != nil {
				if tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("Expected error containing %q, got %q", tt.errMsg, err.Error())
				}
				return
			}
			if cfg == nil {
				t.Error("Expected config, got nil")
			}
		})
	}
}

func TestLoadWithEnv(t *testing.T) {
	os.Unsetenv("TALLYBIRD_DB")
	os.Unsetenv("TALLYBIRD_NATS_SERVER")

	t.Run("db env takes priority", func(t *testing.T) {
		os.Setenv("TALLYBIRD_DB", "localhost:test.fdb")
		os.Setenv("TALLYBIRD_NATS_SERVER", "nats://localhost:4222")
		defer func() {
			os.Unsetenv("TALLYBIRD_DB")
			os.Unsetenv("TALLYBIRD_NATS_SERVER")
		}()

		cfg, err := config.Load("", "", "false", "")
		if err != nil {
			t.Errorf("Load() error = %v", err)
			return
		}
		if !cfg.UseDB {
			t.Error("Expected UseDB to be true")
		}
		if cfg.UseNATS {
			t.Error("Expected UseNATS to be false when DB env is set")
		}
	})

	t.Run("nats env used when no db env", func(t *testing.T) {
		os.Setenv("TALLYBIRD_NATS_SERVER", "nats://localhost:4222")
		defer os.Unsetenv("TALLYBIRD_NATS_SERVER")

		cfg, err := config.Load("", "", "false", "")
		if err != nil {
			t.Errorf("Load() error = %v", err)
			return
		}
		if !cfg.UseNATS {
			t.Error("Expected UseNATS to be true")
		}
		if cfg.UseDB {
			t.Error("Expected UseDB to be false")
		}
	})
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

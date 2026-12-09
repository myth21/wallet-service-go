package config

import (
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Setenv("APP_HOST_PORT", "8080")
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_NAME", "wallet")
	t.Setenv("DB_USER", "wallet")
	t.Setenv("DB_PASSWORD", "secret")

	t.Setenv("DB_MAX_OPEN_CONNS", "20")
	t.Setenv("DB_MAX_IDLE_CONNS", "10")
	t.Setenv("DB_CONN_MAX_LIFETIME", "30m")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned unexpected error: %v", err)
	}

	if cfg.AppPort != "8080" {
		t.Errorf("AppPort = %s, want 8080", cfg.AppPort)
	}

	if cfg.DBHost != "localhost" {
		t.Errorf("DBHost = %s, want localhost", cfg.DBHost)
	}

	if cfg.DBMaxOpenConns != 20 {
		t.Errorf("DBMaxOpenConns = %d, want 20", cfg.DBMaxOpenConns)
	}

	if cfg.DBMaxIdleConns != 10 {
		t.Errorf("DBMaxIdleConns = %d, want 10", cfg.DBMaxIdleConns)
	}

	if cfg.DBConnMaxLifetime != 30*time.Minute {
		t.Errorf("DBConnMaxLifetime = %s, want 30m", cfg.DBConnMaxLifetime)
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{
			name: "valid config",
			cfg: Config{
				AppPort:           "8080",
				DBHost:            "localhost",
				DBPort:            "5432",
				DBName:            "wallet",
				DBUser:            "wallet",
				DBPassword:        "secret",
				DBMaxOpenConns:    20,
				DBMaxIdleConns:    10,
				DBConnMaxLifetime: 30 * time.Minute,
			},
			wantErr: false,
		},
		{
			name: "missing app port",
			cfg: Config{
				DBHost:            "localhost",
				DBPort:            "5432",
				DBName:            "wallet",
				DBUser:            "wallet",
				DBPassword:        "secret",
				DBMaxOpenConns:    20,
				DBMaxIdleConns:    10,
				DBConnMaxLifetime: 30 * time.Minute,
			},
			wantErr: true,
		},
		{
			name: "idle connections exceed max open connections",
			cfg: Config{
				AppPort:           "8080",
				DBHost:            "localhost",
				DBPort:            "5432",
				DBName:            "wallet",
				DBUser:            "wallet",
				DBPassword:        "secret",
				DBMaxOpenConns:    10,
				DBMaxIdleConns:    20,
				DBConnMaxLifetime: 30 * time.Minute,
			},
			wantErr: true,
		},
		{
			name: "negative max open connections",
			cfg: Config{
				AppPort:           "8080",
				DBHost:            "localhost",
				DBPort:            "5432",
				DBName:            "wallet",
				DBUser:            "wallet",
				DBPassword:        "secret",
				DBMaxOpenConns:    -1,
				DBMaxIdleConns:    0,
				DBConnMaxLifetime: 30 * time.Minute,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

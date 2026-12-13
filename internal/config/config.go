package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config, uygulamanın çalışma zamanı ayarlarını taşır. Gizli değerler yalnızca
// ortamdan okunur; varsayılanlar geliştirme içindir.
type Config struct {
	Env           string
	DatabaseURL   string
	StaticDir     string
	RunMigrations bool
	AdminEmail    string
	AdminPassword string
	CookieSecure  bool
	SiteURL       string
	UploadDir     string
}

func (c Config) IsProduction() bool {
	return c.Env == "production"
}

// Load, ortam değişkenlerini doğrular. Üretimde DATABASE_URL zorunludur;
// geliştirmede boş bırakılırsa örnek içerikle çalışılabilir.
func Load() (Config, error) {
	cfg := Config{
		Env:           getenv("APP_ENV", "development"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		StaticDir:     getenv("STATIC_DIR", "./static"),
		RunMigrations: true,
		AdminEmail:    os.Getenv("ADMIN_EMAIL"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
		CookieSecure:  getenv("APP_ENV", "development") == "production",
		SiteURL:       getenv("SITE_URL", "http://localhost:8080"),
		UploadDir:     getenv("UPLOAD_DIR", "./uploads"),
	}

	if raw := os.Getenv("RUN_MIGRATIONS"); raw != "" {
		value, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("RUN_MIGRATIONS: %w", err)
		}
		cfg.RunMigrations = value
	}

	if raw := os.Getenv("COOKIE_SECURE"); raw != "" {
		value, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("COOKIE_SECURE: %w", err)
		}
		cfg.CookieSecure = value
	}

	if cfg.IsProduction() && cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL üretimde zorunludur")
	}

	return cfg, nil
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

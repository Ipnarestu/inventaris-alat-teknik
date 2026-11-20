package config

import (
	"os"
	"path/filepath"
	"strings"
)

// Config menyimpan konfigurasi aplikasi.
type Config struct {
	AppHost        string
	AppPort        string
	DBPath         string
	AppEnv         string
	AllowedOrigins []string
}

// Load membaca konfigurasi dari environment variable dengan nilai default yang aman
// dan konsisten meskipun executable dijalankan dari working directory yang berbeda.
func Load() *Config {
	host := strings.TrimSpace(os.Getenv("APP_HOST"))
	if host == "" {
		host = "0.0.0.0"
	}

	port := strings.TrimSpace(os.Getenv("APP_PORT"))
	if port == "" {
		port = "8080"
	}

	env := strings.TrimSpace(os.Getenv("APP_ENV"))
	if env == "" {
		env = "production"
	}

	dbPath := resolveDBPath(strings.TrimSpace(os.Getenv("DB_PATH")))

	var allowedOrigins []string
	if rawOrigins := strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS")); rawOrigins != "" {
		for _, o := range strings.Split(rawOrigins, ",") {
			if trimmed := strings.TrimSpace(o); trimmed != "" {
				allowedOrigins = append(allowedOrigins, trimmed)
			}
		}
	} else if env != "production" {
		allowedOrigins = []string{
			"http://localhost:5173",
			"http://127.0.0.1:5173",
		}
	}

	return &Config{
		AppHost:        host,
		AppPort:        port,
		DBPath:         dbPath,
		AppEnv:         env,
		AllowedOrigins: allowedOrigins,
	}
}

// resolveDBPath memastikan lokasi database konsisten baik dijalankan dari CMD,
// PowerShell, shortcut Windows, maupun direktori kerja yang berbeda.
func resolveDBPath(customPath string) string {
	if customPath != "" {
		if abs, err := filepath.Abs(customPath); err == nil {
			return abs
		}
		return customPath
	}

	baseDir := resolveBaseDir()
	defaultPath := filepath.Join(baseDir, "data", "inventory.db")
	if abs, err := filepath.Abs(defaultPath); err == nil {
		return abs
	}
	return defaultPath
}

func resolveBaseDir() string {
	exePath, err := os.Executable()
	if err == nil {
		exeDir := filepath.Dir(exePath)
		lowerDir := strings.ToLower(exeDir)
		// Jika tidak sedang dijalankan melalui temporary directory `go run`
		if !strings.Contains(lowerDir, "go-build") && !strings.Contains(lowerDir, "\\temp\\") {
			return exeDir
		}
	}

	if wd, err := os.Getwd(); err == nil {
		return wd
	}
	return "."
}

package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type CookieSecureMode string

const (
	CookieSecureAuto  CookieSecureMode = "auto"
	CookieSecureTrue  CookieSecureMode = "true"
	CookieSecureFalse CookieSecureMode = "false"
)

type AppConfig struct {
	Port              int
	DataDir           string
	TrustProxy        bool
	CookieSecure      CookieSecureMode
	SessionTTLDays    int
	AllowRegistration bool
	StaticDir         string
}

func loadEnvFileIfExists(filePath string) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return
	}
	for _, rawLine := range strings.Split(string(raw), "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(rawLine, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		eqIndex := strings.IndexByte(line, '=')
		if eqIndex <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eqIndex])
		value := strings.TrimSpace(line[eqIndex+1:])
		if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
			value = value[1 : len(value)-1]
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}
}

func parseBool(value string, hasValue bool, fallback bool) bool {
	if !hasValue {
		return fallback
	}
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "true", "1", "yes":
		return true
	case "false", "0", "no":
		return false
	default:
		return fallback
	}
}

func parseCookieSecure(value string, hasValue bool) CookieSecureMode {
	if !hasValue {
		return CookieSecureAuto
	}
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "true":
		return CookieSecureTrue
	case "false":
		return CookieSecureFalse
	default:
		return CookieSecureAuto
	}
}

func parsePositiveInt(value string, hasValue bool, fallback int) int {
	if !hasValue {
		return fallback
	}
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func detectRepoRoot() string {
	cwd, err := os.Getwd()
	if err != nil {
		return "."
	}
	// When running from repo/server, parent directory is repo root.
	if filepath.Base(cwd) == "server" {
		parent := filepath.Dir(cwd)
		if _, statErr := os.Stat(filepath.Join(parent, "package.json")); statErr == nil {
			return parent
		}
	}
	return cwd
}

func resolvePath(baseDir, p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	return filepath.Clean(filepath.Join(baseDir, p))
}

// Load reads optional .env files and environment variables without overriding existing env vars.
func Load() AppConfig {
	repoRoot := detectRepoRoot()
	loadEnvFileIfExists(filepath.Join(repoRoot, ".env"))
	if cwd, err := os.Getwd(); err == nil && cwd != repoRoot {
		loadEnvFileIfExists(filepath.Join(cwd, ".env"))
	}

	rawDataDir := os.Getenv("DATA_DIR")
	if strings.TrimSpace(rawDataDir) == "" {
		rawDataDir = "./data"
	}
	dataDir := resolvePath(repoRoot, rawDataDir)

	rawStaticDir := strings.TrimSpace(os.Getenv("STATIC_DIR"))
	var staticDir string
	if rawStaticDir != "" {
		staticDir = resolvePath(repoRoot, rawStaticDir)
	} else {
		staticDir = filepath.Join(repoRoot, "client", "dist")
	}

	portVal, hasPort := os.LookupEnv("PORT")
	trustVal, hasTrust := os.LookupEnv("TRUST_PROXY")
	cookieVal, hasCookie := os.LookupEnv("COOKIE_SECURE")
	ttlVal, hasTTL := os.LookupEnv("SESSION_TTL_DAYS")
	regVal, hasReg := os.LookupEnv("ALLOW_REGISTRATION")

	return AppConfig{
		Port:              parsePositiveInt(portVal, hasPort, 3000),
		DataDir:           dataDir,
		TrustProxy:        parseBool(trustVal, hasTrust, true),
		CookieSecure:      parseCookieSecure(cookieVal, hasCookie),
		SessionTTLDays:    parsePositiveInt(ttlVal, hasTTL, 30),
		AllowRegistration: parseBool(regVal, hasReg, true),
		StaticDir:         staticDir,
	}
}

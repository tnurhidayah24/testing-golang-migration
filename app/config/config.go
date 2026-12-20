package config

import (
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Database struct{ Host, Port, User, Password, Name, SSLMode string }

func (d Database) DSN() string {
	u := url.URL{Scheme: "postgres", Host: net.JoinHostPort(d.Host, d.Port), User: url.UserPassword(d.User, d.Password), Path: "/" + d.Name}
	u.RawQuery = url.Values{"sslmode": {d.SSLMode}}.Encode()
	return u.String()
}

type Auth struct {
	Key                   []byte
	AccessTTL, SessionTTL time.Duration
}
type SessionCleanup struct {
	Enabled             bool
	Interval, Retention time.Duration
	BatchSize           int
}
type API struct {
	Development              bool
	Address                  string
	RequestLimit, LoginLimit int
	QueryTimeout             time.Duration
}
type Config struct {
	Database Database
	API      API
	Auth     Auth
	Cleanup  SessionCleanup
}

func value(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func integer(key string, fallback, max int) (int, error) {
	n, err := strconv.Atoi(value(key, strconv.Itoa(fallback)))
	if err != nil || n < 1 || n > max {
		return 0, fmt.Errorf("%s must be between 1 and %d", key, max)
	}
	return n, nil
}

// CLI commands need database settings but no HTTP listener or JWT key.
func LoadDatabase() (Database, error) {
	if err := godotenv.Load(".env"); err != nil && !os.IsNotExist(err) {
		return Database{}, errors.New("cannot load .env")
	}
	port, err := integer("DB_PORT", 5432, 65535)
	if err != nil {
		return Database{}, err
	}
	d := Database{Host: value("DB_HOST", "localhost"), Port: strconv.Itoa(port), User: os.Getenv("DB_USER"), Password: os.Getenv("DB_PASSWORD"), Name: os.Getenv("DB_NAME"), SSLMode: value("DB_SSLMODE", "disable")}
	if d.User == "" || d.Password == "" || d.Name == "" {
		return Database{}, errors.New("DB_USER, DB_PASSWORD and DB_NAME are required")
	}
	switch d.SSLMode {
	case "disable", "require", "verify-ca", "verify-full":
	default:
		return Database{}, errors.New("invalid DB_SSLMODE")
	}
	return d, nil
}

func Load() (Config, error) {
	var c Config
	db, err := LoadDatabase()
	if err != nil {
		return c, err
	}
	c.Database = db
	switch value("APP_ENV", "production") {
	case "development":
		c.API.Development = true
	case "production":
	default:
		return c, errors.New("APP_ENV must be development or production")
	}
	port, err := integer("ACTIVE_PORT", 8000, 65535)
	if err != nil {
		return c, err
	}
	c.API.Address = net.JoinHostPort(value("BIND_HOST", "127.0.0.1"), strconv.Itoa(port))
	secret := os.Getenv("JWT_SECRET")
	key, err := hex.DecodeString(secret)
	if err != nil || len(key) != 32 || strings.Trim(secret, secret[:1]) == "" {
		return c, errors.New("JWT_SECRET must be 32 random bytes encoded as 64 hex characters")
	}
	c.Auth.Key = key
	if c.API.RequestLimit, err = integer("API_RATE_LIMIT", 120, 1000000); err != nil {
		return c, err
	}
	if c.API.LoginLimit, err = integer("LOGIN_RATE_LIMIT", 5, 1000000); err != nil {
		return c, err
	}
	switch value("SESSION_CLEANUP_ENABLED", "true") {
	case "true":
		c.Cleanup.Enabled = true
	case "false":
	default:
		return c, errors.New("SESSION_CLEANUP_ENABLED must be true or false")
	}
	if c.Cleanup.BatchSize, err = integer("SESSION_CLEANUP_BATCH_SIZE", 1000, 10000); err != nil {
		return c, err
	}
	for _, item := range []struct {
		key, defaultValue string
		dest              *time.Duration
	}{
		{"ACCESS_TOKEN_TTL", "15m", &c.Auth.AccessTTL},
		{"SESSION_TTL", "168h", &c.Auth.SessionTTL},
		{"SESSION_CLEANUP_INTERVAL", "24h", &c.Cleanup.Interval},
		{"SESSION_RETENTION", "168h", &c.Cleanup.Retention},
		{"QUERY_TIMEOUT", "5s", &c.API.QueryTimeout},
	} {
		d, err := time.ParseDuration(value(item.key, item.defaultValue))
		if err != nil || d < time.Second || d%time.Second != 0 {
			return c, fmt.Errorf("%s must be a positive duration in whole seconds, e.g. 15m", item.key)
		}
		*item.dest = d
	}
	if c.Auth.AccessTTL > c.Auth.SessionTTL || c.Auth.AccessTTL/time.Second > 2147483647 {
		return c, errors.New("ACCESS_TOKEN_TTL exceeds session or GraphQL Int limit")
	}
	return c, nil
}

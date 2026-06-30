package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// --- Store tests ---

func TestNewStore(t *testing.T) {
	s := New()
	if s == nil {
		t.Fatal("New() returned nil")
	}
}

func TestSetAndGet(t *testing.T) {
	s := New()
	s.Set("server.port", 8080)
	v, err := s.Get("server.port")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if v.(int) != 8080 {
		t.Fatalf("got %v, want 8080", v)
	}
}

func TestGetMissingKey(t *testing.T) {
	s := New()
	_, err := s.Get("nonexistent")
	if err == nil {
		t.Fatal("expected error for missing key")
	}
}

func TestGetString(t *testing.T) {
	s := New()
	s.Set("server.host", "localhost")
	v, err := s.GetString("server.host")
	if err != nil {
		t.Fatalf("GetString: %v", err)
	}
	if v != "localhost" {
		t.Fatalf("got %q, want %q", v, "localhost")
	}
}

func TestGetStringFromInt(t *testing.T) {
	s := New()
	s.Set("key", 42)
	v, err := s.GetString("key")
	if err != nil {
		t.Fatalf("GetString: %v", err)
	}
	if v != "42" {
		t.Fatalf("got %q, want %q", v, "42")
	}
}

func TestGetInt(t *testing.T) {
	s := New()
	s.Set("port", 8080)
	v, err := s.GetInt("port")
	if err != nil {
		t.Fatalf("GetInt: %v", err)
	}
	if v != 8080 {
		t.Fatalf("got %d, want 8080", v)
	}
}

func TestGetIntFromFloat(t *testing.T) {
	s := New()
	s.Set("port", float64(8080))
	v, err := s.GetInt("port")
	if err != nil {
		t.Fatalf("GetInt from float64: %v", err)
	}
	if v != 8080 {
		t.Fatalf("got %d, want 8080", v)
	}
}

func TestGetBool(t *testing.T) {
	s := New()
	s.Set("enabled", true)
	v, err := s.GetBool("enabled")
	if err != nil {
		t.Fatalf("GetBool: %v", err)
	}
	if v != true {
		t.Fatal("got false, want true")
	}
}

func TestGetFloat64(t *testing.T) {
	s := New()
	s.Set("ratio", 0.75)
	v, err := s.GetFloat64("ratio")
	if err != nil {
		t.Fatalf("GetFloat64: %v", err)
	}
	if v != 0.75 {
		t.Fatalf("got %f, want 0.75", v)
	}
}

func TestSetOverwrites(t *testing.T) {
	s := New()
	s.Set("key", "first")
	s.Set("key", "second")
	v, _ := s.GetString("key")
	if v != "second" {
		t.Fatalf("got %q, want %q", v, "second")
	}
}

func TestNestedMapCreation(t *testing.T) {
	s := New()
	s.Set("a.b.c", "deep")
	v, _ := s.GetString("a.b.c")
	if v != "deep" {
		t.Fatalf("got %q, want %q", v, "deep")
	}
}

func TestLoadFromMapProvider(t *testing.T) {
	s := New()
	err := s.LoadFrom(NewMapProvider(map[string]interface{}{
		"server": map[string]interface{}{
			"port": 9090,
		},
	}))
	if err != nil {
		t.Fatalf("LoadFrom: %v", err)
	}
	v, _ := s.GetInt("server.port")
	if v != 9090 {
		t.Fatalf("got %d, want 9090", v)
	}
}

func TestLoadFromMultipleProviders(t *testing.T) {
	s := New()
	_ = s.LoadFrom(NewMapProvider(map[string]interface{}{
		"server": map[string]interface{}{
			"port": 8080,
			"host": "localhost",
		},
	}))
	_ = s.LoadFrom(NewMapProvider(map[string]interface{}{
		"server": map[string]interface{}{
			"port": 9090,
		},
	}))
	host, _ := s.GetString("server.host")
	if host != "localhost" {
		t.Fatalf("host: got %q, want %q", host, "localhost")
	}
	port, _ := s.GetInt("server.port")
	if port != 9090 {
		t.Fatalf("port: got %d, want 9090", port)
	}
}

func TestDataReturnsCopy(t *testing.T) {
	s := New()
	s.Set("key", "original")
	d := s.Data()
	d["key"] = "modified"
	v, _ := s.GetString("key")
	if v != "original" {
		t.Fatalf("data was mutable: got %q, want %q", v, "original")
	}
}

// --- Unmarshal tests ---

type ServerConfig struct {
	Port    int    `yaml:"port"`
	Host    string `yaml:"host"`
	Enabled bool   `yaml:"enabled"`
}

type DatabaseConfig struct {
	DSN  string `yaml:"dsn"`
	Pool int    `yaml:"pool"`
}

type AppConfig struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Timeout  time.Duration  `yaml:"timeout"`
}

func TestUnmarshalSimple(t *testing.T) {
	s := New()
	s.Set("port", 8080)
	s.Set("host", "localhost")
	s.Set("enabled", true)

	var cfg ServerConfig
	if err := s.Unmarshal("", &cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if cfg.Port != 8080 {
		t.Fatalf("Port: got %d, want 8080", cfg.Port)
	}
	if cfg.Host != "localhost" {
		t.Fatalf("Host: got %q, want %q", cfg.Host, "localhost")
	}
	if !cfg.Enabled {
		t.Fatal("Enabled: got false, want true")
	}
}

func TestUnmarshalNested(t *testing.T) {
	s := New()
	s.Set("server.port", 8080)
	s.Set("server.host", "localhost")
	s.Set("server.enabled", true)
	s.Set("database.dsn", "postgres://localhost/mydb")
	s.Set("database.pool", 10)
	s.Set("timeout", "30s")

	var cfg AppConfig
	if err := s.Unmarshal("", &cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if cfg.Server.Port != 8080 {
		t.Fatalf("Server.Port: got %d, want 8080", cfg.Server.Port)
	}
	if cfg.Server.Host != "localhost" {
		t.Fatalf("Server.Host: got %q, want %q", cfg.Server.Host, "localhost")
	}
	if cfg.Database.DSN != "postgres://localhost/mydb" {
		t.Fatalf("Database.DSN: got %q, want %q", cfg.Database.DSN, "postgres://localhost/mydb")
	}
	if cfg.Database.Pool != 10 {
		t.Fatalf("Database.Pool: got %d, want 10", cfg.Database.Pool)
	}
	if cfg.Timeout != 30*time.Second {
		t.Fatalf("Timeout: got %v, want 30s", cfg.Timeout)
	}
}

func TestUnmarshalSubtree(t *testing.T) {
	s := New()
	s.Set("app.server.port", 8080)
	s.Set("app.server.host", "localhost")

	var srv ServerConfig
	if err := s.Unmarshal("app.server", &srv); err != nil {
		t.Fatalf("Unmarshal subtree: %v", err)
	}
	if srv.Port != 8080 {
		t.Fatalf("Port: got %d, want 8080", srv.Port)
	}
	if srv.Host != "localhost" {
		t.Fatalf("Host: got %q, want %q", srv.Host, "localhost")
	}
}

func TestUnmarshalNonPointerError(t *testing.T) {
	s := New()
	var cfg ServerConfig
	err := s.Unmarshal("", cfg)
	if err == nil {
		t.Fatal("expected error for non-pointer")
	}
}

// --- FileProvider tests ---

func writeTempFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	return path
}

func TestFileProviderYAML(t *testing.T) {
	dir := t.TempDir()
	yamlPath := writeTempFile(t, dir, "config.yaml", `
server:
  port: 8080
  host: localhost
database:
  dsn: postgres://localhost/mydb
`)

	s := New()
	if err := s.LoadFrom(NewFileProvider(yamlPath)); err != nil {
		t.Fatalf("LoadFrom YAML: %v", err)
	}
	port, _ := s.GetInt("server.port")
	if port != 8080 {
		t.Fatalf("port: got %d, want 8080", port)
	}
	host, _ := s.GetString("server.host")
	if host != "localhost" {
		t.Fatalf("host: got %q, want %q", host, "localhost")
	}
	dsn, _ := s.GetString("database.dsn")
	if dsn != "postgres://localhost/mydb" {
		t.Fatalf("dsn: got %q, want %q", dsn, "postgres://localhost/mydb")
	}
}

func TestFileProviderJSON(t *testing.T) {
	dir := t.TempDir()
	jsonPath := writeTempFile(t, dir, "config.json", `{
	"server": {
		"port": 3000,
		"host": "0.0.0.0"
	}
}`)

	s := New()
	if err := s.LoadFrom(NewFileProvider(jsonPath)); err != nil {
		t.Fatalf("LoadFrom JSON: %v", err)
	}
	port, _ := s.GetInt("server.port")
	if port != 3000 {
		t.Fatalf("port: got %d, want 3000", port)
	}
}

func TestFileProviderMerge(t *testing.T) {
	dir := t.TempDir()
	basePath := writeTempFile(t, dir, "base.yaml", `
server:
  port: 8080
  host: localhost
`)
	overridePath := writeTempFile(t, dir, "override.yaml", `
server:
  port: 9090
`)

	s := New()
	if err := s.LoadFrom(NewFileProvider(basePath, overridePath)); err != nil {
		t.Fatalf("LoadFrom merged: %v", err)
	}
	port, _ := s.GetInt("server.port")
	if port != 9090 {
		t.Fatalf("port: got %d, want 9090", port)
	}
	host, _ := s.GetString("server.host")
	if host != "localhost" {
		t.Fatalf("host: got %q, want %q", host, "localhost")
	}
}

func TestFileProviderNotFound(t *testing.T) {
	s := New()
	err := s.LoadFrom(NewFileProvider("/nonexistent/config.yaml"))
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestFileProviderUnsupportedExt(t *testing.T) {
	dir := t.TempDir()
	tomlPath := writeTempFile(t, dir, "config.toml", "[server]\nport=8080")
	s := New()
	err := s.LoadFrom(NewFileProvider(tomlPath))
	if err == nil {
		t.Fatal("expected error for unsupported extension")
	}
}

// --- EnvProvider tests ---

func TestEnvProvider(t *testing.T) {
	os.Setenv("TESTCFG_SERVER_PORT", "8080")
	os.Setenv("TESTCFG_SERVER_HOST", "localhost")
	os.Setenv("TESTCFG_DATABASE_DSN", "postgres://localhost/mydb")
	defer func() {
		os.Unsetenv("TESTCFG_SERVER_PORT")
		os.Unsetenv("TESTCFG_SERVER_HOST")
		os.Unsetenv("TESTCFG_DATABASE_DSN")
	}()

	s := New()
	if err := s.LoadFrom(NewEnvProvider("TESTCFG")); err != nil {
		t.Fatalf("LoadFrom EnvProvider: %v", err)
	}
	port, _ := s.GetInt("server.port")
	if port != 8080 {
		t.Fatalf("port: got %d, want 8080", port)
	}
	host, _ := s.GetString("server.host")
	if host != "localhost" {
		t.Fatalf("host: got %q, want %q", host, "localhost")
	}
	dsn, _ := s.GetString("database.dsn")
	if dsn != "postgres://localhost/mydb" {
		t.Fatalf("dsn: got %q, want %q", dsn, "postgres://localhost/mydb")
	}
}

func TestEnvProviderNoPrefix(t *testing.T) {
	os.Setenv("TEST_NOPREFIX_PORT", "9999")
	defer os.Unsetenv("TEST_NOPREFIX_PORT")

	s := New()
	if err := s.LoadFrom(NewEnvProvider("")); err != nil {
		t.Fatalf("LoadFrom EnvProvider: %v", err)
	}
	v, err := s.GetInt("test.noprefix.port")
	if err != nil {
		t.Fatalf("GetInt: %v", err)
	}
	if v != 9999 {
		t.Fatalf("got %d, want 9999", v)
	}
}

func TestEnvProviderOverridesFile(t *testing.T) {
	dir := t.TempDir()
	cfgPath := writeTempFile(t, dir, "config.yaml", `
server:
  port: 8080
  host: localhost
`)

	os.Setenv("MYAPP_SERVER_PORT", "9090")
	defer os.Unsetenv("MYAPP_SERVER_PORT")

	s := New()
	_ = s.LoadFrom(NewFileProvider(cfgPath))
	_ = s.LoadFrom(NewEnvProvider("MYAPP"))

	port, _ := s.GetInt("server.port")
	if port != 9090 {
		t.Fatalf("port: got %d, want 9090 (env should override file)", port)
	}
	host, _ := s.GetString("server.host")
	if host != "localhost" {
		t.Fatalf("host: got %q, want %q", host, "localhost")
	}
}

// --- Concurrent access tests ---

func TestConcurrentAccess(t *testing.T) {
	s := New()
	done := make(chan bool)
	go func() {
		for i := 0; i < 100; i++ {
			s.Set("key", i)
		}
		done <- true
	}()
	go func() {
		for i := 0; i < 100; i++ {
			_, _ = s.Get("key")
		}
		done <- true
	}()
	go func() {
		for i := 0; i < 100; i++ {
			_ = s.LoadFrom(NewMapProvider(map[string]interface{}{"other": i}))
		}
		done <- true
	}()
	for range 3 {
		<-done
	}
}

// --- Full integration test ---

func TestIntegrationFileWithDefaults(t *testing.T) {
	dir := t.TempDir()
	cfgPath := writeTempFile(t, dir, "config.yaml", `
server:
  port: 8080
logging:
  level: debug
`)

	os.Setenv("MYAPP_SERVER_HOST", "prod.example.com")
	defer os.Unsetenv("MYAPP_SERVER_HOST")

	type LoggingConfig struct {
		Level string `yaml:"level"`
	}
	type FullConfig struct {
		Server  ServerConfig  `yaml:"server"`
		Logging LoggingConfig `yaml:"logging"`
	}

	s := New()
	_ = s.LoadFrom(NewMapProvider(map[string]interface{}{
		"server": map[string]interface{}{
			"host": "localhost",
		},
		"logging": map[string]interface{}{
			"level": "info",
		},
	}))
	_ = s.LoadFrom(NewFileProvider(cfgPath))
	_ = s.LoadFrom(NewEnvProvider("MYAPP"))

	var cfg FullConfig
	if err := s.Unmarshal("", &cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if cfg.Server.Port != 8080 {
		t.Fatalf("Server.Port: got %d, want 8080 (from file)", cfg.Server.Port)
	}
	if cfg.Server.Host != "prod.example.com" {
		t.Fatalf("Server.Host: got %q, want %q (from env)", cfg.Server.Host, "prod.example.com")
	}
	if cfg.Logging.Level != "debug" {
		t.Fatalf("Logging.Level: got %q, want %q (from file)", cfg.Logging.Level, "debug")
	}
}

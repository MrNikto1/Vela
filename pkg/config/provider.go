package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Provider loads configuration data as a nested map.
type Provider interface {
	Load() (map[string]interface{}, error)
}

// MapProvider provides config from a static map (useful for defaults and tests).
type MapProvider struct {
	data map[string]interface{}
}

// NewMapProvider creates a MapProvider with the given data.
func NewMapProvider(data map[string]interface{}) *MapProvider {
	return &MapProvider{data: data}
}

// Load returns the provider's data.
func (p *MapProvider) Load() (map[string]interface{}, error) {
	return copyMap(p.data), nil
}

// FileProvider loads config from YAML and/or JSON files.
// Files are loaded in order; later files override earlier ones.
type FileProvider struct {
	paths []string
}

// NewFileProvider creates a FileProvider that reads the given file paths.
func NewFileProvider(paths ...string) *FileProvider {
	return &FileProvider{paths: paths}
}

// Load reads and merges all configured files.
func (p *FileProvider) Load() (map[string]interface{}, error) {
	result := make(map[string]interface{})
	for _, path := range p.paths {
		data, err := loadFile(path)
		if err != nil {
			return nil, fmt.Errorf("config: failed to load %s: %w", path, err)
		}
		result = deepMerge(result, data)
	}
	return result, nil
}

// EnvProvider reads config from environment variables.
// Keys are derived from env var names by lowercasing and splitting on "_".
// For example, SERVER_PORT becomes "server.port".
type EnvProvider struct {
	prefix string
}

// NewEnvProvider creates an EnvProvider that reads env vars with the given prefix.
func NewEnvProvider(prefix string) *EnvProvider {
	return &EnvProvider{prefix: prefix}
}

// Load reads environment variables matching the prefix and returns them
// as a nested map using dot-separated keys.
func (p *EnvProvider) Load() (map[string]interface{}, error) {
	result := make(map[string]interface{})
	for _, env := range os.Environ() {
		kv := strings.SplitN(env, "=", 2)
		if len(kv) != 2 {
			continue
		}
		k, v := kv[0], kv[1]
		if p.prefix != "" && !strings.HasPrefix(k, p.prefix) {
			continue
		}
		key := strings.ToLower(strings.ReplaceAll(k, "_", "."))
		if p.prefix != "" {
			key = strings.ToLower(strings.ReplaceAll(
				strings.TrimPrefix(k, p.prefix), "_", "."))
		}
		// Strip leading dot if prefix ended with one
		if p.prefix != "" {
			key = strings.TrimPrefix(key, ".")
		}
		setNested(result, strings.Split(key, "."), v)
	}
	return result, nil
}

// setNested sets a value in a nested map given a path of keys.
func setNested(m map[string]interface{}, parts []string, value interface{}) {
	if len(parts) == 0 {
		return
	}
	if len(parts) == 1 {
		m[parts[0]] = value
		return
	}
	sub, ok := m[parts[0]].(map[string]interface{})
	if !ok {
		sub = make(map[string]interface{})
		m[parts[0]] = sub
	}
	setNested(sub, parts[1:], value)
}

// loadFile reads a YAML or JSON file and returns its contents as a map.
func loadFile(path string) (map[string]interface{}, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".yaml", ".yml":
		return parseYAML(data)
	case ".json":
		return parseJSON(data)
	default:
		return nil, fmt.Errorf("unsupported config file extension %q (supported: .yaml, .yml, .json)", ext)
	}
}

func parseYAML(data []byte) (map[string]interface{}, error) {
	var m map[string]interface{}
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return normalize(m), nil
}

func parseJSON(data []byte) (map[string]interface{}, error) {
	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return normalize(m), nil
}

// normalize recursively converts map[interface{}]interface{} (from YAML)
// to map[string]interface{} for consistent handling.
func normalize(m map[string]interface{}) map[string]interface{} {
	for k, v := range m {
		switch t := v.(type) {
		case map[string]interface{}:
			m[k] = normalize(t)
		case map[interface{}]interface{}:
			converted := make(map[string]interface{}, len(t))
			for ik, iv := range t {
				sk, ok := ik.(string)
				if !ok {
					continue
				}
				switch ivt := iv.(type) {
				case map[string]interface{}:
					converted[sk] = normalize(ivt)
				case map[interface{}]interface{}:
					nested := make(map[string]interface{}, len(ivt))
					for nk, nv := range ivt {
						if snk, ok := nk.(string); ok {
							nested[snk] = nv
						}
					}
					converted[sk] = normalize(nested)
				default:
					converted[sk] = iv
				}
			}
			m[k] = converted
		}
	}
	return m
}

package config

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Store is a thread-safe in-memory configuration store.
type Store struct {
	mu   sync.RWMutex
	data map[string]interface{}
}

// New creates an empty Store.
func New() *Store {
	return &Store{
		data: make(map[string]interface{}),
	}
}

// LoadFrom merges configuration from a provider into the store.
// Existing keys are overwritten by the provider's values.
func (s *Store) LoadFrom(p Provider) error {
	provided, err := p.Load()
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = deepMerge(s.data, provided)
	return nil
}

// Get returns the value at the given dot-separated key path.
// An empty key returns the full data map.
func (s *Store) Get(key string) (interface{}, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if key == "" {
		return copyMap(s.data), nil
	}
	return lookup(s.data, strings.Split(key, "."))
}

// Set sets a value at the given dot-separated key path.
// Intermediate maps are created as needed.
func (s *Store) Set(key string, value interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	parts := strings.Split(key, ".")
	current := s.data
	for i, part := range parts {
		if i == len(parts)-1 {
			current[part] = value
			return
		}
		if m, ok := current[part]; ok {
			if mm, ok := m.(map[string]interface{}); ok {
				current = mm
				continue
			}
		}
		nested := make(map[string]interface{})
		current[part] = nested
		current = nested
	}
}

// GetString returns the string value at the given key path.
// Numeric and bool values are converted to their string representation.
func (s *Store) GetString(key string) (string, error) {
	v, err := s.Get(key)
	if err != nil {
		return "", err
	}
	switch val := v.(type) {
	case string:
		return val, nil
	case int:
		return strconv.Itoa(val), nil
	case float64:
		return strconv.FormatFloat(val, 'f', -1, 64), nil
	case bool:
		return strconv.FormatBool(val), nil
	default:
		return "", fmt.Errorf("config: key %q is not a string (got %T)", key, v)
	}
}

// GetInt returns the int value at the given key path.
// Supports int, float64, and parseable string values.
func (s *Store) GetInt(key string) (int, error) {
	v, err := s.Get(key)
	if err != nil {
		return 0, err
	}
	switch n := v.(type) {
	case int:
		return n, nil
	case float64:
		return int(n), nil
	case string:
		i, err := strconv.Atoi(n)
		if err != nil {
			return 0, fmt.Errorf("config: key %q cannot be parsed as int: %w", key, err)
		}
		return i, nil
	default:
		return 0, fmt.Errorf("config: key %q is not an int (got %T)", key, v)
	}
}

// GetBool returns the bool value at the given key path.
// Supports bool, string ("true"/"false"), and int (0/1).
func (s *Store) GetBool(key string) (bool, error) {
	v, err := s.Get(key)
	if err != nil {
		return false, err
	}
	switch b := v.(type) {
	case bool:
		return b, nil
	case string:
		switch strings.ToLower(b) {
		case "true", "1", "yes":
			return true, nil
		case "false", "0", "no":
			return false, nil
		default:
			return false, fmt.Errorf("config: key %q cannot be parsed as bool: %q", key, b)
		}
	case int:
		return b != 0, nil
	default:
		return false, fmt.Errorf("config: key %q is not a bool (got %T)", key, v)
	}
}

// GetFloat64 returns the float64 value at the given key path.
// Supports float64, int, and parseable string values.
func (s *Store) GetFloat64(key string) (float64, error) {
	v, err := s.Get(key)
	if err != nil {
		return 0, err
	}
	switch n := v.(type) {
	case float64:
		return n, nil
	case int:
		return float64(n), nil
	case string:
		f, err := strconv.ParseFloat(n, 64)
		if err != nil {
			return 0, fmt.Errorf("config: key %q cannot be parsed as float64: %w", key, err)
		}
		return f, nil
	default:
		return 0, fmt.Errorf("config: key %q is not a float64 (got %T)", key, v)
	}
}

// Unmarshal unmarshals the subtree at the given key path into v.
// An empty key unmarshals the entire store. v must be a non-nil pointer.
func (s *Store) Unmarshal(key string, v interface{}) error {
	raw, err := s.Get(key)
	if err != nil {
		return err
	}
	return decode(raw, v)
}

// Data returns a copy of the full configuration tree.
func (s *Store) Data() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return copyMap(s.data)
}

// lookup traverses nested maps following the key parts.
func lookup(m map[string]interface{}, parts []string) (interface{}, error) {
	if len(parts) == 0 {
		return nil, fmt.Errorf("config: empty key")
	}
	v, ok := m[parts[0]]
	if !ok {
		return nil, fmt.Errorf("config: key %q not found", parts[0])
	}
	if len(parts) == 1 {
		return v, nil
	}
	sub, ok := v.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("config: key %q is not a map (got %T)", parts[0], v)
	}
	return lookup(sub, parts[1:])
}

// deepMerge merges src into dst recursively and returns dst.
func deepMerge(dst, src map[string]interface{}) map[string]interface{} {
	for k, sv := range src {
		dv, exists := dst[k]
		if !exists {
			dst[k] = sv
			continue
		}
		srcMap, srcIsMap := sv.(map[string]interface{})
		dstMap, dstIsMap := dv.(map[string]interface{})
		if srcIsMap && dstIsMap {
			dst[k] = deepMerge(dstMap, srcMap)
		} else {
			dst[k] = sv
		}
	}
	return dst
}

// copyMap deep-copies a map[string]interface{}.
func copyMap(m map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(m))
	for k, v := range m {
		if vm, ok := v.(map[string]interface{}); ok {
			out[k] = copyMap(vm)
		} else {
			out[k] = v
		}
	}
	return out
}

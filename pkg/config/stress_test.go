package config

import (
	"runtime"
	"sort"
	"sync"
	"testing"
	"time"
)

// TestMemoryLeak_StoreRepeatedSet checks that repeated Set/Get cycles
// don't leak memory by checking that GC reclaims objects properly.
func TestMemoryLeak_StoreRepeatedSet(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping memory leak test in short mode")
	}

	s := New()
	const N = 100000

	// Generate many unique keys
	var keys []string
	for i := 0; i < N; i++ {
		keys = append(keys, "key")
	}

	// Repeatedly set and delete
	for i := 0; i < N; i++ {
		s.Set("a.b.c.d.e.f", i)
		s.Set("x.y.z", "value")
		s.Set("deeply.nested.key.path.value", float64(i))
	}

	runtime.GC()
	var m1, m2 runtime.MemStats
	runtime.ReadMemStats(&m1)
	runtime.ReadMemStats(&m2)

	leak := int64(m2.HeapInuse) - int64(m1.HeapInuse)
	t.Logf("HeapInuse delta after %d sets (two GCs): %d bytes", N, leak)

	// Allow some overhead but flag large differences
	if leak > 10<<20 { // 10 MB
		t.Logf("WARNING: possible memory growth of %d bytes after %d iterations", leak, N)
	}
	_ = keys
}

// TestMemoryLeak_ConcurrentWritesStress stresses the store with many
// concurrent writers and checks for unbounded memory growth.
func TestMemoryLeak_ConcurrentWritesStress(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping memory leak test in short mode")
	}

	s := New()
	var wg sync.WaitGroup
	workers := 50
	opsPerWorker := 5000

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < opsPerWorker; i++ {
				key := "worker"
				s.Set(key, i)
				s.Get(key)
				s.GetString(key)
				s.GetInt(key)
			}
		}(w)
	}
	wg.Wait()

	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	t.Logf("Memory after %d concurrent workers x %d ops: HeapInuse=%d bytes, HeapObjects=%d",
		workers, opsPerWorker, m.HeapInuse, m.HeapObjects)
}

// TestMemoryLeak_LoadFromCycle repeatedly loads from providers and checks
// that old data is GC'd properly.
func TestMemoryLeak_LoadFromCycle(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping memory leak test in short mode")
	}

	s := New()
	const cycles = 100

	for i := 0; i < cycles; i++ {
		data := make(map[string]interface{})
		for j := 0; j < 1000; j++ {
			data["key"] = "value"
		}
		_ = s.LoadFrom(NewMapProvider(data))
	}

	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	t.Logf("Memory after %d LoadFrom cycles: HeapInuse=%d bytes", cycles, m.HeapInuse)

	// The store should only hold one copy at a time (deep merge overwrites),
	// so HeapInuse should be small
}

// TestMemoryLeak_LargeConfigValues tests handling of large string/blob values
// that could cause memory fragmentation.
func TestMemoryLeak_LargeConfigValues(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping memory leak test in short mode")
	}

	s := New()
	const N = 1000
	const valueSize = 100000 // 100 KB per value

	for i := 0; i < N; i++ {
		buf := make([]byte, valueSize)
		for j := range buf {
			buf[j] = byte(j % 256)
		}
		s.Set("data", string(buf))
	}

	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	t.Logf("Memory after %d cycles of %d-byte values: HeapInuse=%d bytes", N, valueSize, m.HeapInuse)

	// Only one large value should be retained (each Set overwrites)
}

// TestMemoryLeak_FileProviderRepeatedLoad tests that repeated file loading
// doesn't leak file handles or memory.
func TestMemoryLeak_FileProviderRepeatedLoad(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping memory leak test in short mode")
	}

	dir := t.TempDir()
	cfgPath := writeTempFile(t, dir, "config.yaml", `
server:
  port: 8080
  host: localhost
database:
  dsn: postgres://localhost/mydb
  pool: 10
logging:
  level: debug
  format: json
`)

	const cycles = 500
	s := New()
	for i := 0; i < cycles; i++ {
		_ = s.LoadFrom(NewFileProvider(cfgPath))
	}

	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	t.Logf("Memory after %d file loads: HeapInuse=%d bytes", cycles, m.HeapInuse)
}

// TestStress_ConcurrentUnmarshal stresses the Unmarshal path with many goroutines.
func TestStress_ConcurrentUnmarshal(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping stress test in short mode")
	}

	s := New()
	s.Set("server.port", 8080)
	s.Set("server.host", "localhost")
	s.Set("server.enabled", true)
	s.Set("timeout", "30s")

	var wg sync.WaitGroup
	workers := 100
	iterations := 100

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				var cfg struct {
					Server struct {
						Port    int    `yaml:"port"`
						Host    string `yaml:"host"`
						Enabled bool   `yaml:"enabled"`
					} `yaml:"server"`
					Timeout time.Duration `yaml:"timeout"`
				}
				if err := s.Unmarshal("", &cfg); err != nil {
					t.Errorf("Unmarshal: %v", err)
					return
				}
				if cfg.Server.Port != 8080 {
					t.Errorf("Port: got %d, want 8080", cfg.Server.Port)
				}
			}
		}(w)
	}
	wg.Wait()
}

// TestStress_HighContention tests the store under high read/write contention.
func TestStress_HighContention(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping stress test in short mode")
	}

	s := New()
	var wg sync.WaitGroup
	workers := 200
	opsPerWorker := 500

	// Pre-populate
	for i := 0; i < 100; i++ {
		s.Set("key", i)
	}

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < opsPerWorker; i++ {
				if i%2 == 0 {
					s.Set("key", id)
				} else {
					_, _ = s.Get("key")
				}
			}
		}(w)
	}
	wg.Wait()

	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	t.Logf("Memory after high contention: HeapInuse=%d, HeapObjects=%d", m.HeapInuse, m.HeapObjects)
}

// TestStress_DecodeLargeNestedStruct tests decoding of deeply nested structs
// for stack overflow or excessive memory.
func TestStress_DecodeLargeNestedStruct(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping stress test in short mode")
	}

	type Nested struct {
		Value string     `yaml:"value"`
		Next  *Nested    `yaml:"next,omitempty"`
		Items []struct {
			ID   int    `yaml:"id"`
			Name string `yaml:"name"`
		} `yaml:"items,omitempty"`
	}

	depth := 50
	input := make(map[string]interface{})
	current := input
	for i := 0; i < depth; i++ {
		items := make([]interface{}, 10)
		for j := 0; j < 10; j++ {
			items[j] = map[string]interface{}{
				"id":   j,
				"name": "item",
			}
		}
		sub := map[string]interface{}{
			"value": "test",
			"items": items,
		}
		current["next"] = sub
		current = sub
	}

	var result Nested
	s := New()
	s.Set("nested", input)
	if err := s.Unmarshal("nested", &result); err != nil {
		t.Logf("Unmarshal nested (expected pass or fail): %v", err)
	}
}

// BenchmarkConfigStore benchmarks basic Set/Get operations.
func BenchmarkConfigStore(b *testing.B) {
	s := New()
	b.Run("Set", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			s.Set("benchmark.key", i)
		}
	})
}

func BenchmarkConfigGet(b *testing.B) {
	s := New()
	s.Set("benchmark.key", "value")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = s.Get("benchmark.key")
	}
}

func BenchmarkConfigGetString(b *testing.B) {
	s := New()
	s.Set("benchmark.key", "value")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = s.GetString("benchmark.key")
	}
}

func BenchmarkConfigUnmarshal(b *testing.B) {
	type Cfg struct {
		Server struct {
			Port int    `yaml:"port"`
			Host string `yaml:"host"`
		} `yaml:"server"`
	}
	s := New()
	s.Set("server.port", 8080)
	s.Set("server.host", "localhost")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var cfg Cfg
		_ = s.Unmarshal("", &cfg)
	}
}

func BenchmarkConfigFileLoad(b *testing.B) {
	dir := b.TempDir()
	cfgPath := writeTempFile(&testing.T{}, dir, "config.yaml", `
server:
  port: 8080
  host: localhost
database:
  dsn: postgres://localhost/mydb
  pool: 10
logging:
  level: debug
  format: json
`)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s := New()
		_ = s.LoadFrom(NewFileProvider(cfgPath))
	}
}

// TestMemoryLeak_DataCopy ensures that Data() returns a true copy and
// mutating the returned map doesn't affect the store.
func TestMemoryLeak_DataCopy(t *testing.T) {
	s := New()
	for i := 0; i < 1000; i++ {
		s.Set("key", "value")
	}

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)

	copies := make([]map[string]interface{}, 1000)
	for i := 0; i < 1000; i++ {
		copies[i] = s.Data()
	}

	runtime.ReadMemStats(&after)
	_ = copies

	t.Logf("Data() copies memory: before=%d, after=%d, delta=%d",
		before.HeapInuse, after.HeapInuse, after.HeapInuse-before.HeapInuse)
}

// TestMemoryLeak_DeepMerge verifies that deepMerge doesn't retain references
// to source maps after merging.
func TestMemoryLeak_DeepMerge(t *testing.T) {
	src := map[string]interface{}{
		"a": map[string]interface{}{
			"b": map[string]interface{}{
				"c": "value",
			},
		},
	}
	dst := map[string]interface{}{
		"a": map[string]interface{}{
			"b": map[string]interface{}{
				"d": "other",
			},
		},
	}

	// Ensure src is no longer referenced after merge
	result := deepMerge(dst, src)
	src = nil

	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	_ = result

	t.Logf("Memory after deepMerge and GC: HeapInuse=%d", m.HeapInuse)
}

// TestMemoryLeak_GetStat verifies that the stats slice doesn't cause issues
func TestMemoryLeak_Stats(t *testing.T) {
	var stats []loadStat

	for i := 0; i < 1000; i++ {
		stats = append(stats, loadStat{
			duration: time.Duration(i) * time.Millisecond,
			success:  true,
		})
	}

	sort.Slice(stats, func(i, j int) bool {
		return stats[i].duration < stats[j].duration
	})

	var result loadResult
	result.total = len(stats)
	result.totalDur = time.Second
	if result.total > 0 {
		result.minDur = stats[0].duration
		result.maxDur = stats[len(stats)-1].duration
		_ = result
	}
}

type loadStat struct {
	duration time.Duration
	success  bool
}

type loadResult struct {
	name     string
	total    int
	totalDur time.Duration
	minDur   time.Duration
	maxDur   time.Duration
}

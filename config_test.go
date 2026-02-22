package configo

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ─── Existing tests ────────────────────────────────────────────────────────────

func TestParseDefault(t *testing.T) {
	t.Run("simple", func(t *testing.T) {
		type confTest struct {
			Address string `configo:"address" default:"127.0.0.1"`
			Port    int    `configo:"port" default:"80"`
		}

		c, err := Parse[confTest](Option{})

		assert.NoError(t, err)
		assert.Equal(t, c.Address, "127.0.0.1")
		assert.Equal(t, c.Port, 80)
	})
	t.Run("struct into struct", func(t *testing.T) {
		type confTest struct {
			Http struct {
				Tls struct {
					Enabled bool `configo:"enabled" default:"true"`
				} `configo:"tls"`
				Address string `configo:"address" default:"127.0.0.1"`
				Port    int    `configo:"port" default:"80"`
			} `configo:"http"`
		}

		c, err := Parse[confTest](Option{})

		assert.NoError(t, err)
		assert.Equal(t, c.Http.Tls.Enabled, true)
		assert.Equal(t, c.Http.Address, "127.0.0.1")
		assert.Equal(t, c.Http.Port, 80)
	})
	t.Run("pointers", func(t *testing.T) {
		type confTest struct {
			Address *string `configo:"address" default:"127.0.0.1"`
			Port    *int    `configo:"port" default:"80"`
		}
		c, err := Parse[confTest](Option{})

		assert.NoError(t, err)
		assert.Equal(t, *c.Address, "127.0.0.1")
		assert.Equal(t, *c.Port, 80)
	})
	t.Run("struct pointers", func(t *testing.T) {
		type confTest struct {
			Http *struct {
				Tls struct {
					Enabled bool `configo:"enabled" default:"true"`
				} `configo:"tls"`
				Address string `configo:"address" default:"127.0.0.1"`
				Port    *int   `configo:"port" default:"80"`
			} `configo:"http"`
		}

		c, err := Parse[confTest](Option{})

		assert.NoError(t, err)
		assert.Equal(t, c.Http.Tls.Enabled, true)
		assert.Equal(t, c.Http.Address, "127.0.0.1")
		assert.Equal(t, *c.Http.Port, 80)
	})
}

func TestParseWithEnv(t *testing.T) {
	type confTest struct {
		Test struct {
			Env string `configo:"env" default:"test"`
		} `configo:"test"`
	}

	t.Run("with prefix", func(t *testing.T) {
		err := os.Setenv("CONFIGO_TEST2_TEST_ENV", "test_env")
		assert.NoError(t, err)

		c, err := Parse[confTest](Option{
			EnvPrefix:  "CONFIGO",
			EnvInclude: true,
			Key:        "test2",
		})
		assert.NoError(t, err)
		assert.Equal(t, c.Test.Env, "test_env")

		os.Unsetenv("CONFIGO_TEST2_TEST_ENV")
	})
	t.Run("without prefix", func(t *testing.T) {
		err := os.Setenv("TEST_ENV", "test_env")
		assert.NoError(t, err)

		c, err := Parse[confTest](Option{
			EnvInclude: true,
		})

		assert.NoError(t, err)
		assert.Equal(t, c.Test.Env, "test_env")

		os.Unsetenv("TEST_ENV")
	})
}

func TestParseWithAnyFields(t *testing.T) {
	type confTest struct {
		Http struct {
			Address string `configo:"host" default:"127.0.0.1"`
			Port    int    `configo:"port" default:"80"`
		} `configo:"http"`
	}

	os.Setenv("QWE_SERVER_HTTP_PORT", "8081")

	c, err := Parse[confTest](Option{
		Path:       "data/config.json",
		Key:        "server",
		EnvInclude: true,
		EnvPrefix:  "QWE",
	})

	require.NoError(t, err)
	assert.Equal(t, c.Http.Address, "localhost")
	assert.Equal(t, c.Http.Port, 8081)
}

func TestParseSlice(t *testing.T) {
	os.Unsetenv("QWE_SERVER_HTTP_PORT")

	type confTest struct {
		Extensions struct {
			Available []string `configo:"available"`
		} `configo:"extensions"`
		Http struct {
			Address string `configo:"host" default:"127.0.0.1"`
			Port    int    `configo:"port" default:"80"`
		} `configo:"http"`
	}

	c, err := Parse[confTest](Option{
		Path:       "data/extensions.yaml",
		Key:        "server",
		EnvInclude: true,
		EnvPrefix:  "QWE",
	})

	require.NoError(t, err)
	assert.Equal(t, c.Http.Address, "localhost")
	assert.Equal(t, c.Http.Port, 8080)
	assert.Len(t, c.Extensions.Available, 3)
}

// ─── MustParse ─────────────────────────────────────────────────────────────────

func TestMustParse(t *testing.T) {
	t.Run("success returns value", func(t *testing.T) {
		type confTest struct {
			Port int `configo:"port" default:"9000"`
		}
		c := MustParse[confTest](Option{})
		assert.Equal(t, 9000, c.Port)
	})

	t.Run("panics when parse fails", func(t *testing.T) {
		// "scalar_key" in the temp file is a plain string, not a map → triggers "config not found"
		tmpFile := writeTempJSON(t, `{"scalar_key":"not_a_map","other":{"x":1}}`)

		type empty struct{}
		assert.Panics(t, func() {
			MustParse[empty](Option{
				Path: tmpFile,
				Key:  "scalar_key",
			})
		})
	})
}

// ─── Parse — error paths ───────────────────────────────────────────────────────

func TestParseErrors(t *testing.T) {
	t.Run("key value is scalar not map", func(t *testing.T) {
		tmpFile := writeTempJSON(t, `{"scalar_key":"just_a_string"}`)

		type empty struct{}
		_, err := Parse[empty](Option{
			Path: tmpFile,
			Key:  "scalar_key",
		})
		assert.Error(t, err)
		assert.EqualError(t, err, "config not found")
	})
}

// ─── Parse — file formats ──────────────────────────────────────────────────────

func TestParseFromYAML(t *testing.T) {
	type confTest struct {
		Http struct {
			Address string `configo:"host" default:"127.0.0.1"`
			Port    int    `configo:"port" default:"80"`
		} `configo:"http"`
	}

	c, err := Parse[confTest](Option{
		Path: "data/config.yaml",
		Key:  "server",
	})

	require.NoError(t, err)
	assert.Equal(t, "localhost", c.Http.Address)
	assert.Equal(t, 8080, c.Http.Port)
}

func TestParseFromJSONNoEnv(t *testing.T) {
	type confTest struct {
		Http struct {
			Address string `configo:"host" default:"127.0.0.1"`
			Port    int    `configo:"port" default:"80"`
		} `configo:"http"`
	}

	c, err := Parse[confTest](Option{
		Path: "data/config.json",
		Key:  "server",
	})

	require.NoError(t, err)
	assert.Equal(t, "localhost", c.Http.Address)
	assert.Equal(t, 8080, c.Http.Port)
}

// ─── Parse — default tag variants ─────────────────────────────────────────────

func TestParseDefaultTagVariants(t *testing.T) {
	t.Run("field without default tag gets zero value", func(t *testing.T) {
		type confTest struct {
			Address string `configo:"address"`
			Port    int    `configo:"port" default:"8080"`
		}
		c, err := Parse[confTest](Option{})
		assert.NoError(t, err)
		assert.Equal(t, "", c.Address)
		assert.Equal(t, 8080, c.Port)
	})

	t.Run("field with configo dash is skipped", func(t *testing.T) {
		type confTest struct {
			Skipped string `configo:"-" default:"ignored"`
			Name    string `configo:"name" default:"hello"`
		}
		c, err := Parse[confTest](Option{})
		assert.NoError(t, err)
		assert.Equal(t, "", c.Skipped)
		assert.Equal(t, "hello", c.Name)
	})

	t.Run("field without configo tag is ignored", func(t *testing.T) {
		type confTest struct {
			NoTag string
			Port  int `configo:"port" default:"7070"`
		}
		c, err := Parse[confTest](Option{})
		assert.NoError(t, err)
		assert.Equal(t, "", c.NoTag)
		assert.Equal(t, 7070, c.Port)
	})

	t.Run("bool default false", func(t *testing.T) {
		type confTest struct {
			Active bool `configo:"active" default:"false"`
		}
		c, err := Parse[confTest](Option{})
		assert.NoError(t, err)
		assert.False(t, c.Active)
	})

	t.Run("various int and uint types", func(t *testing.T) {
		type confTest struct {
			I8  int8   `configo:"i8"  default:"8"`
			I16 int16  `configo:"i16" default:"16"`
			I32 int32  `configo:"i32" default:"32"`
			I64 int64  `configo:"i64" default:"64"`
			U   uint   `configo:"u"   default:"1"`
			U8  uint8  `configo:"u8"  default:"8"`
			U16 uint16 `configo:"u16" default:"16"`
			U32 uint32 `configo:"u32" default:"32"`
			U64 uint64 `configo:"u64" default:"64"`
		}
		c, err := Parse[confTest](Option{})
		assert.NoError(t, err)
		assert.Equal(t, int8(8), c.I8)
		assert.Equal(t, int16(16), c.I16)
		assert.Equal(t, int32(32), c.I32)
		assert.Equal(t, int64(64), c.I64)
		assert.Equal(t, uint(1), c.U)
		assert.Equal(t, uint8(8), c.U8)
		assert.Equal(t, uint16(16), c.U16)
		assert.Equal(t, uint32(32), c.U32)
		assert.Equal(t, uint64(64), c.U64)
	})
}

// ─── Parse — env without key ───────────────────────────────────────────────────

func TestParseEnvNoKey(t *testing.T) {
	type confTest struct {
		Address string `configo:"address" default:"127.0.0.1"`
	}
	t.Cleanup(func() {
		os.Unsetenv("ADDRESS")
		os.Unsetenv("MYAPP_ADDRESS")
	})

	t.Run("env without prefix overrides default", func(t *testing.T) {
		require.NoError(t, os.Setenv("ADDRESS", "192.168.0.1"))
		c, err := Parse[confTest](Option{EnvInclude: true})
		assert.NoError(t, err)
		assert.Equal(t, "192.168.0.1", c.Address)
	})

	t.Run("env with prefix overrides default", func(t *testing.T) {
		require.NoError(t, os.Setenv("MYAPP_ADDRESS", "10.0.0.1"))
		c, err := Parse[confTest](Option{EnvInclude: true, EnvPrefix: "MYAPP"})
		assert.NoError(t, err)
		assert.Equal(t, "10.0.0.1", c.Address)
	})
}

// ─── provideDefaultTag ─────────────────────────────────────────────────────────

func TestProvideDefaultTag(t *testing.T) {
	t.Run("non-pointer input is no-op", func(t *testing.T) {
		type confTest struct {
			Port int `configo:"port" default:"80"`
		}
		c := confTest{}
		provideDefaultTag(c) // value, not pointer — must return immediately
		assert.Equal(t, 0, c.Port)
	})
}

// ─── provideDefaultTagInternal ─────────────────────────────────────────────────

func TestProvideDefaultTagInternal(t *testing.T) {
	t.Run("non-struct value returns early", func(t *testing.T) {
		v := 42
		rv := reflect.ValueOf(&v).Elem() // Kind = Int, not Struct
		provideDefaultTagInternal(rv)    // must return without panic
		assert.Equal(t, 42, v)
	})
}

// ─── setValue ─────────────────────────────────────────────────────────────────

func TestSetValue(t *testing.T) {
	t.Run("cannot set is no-op", func(t *testing.T) {
		var v int
		rv := reflect.ValueOf(v) // not addressable → CanSet() == false
		setValue(rv, "42")
		assert.Equal(t, 0, v)
	})

	t.Run("invalid int string does not change value", func(t *testing.T) {
		var v int
		rv := reflect.ValueOf(&v).Elem()
		setValue(rv, "not_an_int")
		assert.Equal(t, 0, v)
	})

	t.Run("int64", func(t *testing.T) {
		var v int64
		rv := reflect.ValueOf(&v).Elem()
		setValue(rv, "123456789")
		assert.Equal(t, int64(123456789), v)
	})

	t.Run("uint", func(t *testing.T) {
		var v uint
		rv := reflect.ValueOf(&v).Elem()
		setValue(rv, "42")
		assert.Equal(t, uint(42), v)
	})

	t.Run("uint32", func(t *testing.T) {
		var v uint32
		rv := reflect.ValueOf(&v).Elem()
		setValue(rv, "32")
		assert.Equal(t, uint32(32), v)
	})

	t.Run("string", func(t *testing.T) {
		var v string
		rv := reflect.ValueOf(&v).Elem()
		setValue(rv, "hello")
		assert.Equal(t, "hello", v)
	})

	t.Run("bool true", func(t *testing.T) {
		var v bool
		rv := reflect.ValueOf(&v).Elem()
		setValue(rv, "true")
		assert.True(t, v)
	})

	t.Run("bool false", func(t *testing.T) {
		v := true
		rv := reflect.ValueOf(&v).Elem()
		setValue(rv, "false")
		assert.False(t, v)
	})

	t.Run("struct value is no-op and does not recurse", func(t *testing.T) {
		type inner struct{ Name string }
		v := inner{Name: "original"}
		rv := reflect.ValueOf(&v).Elem()
		setValue(rv, "ignored") // must not infinite-loop
		assert.Equal(t, "original", v.Name)
	})
}

// ─── MarshalConf ───────────────────────────────────────────────────────────────

func TestMarshalConf(t *testing.T) {
	type AppConf struct {
		Host string
		Port int
	}
	conf := AppConf{Host: "localhost", Port: 8080}

	t.Run("json format contains values and service name", func(t *testing.T) {
		result := MarshalConf(FormatJson, "APP", "myapp", conf)
		assert.True(t, strings.HasPrefix(strings.TrimSpace(result), "{"))
		assert.Contains(t, result, "localhost")
		assert.Contains(t, result, "myapp")
	})

	t.Run("env format flat struct", func(t *testing.T) {
		result := MarshalConf(FormatEnv, "APP", "myapp", conf)
		assert.Contains(t, result, "APP_")
		assert.Contains(t, result, "=")
		assert.Contains(t, strings.ToUpper(result), "LOCALHOST")
	})

	t.Run("env format nested struct expands keys", func(t *testing.T) {
		type ServerConf struct {
			Http AppConf
		}
		nested := ServerConf{Http: conf}
		result := MarshalConf(FormatEnv, "SVC", "server", nested)
		assert.Contains(t, result, "SVC_")
		assert.Contains(t, result, "localhost")
	})

	t.Run("unknown format falls back to json", func(t *testing.T) {
		result := MarshalConf("toml", "APP", "myapp", conf)
		assert.True(t, strings.HasPrefix(strings.TrimSpace(result), "{"))
		assert.Contains(t, result, "localhost")
	})
}

// ─── helpers ──────────────────────────────────────────────────────────────────

// writeTempJSON creates a temporary JSON file and returns its path.
// The file is automatically removed when the test ends.
func writeTempJSON(t *testing.T, content string) string {
	t.Helper()
	f, err := os.CreateTemp("", "configo-test-*.json")
	require.NoError(t, err)
	_, err = f.WriteString(content)
	require.NoError(t, err)
	require.NoError(t, f.Close())
	t.Cleanup(func() { os.Remove(f.Name()) })
	return f.Name()
}

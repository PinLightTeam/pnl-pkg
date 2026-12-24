package config

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type testConfig struct {
	Name string `yaml:"name" env:"PNL_TEST_NAME"`
	Port int    `yaml:"port" env:"PNL_TEST_PORT"`
}

func TestLoad(t *testing.T) {
	t.Setenv("PNL_TEST_NAME", "")
	t.Setenv("PNL_TEST_PORT", "")
	if err := os.Unsetenv("PNL_TEST_NAME"); err != nil {
		t.Fatal(err)
	}
	if err := os.Unsetenv("PNL_TEST_PORT"); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte("name: file\nport: 8080\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load[testConfig](WithPaths(filepath.Join(dir, "missing"), path), WithoutEnv())
	if err != nil || cfg == nil || *cfg != (testConfig{"file", 8080}) {
		t.Fatalf("%+v %v", cfg, err)
	}
	t.Setenv("PNL_TEST_NAME", "environment")
	t.Setenv("PNL_TEST_PORT", "9090")
	cfg, err = Load[testConfig](WithPaths(path), WithEnv(""))
	if err != nil || cfg == nil || *cfg != (testConfig{"environment", 9090}) {
		t.Fatalf("%+v %v", cfg, err)
	}
	cfg, err = Load[testConfig](WithPaths())
	if err != nil || cfg == nil || cfg.Name != "environment" {
		t.Fatalf("env only: %+v %v", cfg, err)
	}
	if got := MustLoad[testConfig](WithPaths()); got.Port != 9090 {
		t.Fatal(got)
	}
}
func TestLoadErrors(t *testing.T) {
	if cfg, err := Load[testConfig](WithPaths(), WithoutEnv()); cfg != nil || !errors.Is(err, ErrConfigNotFound) {
		t.Fatalf("%+v %v", cfg, err)
	}
	path := filepath.Join(t.TempDir(), "bad.yaml")
	if err := os.WriteFile(path, []byte("name: ["), 0600); err != nil {
		t.Fatal(err)
	}
	if cfg, err := Load[testConfig](WithPaths(path)); cfg != nil || !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("%+v %v", cfg, err)
	}
	t.Setenv("PNL_TEST_PORT", "not-an-integer")
	if cfg, err := Load[testConfig](WithPaths()); cfg != nil || err == nil {
		t.Fatalf("%+v %v", cfg, err)
	}
	t.Run("MustLoad panics", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic")
			}
		}()
		MustLoad[testConfig](WithPaths(), WithoutEnv())
	})
}
func TestEnvironment(t *testing.T) {
	const key = "PNL_PKG_TEST_ENV"
	t.Setenv(key, "")
	if got := GetEnv(key, "fallback"); got != "fallback" {
		t.Fatal(got)
	}
	t.Run("required missing", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic")
			}
		}()
		MustGetEnv(key)
	})
	t.Setenv(key, "value")
	if GetEnv(key, "fallback") != "value" || MustGetEnv(key) != "value" {
		t.Fatal("environment not read")
	}
}
func TestOptions(t *testing.T) {
	o := defaultOptions()
	if !o.UseEnv || len(o.Paths) != 2 {
		t.Fatalf("%+v", o)
	}
	WithPaths("one", "two")(o)
	WithoutEnv()(o)
	if o.UseEnv {
		t.Fatal("WithoutEnv ignored")
	}
	WithEnv("APP")(o)
	WithRequired("Name", "Port")(o)
	if !o.UseEnv || o.EnvPrefix != "APP" || !reflect.DeepEqual(o.Paths, []string{"one", "two"}) || !reflect.DeepEqual(o.Required, []string{"Name", "Port"}) {
		t.Fatalf("%+v", o)
	}
}

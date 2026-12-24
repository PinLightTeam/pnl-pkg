package logger

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func TestOptions(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want zapcore.Level
	}{{"debug", zapcore.DebugLevel}, {"info", zapcore.InfoLevel}, {"warn", zapcore.WarnLevel}, {"error", zapcore.ErrorLevel}, {"unknown", zapcore.InfoLevel}} {
		o := defaultOptions()
		WithLevel(tc.in)(o)
		if o.Level != tc.want {
			t.Errorf("level %q=%v", tc.in, o.Level)
		}
	}
	o := defaultOptions()
	if o.Encoding != "json" || !o.AddCaller || o.Output == nil || o.AddStack == nil {
		t.Fatalf("defaults: %+v", o)
	}
	WithEncoding("console")(o)
	WithEncoding("invalid")(o)
	if o.Encoding != "console" {
		t.Fatal("invalid encoding overwrote valid encoding")
	}
	WithEncoding("json")(o)
	var b bytes.Buffer
	output := zapcore.AddSync(&b)
	WithOutput(output)(o)
	WithServiceName("test")(o)
	WithCaller(false)(o)
	WithStacktrace(nil)(o)
	if o.Encoding != "json" || o.Output != output || o.ServiceName != "test" || o.AddCaller || o.AddStack != nil {
		t.Fatalf("options: %+v", o)
	}
}
func TestNewJSON(t *testing.T) {
	for _, caller := range []bool{false, true} {
		t.Run(map[bool]string{false: "without caller", true: "with caller"}[caller], func(t *testing.T) {
			var b bytes.Buffer
			l := New(WithOutput(zapcore.AddSync(&b)), WithLevel("warn"), WithServiceName("test"), WithCaller(caller), WithStacktrace(zapcore.ErrorLevel))
			l.Info("filtered")
			if b.Len() != 0 {
				t.Fatal("info was not filtered")
			}
			l.Error("failed", Err(errors.New("cause")), String("name", "value"), Int("count", 2), Int64("large", 3), Any("object", map[string]int{"id": 1}))
			var got map[string]any
			if err := json.Unmarshal(b.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			for k, want := range map[string]any{"level": "error", "msg": "failed", "service": "test", "error": "cause", "name": "value", "count": float64(2), "large": float64(3)} {
				if got[k] != want {
					t.Errorf("%s=%v, want %v", k, got[k], want)
				}
			}
			_, hasCaller := got["caller"]
			if hasCaller != caller {
				t.Errorf("caller=%v, want %v", hasCaller, caller)
			}
			if got["stacktrace"] == nil || got["ts"] == nil {
				t.Fatal("missing stacktrace or timestamp")
			}
			if !reflect.DeepEqual(got["object"], map[string]any{"id": float64(1)}) {
				t.Fatal(got["object"])
			}
		})
	}
}
func TestConsoleAndNoStack(t *testing.T) {
	var b bytes.Buffer
	l := New(WithOutput(zapcore.AddSync(&b)), WithEncoding("console"), WithCaller(false), WithStacktrace(nil))
	l.Error("console message")
	if !strings.Contains(b.String(), "console message") || strings.Contains(b.String(), "goroutine") {
		t.Fatal(b.String())
	}
}
func TestEnvironment(t *testing.T) {
	for _, tc := range []struct {
		env   string
		level zapcore.Level
	}{{EnvLocal, zapcore.DebugLevel}, {EnvDev, zapcore.DebugLevel}, {EnvProd, zapcore.InfoLevel}, {"other", zapcore.InfoLevel}} {
		t.Run(tc.env, func(t *testing.T) {
			l := NewByEnv(tc.env, "test")
			if !l.Core().Enabled(tc.level) || l.Core().Enabled(tc.level-1) {
				t.Fatalf("unexpected level for %s", tc.env)
			}
		})
	}
}
func TestGlobalAndNop(t *testing.T) {
	old := zap.L()
	defer zap.ReplaceGlobals(old)
	l := MustNewByEnv(EnvDev, "test")
	if zap.L() != l {
		t.Fatal("global not replaced")
	}
	if NewNop().Core().Enabled(zapcore.FatalLevel) {
		t.Fatal("nop logger enabled")
	}
}
func TestNewTest(t *testing.T) {
	l, b := NewTest()
	if l == nil || b == nil || !l.Core().Enabled(zapcore.DebugLevel) {
		t.Fatal("invalid test logger")
	}
	if err := b.Stop(); err != nil {
		t.Fatal(err)
	}
}

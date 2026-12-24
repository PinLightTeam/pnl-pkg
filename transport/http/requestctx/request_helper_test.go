package context

import (
	"errors"
	"net/http/httptest"
	"testing"

	httpctx "github.com/PinLightTeam/pnl-pkg/transport/http"
	"github.com/gin-gonic/gin"
)

func TestGetUserIDAndName(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	if _, err := GetUserID(c); !errors.Is(err, ErrUserIDNotFound) {
		t.Fatalf("missing ID error = %v", err)
	}
	if _, err := GetUserName(c); !errors.Is(err, ErrUserNamaNotFound) {
		t.Fatalf("missing name error = %v", err)
	}
	c.Set(httpctx.UserIDKey, "wrong")
	c.Set(httpctx.UsernameKey, 12)
	if _, err := GetUserID(c); !errors.Is(err, ErrInvalidType) {
		t.Fatalf("invalid ID type error = %v", err)
	}
	if _, err := GetUserName(c); !errors.Is(err, ErrInvalidType) {
		t.Fatalf("invalid name type error = %v", err)
	}
	c.Set(httpctx.UserIDKey, 42)
	c.Set(httpctx.UsernameKey, "Ada")
	if got, err := GetUserID(c); err != nil || got != 42 {
		t.Fatalf("GetUserID = %d, %v", got, err)
	}
	if got, err := GetUserName(c); err != nil || got != "Ada" {
		t.Fatalf("GetUserName = %q, %v", got, err)
	}
}

func TestGetUserInfo(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	if got, err := GetUserInfo(c); !errors.Is(err, ErrUserNamaNotFound) || got != (UserInput{}) {
		t.Fatalf("missing name = %#v, %v", got, err)
	}
	c.Set(httpctx.UsernameKey, "Grace")
	if got, err := GetUserInfo(c); !errors.Is(err, ErrUserIDNotFound) || got != (UserInput{}) {
		t.Fatalf("missing ID = %#v, %v", got, err)
	}
	c.Set(httpctx.UserIDKey, 9)
	got, err := GetUserInfo(c)
	if err != nil || got != (UserInput{UserID: 9, UserName: "Grace"}) {
		t.Fatalf("GetUserInfo = %#v, %v", got, err)
	}
	c.Set(httpctx.UserIsAdminKey, true)
	got, err = GetUserInfo(c)
	if err != nil || got != (UserInput{UserID: 9, UserName: "Grace", IsAdmin: true}) {
		t.Fatalf("admin GetUserInfo = %#v, %v", got, err)
	}
	c.Set(httpctx.UserIsAdminKey, "wrong")
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic on wrong admin context type")
		}
	}()
	_, _ = GetUserInfo(c)
}

func TestNewUserInput(t *testing.T) {
	want := UserInput{UserID: 2, UserName: "Lin", IsAdmin: true}
	if got := NewUserInput(2, "Lin", true); got != want {
		t.Fatalf("NewUserInput = %#v", got)
	}
}

func TestGetTraceID(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	if GetTraceID(c) != "" {
		t.Fatal("expected empty trace id")
	}
	c.Set("traceID", "tid")
	if got := GetTraceID(c); got != "tid" {
		t.Fatalf("trace ID = %q", got)
	}
}

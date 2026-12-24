package cache

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestMiddlewareCachesOnlySuccessfulGET(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cache := NewMemoryCache()
	calls := 0
	r := gin.New()
	r.Use(Middleware(cache, Options{TTL: 30 * time.Second, Prefix: "test"}))
	r.GET("/ok", func(c *gin.Context) { calls++; c.Header("X-Example", "yes"); c.JSON(201, gin.H{"call": calls}) })
	r.POST("/ok", func(c *gin.Context) { calls++; c.String(200, "post") })
	r.GET("/fail", func(c *gin.Context) { calls++; c.String(500, "failure") })
	request := func(method, path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(method, path, nil))
		return w
	}

	first := request(http.MethodGet, "/ok")
	if first.Code != 201 || first.Header().Get("X-Cache-Status") != "MISS" || calls != 1 {
		t.Fatalf("first GET: status=%d headers=%v calls=%d", first.Code, first.Header(), calls)
	}
	second := request(http.MethodGet, "/ok")
	if second.Code != 201 || second.Header().Get("X-Cache-Status") != "HIT" || second.Header().Get("X-Cache-TTL") != "30" || second.Header().Get("X-Example") != "yes" || second.Body.String() != first.Body.String() || calls != 1 {
		t.Fatalf("cache hit: status=%d headers=%v body=%q calls=%d", second.Code, second.Header(), second.Body.String(), calls)
	}
	if got := request(http.MethodPost, "/ok"); got.Code != 200 || got.Header().Get("X-Cache-Status") != "" || calls != 2 {
		t.Fatalf("POST should bypass cache: %d %v calls=%d", got.Code, got.Header(), calls)
	}
	fail1 := request(http.MethodGet, "/fail")
	fail2 := request(http.MethodGet, "/fail")
	if fail1.Code != 500 || fail2.Code != 500 || calls != 4 {
		t.Fatalf("non-2xx response was cached: calls=%d", calls)
	}
}

func TestMiddlewareCanonicalizesQueryAndPrefix(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cache := NewMemoryCache()
	calls := 0
	r := gin.New()
	r.Use(Middleware(cache, Options{Prefix: "p", TTL: time.Minute}))
	r.GET("/q", func(c *gin.Context) { calls++; c.String(200, "%s", c.Request.URL.RawQuery) })
	for _, path := range []string{"/q?b=2&a=1&a=0", "/q?a=0&b=2&a=1"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != 200 {
			t.Fatal(w.Code)
		}
	}
	if calls != 1 {
		t.Fatalf("equivalent query strings invoked handler %d times", calls)
	}
	if got := KeyForPath("p", "/q"); got != "p:GET:/q" {
		t.Fatalf("KeyForPath = %q", got)
	}
}

func TestMiddlewareIgnoresMalformedCacheEntry(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cache := NewMemoryCache()
	ctx := context.Background()
	key := "p:GET:/x"
	if err := cache.Set(ctx, key, []byte("not json"), time.Minute); err != nil {
		t.Fatal(err)
	}
	calls := 0
	r := gin.New()
	r.Use(Middleware(cache, Options{Prefix: "p", TTL: time.Minute}))
	r.GET("/x", func(c *gin.Context) { calls++; c.String(200, "fresh") })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/x", nil))
	if w.Code != 200 || w.Body.String() != "fresh" || calls != 1 || w.Header().Get("X-Cache-Status") != "MISS" {
		t.Fatalf("malformed entry response: %d %q %v", w.Code, w.Body.String(), w.Header())
	}
}

func TestBuildKeyQueryOrdering(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, url := range []string{"/path?z=2&a=3&a=1", "/path?a=1&z=2&a=3"} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodGet, url, nil)
		if got, want := buildKey(c, "cache"), "cache:GET:/path?a=1&a=3&z=2"; got != want {
			t.Errorf("buildKey = %q, want %q", got, want)
		}
	}
}

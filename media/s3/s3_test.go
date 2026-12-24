package s3

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/minio/minio-go/v7"
	"go.uber.org/zap"
)

func TestCategoryValidation(t *testing.T) {
	for _, category := range []CategoryStorage{CategoryMarkPhoto, CategoryCommentPhoto, CategoryTemp, CategoryCategories, CategoryProfileAvatar, CategoryAchievement, CategoryPost} {
		if err := category.Validate(); err != nil || category.String() != string(category) {
			t.Errorf("category %q: Validate() = %v, String() = %q", category, err, category.String())
		}
	}
	if err := CategoryStorage("unknown").Validate(); !errors.Is(err, ErrInvalidCategory) {
		t.Fatalf("invalid category error = %v, want ErrInvalidCategory", err)
	}
}

func TestResolve(t *testing.T) {
	data := []byte("content with a stable hash")
	wantSum := sha256.Sum256(data)
	wantHash := hex.EncodeToString(wantSum[:])

	got, err := Resolve(data, UploadOptions{Category: CategoryPost, FileName: "photo.custom", MimeType: "image/png", MaxSize: int64(len(data))})
	if err != nil {
		t.Fatal(err)
	}
	if got.Hash != wantHash || got.Key != buildKey(wantHash, ".custom") || got.MimeType != "image/png" {
		t.Fatalf("Resolve() = %+v", got)
	}

	got, err = Resolve(data, UploadOptions{Category: CategoryPost, MimeType: "video/mp4"})
	if err != nil || !strings.HasSuffix(got.Key, ".mp4") {
		t.Fatalf("Resolve() inferred extension: result=%+v error=%v", got, err)
	}

	if _, err := Resolve(data, UploadOptions{Category: "bad", MimeType: "image/png"}); !errors.Is(err, ErrInvalidCategory) {
		t.Errorf("invalid category error = %v", err)
	}
	if _, err := Resolve(data, UploadOptions{Category: CategoryPost, MimeType: "image/png", MaxSize: int64(len(data) - 1)}); !errors.Is(err, ErrFileTooLarge) {
		t.Errorf("oversize error = %v", err)
	}
	if _, err := Resolve(data, UploadOptions{Category: CategoryPost, MimeType: "text/plain"}); !errors.Is(err, ErrInvalidMimeType) {
		t.Errorf("invalid MIME error = %v", err)
	}
	if _, err := Resolve(data, UploadOptions{Category: CategoryPost}); !errors.Is(err, ErrInvalidMimeType) {
		t.Errorf("unknown detected MIME error = %v", err)
	}
}

func TestMimeHelpersAndObjectKeys(t *testing.T) {
	for mimeType, imageType := range map[string]bool{
		"image/jpeg": true, "image/png": true, "image/gif": true, "image/webp": true,
		"video/mp4": false, "video/webm": false, "text/plain": false,
	} {
		if got := isValidMimeType(mimeType); got != (mimeType != "text/plain") {
			t.Errorf("isValidMimeType(%q) = %v", mimeType, got)
		}
		if got := isImage(mimeType); got != imageType {
			t.Errorf("isImage(%q) = %v, want %v", mimeType, got, imageType)
		}
	}
	if got := buildKey(strings.Repeat("a", 64), ".png"); got != "v1/aa/aa/"+strings.Repeat("a", 64)+".png" {
		t.Fatalf("buildKey() = %q", got)
	}
	if !isNotFound(minio.ErrorResponse{StatusCode: http.StatusNotFound}) || !isNotFound(minio.ErrorResponse{Code: "NoSuchKey"}) || !isNotFound(minio.ErrorResponse{Code: "NoSuchBucket"}) {
		t.Fatal("expected S3 not-found response to be recognized")
	}
	if isNotFound(errors.New("connection refused")) {
		t.Fatal("network errors must not be treated as not-found")
	}
}

func TestProcessor(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	img.Set(0, 0, color.NRGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	processor := NewProcessor(zap.NewNop())

	if width, height := processor.GetDimensionsFast(data); width != 3 || height != 2 {
		t.Fatalf("dimensions = %dx%d, want 3x2", width, height)
	}
	if width, height := processor.GetDimensionsFast([]byte("not an image")); width != 0 || height != 0 {
		t.Fatalf("invalid image dimensions = %dx%d", width, height)
	}
	if got := DetectMimeType(data); got != "image/png" {
		t.Fatalf("DetectMimeType(PNG) = %q", got)
	}
	for _, input := range [][]byte{nil, []byte("short"), []byte("not an image long enough")} {
		if got := DetectMimeType(input); got != "application/octet-stream" {
			t.Errorf("DetectMimeType(%q) = %q", input, got)
		}
	}
	for mimeType, want := range map[string]string{
		"image/jpeg": ".jpg", "image/png": ".png", "image/gif": ".gif",
		"image/webp": ".webp", "video/mp4": ".mp4", "video/webm": ".webm", "unknown": ".bin",
	} {
		if got := GetExtensionByMimeType(mimeType); got != want {
			t.Errorf("GetExtensionByMimeType(%q) = %q, want %q", mimeType, got, want)
		}
	}

	optimized, err := processor.Optimize(data, "image/png")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := image.Decode(bytes.NewReader(optimized)); err != nil {
		t.Fatalf("Optimize returned invalid image: %v", err)
	}
	if got, err := processor.Optimize([]byte("invalid"), "image/jpeg"); err == nil || got != nil {
		t.Fatalf("Optimize invalid input = (%v, %v), want error", got, err)
	}
	unknown, err := processor.Optimize(data, "image/gif")
	if err != nil || !bytes.Equal(unknown, data) {
		t.Fatalf("unsupported Optimize = (%v, %v), want original bytes", unknown, err)
	}
}

func TestNewS3StorageBucketChecks(t *testing.T) {
	for _, tt := range []struct {
		name    string
		status  int
		body    string
		wantErr string
	}{
		{name: "bucket exists", status: http.StatusOK, body: `<LocationConstraint>us-east-1</LocationConstraint>`},
		{name: "missing bucket", status: http.StatusNotFound, body: `<Error><Code>NoSuchBucket</Code><Message>missing</Message><BucketName>test-bucket</BucketName></Error>`, wantErr: `bucket "test-bucket" does not exist`},
		{name: "server error", status: http.StatusInternalServerError, body: `<Error><Code>InternalError</Code><Message>failed</Message></Error>`, wantErr: `failed to check bucket "test-bucket"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/test-bucket/" {
					t.Errorf("unexpected bucket request: %s %s", r.Method, r.URL)
				}
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.body)
			}))
			defer server.Close()
			u, err := url.Parse(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			storage, err := NewS3Storage(StorageConfig{Endpoint: u.Host, Bucket: "test-bucket", BaseURL: "https://cdn.test"}, zap.NewNop())
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("NewS3Storage error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := storage.GetURL("key"); got != "https://cdn.test/key" {
				t.Fatalf("GetURL() = %q", got)
			}
		})
	}
}

func TestGetURL(t *testing.T) {
	storage := &S3Storage{baseURL: "https://cdn.example.test"}
	if got := storage.GetURL("v1/aa/bb/file.png"); got != "https://cdn.example.test/v1/aa/bb/file.png" {
		t.Fatalf("GetURL() = %q", got)
	}
}

func TestDetectMimeTypeSignatures(t *testing.T) {
	cases := []struct{ input, want string }{
		{string([]byte{0xff, 0xd8, 0xff}) + strings.Repeat("x", 9), "image/jpeg"},
		{string([]byte{0x89, 0x50, 0x4e, 0x47}) + strings.Repeat("x", 8), "image/png"},
		{"GIF89a" + strings.Repeat("x", 6), "image/gif"},
		{"12345678WEBP", "image/webp"},
	}
	for _, tt := range cases {
		if got := DetectMimeType([]byte(tt.input)); got != tt.want {
			t.Errorf("DetectMimeType(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

package validator

import (
	"bytes"
	"image"
	"image/png"
	"strings"
	"testing"

	"github.com/PinLightTeam/pnl-pkg/errors"
)

func pngBytes(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func validationError(t *testing.T, err error) errors.ValidationError {
	t.Helper()
	got, ok := err.(PhotoValidationError)
	if !ok {
		t.Fatalf("error type = %T, want PhotoValidationError", err)
	}
	return got.ToValidationError()
}

func TestPhotoValidatorDefaultsAndConfig(t *testing.T) {
	v := NewPhotoValidator()
	if v.GetMaxFileSize() != DefaultMaxFileSize || v.GetMaxPhotosCount() != DefaultMaxFilePerUpload {
		t.Fatalf("unexpected defaults: max size=%d max count=%d", v.GetMaxFileSize(), v.GetMaxPhotosCount())
	}
	if err := v.ValidatePhotos([]PhotoInput{{Data: pngBytes(t)}}); err != nil {
		t.Fatalf("valid default PNG: %v", err)
	}

	configured := NewPhotoValidatorWithConfig(&Config{
		MaxFileSize: 8, MaxFileCount: 2, AllowedMimeTypes: []string{"image/png"},
	})
	if configured.GetMaxFileSize() != 8 || configured.GetMaxPhotosCount() != 2 || len(configured.GetAllowedMimeTypes()) != 1 {
		t.Fatalf("config not applied: max size=%d count=%d types=%v", configured.GetMaxFileSize(), configured.GetMaxPhotosCount(), configured.GetAllowedMimeTypes())
	}

	partial := NewPhotoValidatorWithConfig(&Config{MaxFileSize: -1, MaxFileCount: 0})
	if partial.GetMaxFileSize() != DefaultMaxFileSize || partial.GetMaxPhotosCount() != DefaultMaxFilePerUpload || len(partial.GetAllowedMimeTypes()) != len(DefaultAllowedMimeTypes) {
		t.Fatal("non-positive config should preserve defaults")
	}
}

func TestValidatePhotosBoundariesAndErrors(t *testing.T) {
	data := pngBytes(t)
	v := NewPhotoValidatorWithConfig(&Config{MaxFileSize: int64(len(data)), MaxFileCount: 2, AllowedMimeTypes: []string{"image/png"}})
	if err := v.ValidatePhotos(nil); err != nil {
		t.Fatalf("empty photo list: %v", err)
	}
	if err := v.ValidatePhotos([]PhotoInput{{Data: data}, {Data: data}}); err != nil {
		t.Fatalf("valid list at count/size limit: %v", err)
	}

	tooMany := validationError(t, v.ValidatePhotos([]PhotoInput{{Data: data}, {Data: data}, {Data: data}}))
	if tooMany.Loc[1] != "photos" || tooMany.ErrType != "value_error.list.max_items" || tooMany.Input != 3 {
		t.Errorf("count error = %+v", tooMany)
	}

	oversizeValidator := NewPhotoValidatorWithConfig(&Config{MaxFileSize: int64(len(data) - 1), AllowedMimeTypes: []string{"image/png"}})
	tooLarge := validationError(t, oversizeValidator.ValidateSinglePhoto(PhotoInput{Data: data}))
	if tooLarge.Loc[1] != "photos[0]" || tooLarge.ErrType != "value_error.file.too_large" || tooLarge.Input != int64(len(data)) {
		t.Errorf("size error = %+v", tooLarge)
	}

	wrongType := validationError(t, v.ValidateSinglePhoto(PhotoInput{Data: []byte("plain text"), FileName: "ok.png"}))
	if wrongType.ErrType != "value_error.mime_type" || wrongType.Loc[1] != "photos[0]" || !strings.Contains(wrongType.Msg, "text/plain") {
		t.Errorf("MIME error = %+v", wrongType)
	}

	wrapped := PhotoValidationError{ValidationError: tooLarge}
	if wrapped.Error() != tooLarge.Msg || wrapped.ToValidationError().ErrType != tooLarge.ErrType {
		t.Fatal("PhotoValidationError does not expose wrapped validation error")
	}
}

func TestNewPhotoValidatorWithConfigNil(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("nil config is expected to panic based on constructor contract")
		}
	}()
	NewPhotoValidatorWithConfig(nil)
}

func TestAllowedMimeTypes(t *testing.T) {
	v := NewPhotoValidatorWithConfig(&Config{AllowedMimeTypes: []string{"image/custom"}})
	if err := v.ValidateSinglePhoto(PhotoInput{Data: pngBytes(t)}); err == nil {
		t.Fatal("configured MIME allowlist should reject PNG when not listed")
	}
}

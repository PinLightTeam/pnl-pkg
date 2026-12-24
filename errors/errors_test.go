package errors

import (
	"encoding/json"
	stderrors "errors"
	"fmt"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestValidationConstructors(t *testing.T) {
	for _, tc := range []struct {
		name      string
		got, want ValidationError
	}{
		{"general", New(Location{"x", 1}, "message", "type", 42), ValidationError{Location{"x", 1}, "message", "type", 42}},
		{"field", NewFieldError("name", "bad", "type", "v"), ValidationError{Location{"body", "name"}, "bad", "type", "v"}},
		{"query", NewQueryError("page", "bad", "type", 0), ValidationError{Location{"query", "page"}, "bad", "type", 0}},
		{"path", NewPathError("id", "bad", "type", 1), ValidationError{Location{"path", "id"}, "bad", "type", 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !reflect.DeepEqual(tc.got, tc.want) {
				t.Fatalf("%+v", tc.got)
			}
			if !reflect.DeepEqual(Response(tc.got).Detail, []ValidationError{tc.want}) {
				t.Fatal("response lost details")
			}
		})
	}
}
func TestDomainErrors(t *testing.T) {
	cause := stderrors.New("failure")
	for _, tc := range []struct {
		name       string
		err        DomainError
		status     int
		msg        string
		validation []ValidationError
	}{
		{"field", NewFieldValidationError("f", "bad", "custom", 12), 422, "validation error: f - bad", []ValidationError{NewFieldError("f", "bad", "custom", 12)}},
		{"required", NewRequiredError("f"), 422, "validation error: f - field is required", []ValidationError{NewFieldError("f", "field is required", "value_error.missing", nil)}},
		{"long", NewTooLongError("f", 3, "abcd"), 422, "validation error: f - must not exceed 3 characters", []ValidationError{NewFieldError("f", "must not exceed 3 characters", "value_error.any_str.max_length", "abcd")}},
		{"format", NewInvalidFormatError("f", "uuid", 7), 422, "validation error: f - must be in uuid format", []ValidationError{NewFieldError("f", "must be in uuid format", "value_error.str.regex", 7)}},
		{"mime", NewInvalidMimeTypeError("f", []string{"image/png"}, "text/plain"), 422, "validation error: f - must be one of: [image/png]", []ValidationError{NewFieldError("f", "must be one of: [image/png]", "value_error.mime_type", "text/plain")}},
		{"image", NewInvalidImageError("f"), 422, "validation error: f - file is not a valid image", []ValidationError{NewFieldError("f", "file is not a valid image", "value_error.image", nil)}},
		{"not found", NewNotFoundError("user", "user_id", 2), 404, "user not found: 2", []ValidationError{NewFieldError("user_id", "user not found", "value_error.not_found", 2)}},
		{"by id", NewNotFoundErrorByID("user", 2), 404, "user not found: 2", []ValidationError{NewFieldError("id", "user not found", "value_error.not_found", 2)}},
		{"default id", NewNotFoundError("user", "", 2), 404, "user not found: 2", []ValidationError{NewFieldError("id", "user not found", "value_error.not_found", 2)}},
		{"exists", NewAlreadyExistsError("email", "a"), 409, "email already exists", []ValidationError{NewFieldError("email", "email already exists", "value_error.conflict", "a")}},
		{"conflict", NewConflictError("f", "conflict", 1), 409, "conflict", []ValidationError{NewFieldError("f", "conflict", "value_error.conflict", 1)}},
		{"forbidden", NewForbiddenError("denied"), 403, "denied", nil},
		{"unavailable", NewServiceUnavailableError("db", cause), 503, "db unavailable: failure", nil},
		{"unavailable no cause", NewServiceUnavailableError("db", nil), 503, "db unavailable", nil},
		{"internal", NewInternalError("broken", cause), 500, "broken: failure", nil},
		{"wrapped", WrapInternalError("wrapped", cause), 500, "wrapped: failure", nil},
		{"internal no cause", NewInternalError("broken", nil), 500, "broken", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.err.HTTPStatus() != tc.status || tc.err.Error() != tc.msg || !reflect.DeepEqual(tc.err.ToValidation(), tc.validation) {
				t.Fatalf("status=%d msg=%q validation=%+v", tc.err.HTTPStatus(), tc.err.Error(), tc.err.ToValidation())
			}
		})
	}
	for _, err := range []error{NewInternalError("x", cause), WrapInternalError("x", cause), NewServiceUnavailableError("db", cause)} {
		if !stderrors.Is(err, cause) {
			t.Errorf("lost cause: %v", err)
		}
	}
	for _, err := range []error{NewInternalError("x", nil), NewServiceUnavailableError("db", nil)} {
		if stderrors.Unwrap(err) != nil {
			t.Errorf("unexpected cause: %v", err)
		}
	}
	a, b := NewRequiredError("a"), NewTooLongError("b", 1, "bb")
	multi := NewMultipleErrors(a, b)
	want := append(a.ToValidation(), b.ToValidation()...)
	if multi.HTTPStatus() != 422 || multi.Error() != "multiple validation domainerrors: 2" || !reflect.DeepEqual(multi.ToValidation(), want) {
		t.Fatal(multi)
	}
	if got := NewMultipleErrors().ToValidation(); len(got) != 0 {
		t.Fatal(got)
	}
}
func TestMapperAndAbort(t *testing.T) {
	known := stderrors.New("known")
	detail := NewFieldError("name", "invalid", "custom", "v")
	mapper := NewDomainErrorMapper()
	if mapper.Register(known, detail) != mapper {
		t.Fatal("Register must be chainable")
	}
	for _, tc := range []struct {
		name   string
		err    error
		status int
	}{{"direct", known, 422}, {"wrapped", fmt.Errorf("context: %w", known), 422}, {"unknown", stderrors.New("private details"), 500}} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			mapper.MapAndAbort(c, tc.err)
			if !c.IsAborted() || w.Code != tc.status {
				t.Fatalf("aborted=%v status=%d", c.IsAborted(), w.Code)
			}
			if tc.status == 422 {
				var got ErrorResponse
				if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got.Detail, []ValidationError{detail}) {
					t.Fatal(got)
				}
			} else if strings.Contains(w.Body.String(), "private details") {
				t.Fatal("internal details leaked")
			}
		})
	}
}
func TestBindingErrors(t *testing.T) {
	type payload struct {
		Required string `json:"required" binding:"required"`
		Email    string `json:"email" binding:"email"`
		Min      string `json:"min" binding:"min=3"`
		Max      string `json:"max" binding:"max=2"`
		Choice   string `json:"choice" binding:"oneof=a b"`
		Excluded string `json:"excluded" binding:"excludes=bad"`
	}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/", strings.NewReader(`{"email":"bad","min":"x","max":"long","choice":"c","excluded":"bad"}`))
	var p payload
	err := c.ShouldBindJSON(&p)
	if err == nil {
		t.Fatal("expected binding errors")
	}
	got := FromBindingError(err)
	want := []ValidationError{
		{Location{"body", "Required"}, "field required", "value_error.missing", ""},
		{Location{"body", "Email"}, "value is not a valid email address", "value_error.email", "bad"},
		{Location{"body", "Min"}, "ensure this value is greater than or equal to 3", "value_error.any_str.min_length", "x"},
		{Location{"body", "Max"}, "ensure this value is less than or equal to 2", "value_error.any_str.max_length", "long"},
		{Location{"body", "Choice"}, "invalid value", "value_error.const", "c"},
		{Location{"body", "Excluded"}, "invalid value", "value_error.excludes", "bad"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	w := httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	AbortWithBindingError(c, err)
	if w.Code != 422 || !c.IsAborted() {
		t.Fatalf("%d", w.Code)
	}
	got = FromBindingError(stderrors.New("invalid JSON"))
	want = []ValidationError{{Location{"body"}, "invalid JSON", "value_error.jsonencode", ""}}
	if !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
}

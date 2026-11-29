package products

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestServeDishPhotoServesSVGWithStandardContentType(t *testing.T) {
	uploadDir := t.TempDir()
	data := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><path d="M0 0"/></svg>`)
	if err := os.WriteFile(filepath.Join(uploadDir, "site-logo.svg"), data, 0o644); err != nil {
		t.Fatalf("write SVG: %v", err)
	}

	handler := &Handler{UploadDir: uploadDir}
	request := httptest.NewRequest(http.MethodGet, "/media/dishes/site-logo.svg", nil)
	request.SetPathValue("filename", "site-logo.svg")
	recorder := httptest.NewRecorder()

	handler.ServeDishPhoto(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	if got := recorder.Header().Get("Content-Type"); got != "image/svg+xml" {
		t.Fatalf("Content-Type = %q, want image/svg+xml", got)
	}
	if got := recorder.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
	}
}

package settings

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func uploadLogoRequestWithType(t *testing.T, filename, contentType string, data []byte) *http.Request {
	t.Helper()
	return uploadSiteImageRequestWithType(
		t,
		"logo",
		"/api/admin/settings/logo",
		filename,
		contentType,
		data,
	)
}

func uploadSiteImageRequestWithType(t *testing.T, field, path, filename, contentType string, data []byte) *http.Request {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	header := textproto.MIMEHeader{}
	header.Set(
		"Content-Disposition",
		fmt.Sprintf(`form-data; name=%q; filename=%q`, field, filename),
	)
	if contentType != "" {
		header.Set("Content-Type", contentType)
	}
	part, err := writer.CreatePart(header)
	if err != nil {
		t.Fatalf("create form part: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	request := httptest.NewRequest(http.MethodPost, path, &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return request
}

func decodeSettings(t *testing.T, recorder *httptest.ResponseRecorder) SiteSettings {
	t.Helper()
	var value SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&value); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return value
}

func TestLogoSVGUploadReplaceAndDelete(t *testing.T) {
	service := newTestService(t)
	uploadDir := t.TempDir()
	handler := &Handler{Service: service, UploadDir: uploadDir}

	// A normal SVG logo is accepted, sanitized and stored with the .svg
	// extension. The visibility switch remains off until the admin enables it.
	recorder := httptest.NewRecorder()
	handler.UploadLogo(recorder, uploadLogoRequestWithType(
		t,
		"logo.svg",
		"image/svg+xml",
		[]byte(validLogoSVG),
	))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("SVG upload status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	uploaded := decodeSettings(t, recorder)
	if !strings.HasPrefix(uploaded.LogoURL, LogoURLPrefix) ||
		!strings.HasSuffix(uploaded.LogoURL, ".svg") ||
		uploaded.ShowLogo {
		t.Fatalf("uploaded SVG settings = %+v", uploaded)
	}

	firstPath := filepath.Join(uploadDir, strings.TrimPrefix(uploaded.LogoURL, LogoURLPrefix))
	stored, err := os.ReadFile(firstPath)
	if err != nil {
		t.Fatalf("read stored SVG: %v", err)
	}
	if !bytes.Contains(stored, []byte("<path")) ||
		!bytes.Contains(stored, []byte(`fill="url(#warm)"`)) {
		t.Fatalf("stored SVG lost vector artwork: %s", stored)
	}
	if bytes.Contains(stored, []byte("<script")) ||
		bytes.Contains(stored, []byte("onload=")) ||
		bytes.Contains(stored, []byte("<!DOCTYPE")) {
		t.Fatalf("stored SVG was not sanitized: %s", stored)
	}

	// The public settings endpoint returns the SVG URL after a reload.
	recorder = httptest.NewRecorder()
	handler.Update(recorder, httptest.NewRequest(
		http.MethodPut,
		"/api/admin/settings",
		strings.NewReader(`{"show_logo":true}`),
	))
	if recorder.Code != http.StatusOK {
		t.Fatalf("enable SVG logo status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	recorder = httptest.NewRecorder()
	handler.GetPublic(recorder, httptest.NewRequest(http.MethodGet, "/api/settings", nil))
	public := decodeSettings(t, recorder)
	if public.LogoURL != uploaded.LogoURL || !public.ShowLogo {
		t.Fatalf("public logo after reload = %+v", public)
	}

	// Replacing SVG with PNG keeps the switch and removes the SVG file.
	recorder = httptest.NewRecorder()
	handler.UploadLogo(recorder, uploadLogoRequest(t, "logo.png", testImage(t, testTransparentPNG)))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("PNG replacement status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	pngSettings := decodeSettings(t, recorder)
	if !strings.HasSuffix(pngSettings.LogoURL, ".png") || !pngSettings.ShowLogo {
		t.Fatalf("PNG replacement settings = %+v", pngSettings)
	}
	if _, err := os.Stat(firstPath); !os.IsNotExist(err) {
		t.Fatalf("old SVG file was not removed")
	}
	pngPath := filepath.Join(uploadDir, strings.TrimPrefix(pngSettings.LogoURL, LogoURLPrefix))
	if _, err := os.Stat(pngPath); err != nil {
		t.Fatalf("replacement PNG is missing: %v", err)
	}

	// Replacing PNG with SVG works in the other direction too.
	recorder = httptest.NewRecorder()
	handler.UploadLogo(recorder, uploadLogoRequestWithType(
		t,
		"logo.SVG",
		"image/svg+xml",
		[]byte(validLogoSVG),
	))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("SVG replacement status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	svgSettings := decodeSettings(t, recorder)
	if !strings.HasSuffix(svgSettings.LogoURL, ".svg") || !svgSettings.ShowLogo {
		t.Fatalf("SVG replacement settings = %+v", svgSettings)
	}
	if _, err := os.Stat(pngPath); !os.IsNotExist(err) {
		t.Fatalf("old PNG file was not removed")
	}
	svgPath := filepath.Join(uploadDir, strings.TrimPrefix(svgSettings.LogoURL, LogoURLPrefix))
	if _, err := os.Stat(svgPath); err != nil {
		t.Fatalf("replacement SVG is missing: %v", err)
	}

	// Deleting the logo removes the file and clears the switch.
	recorder = httptest.NewRecorder()
	handler.DeleteLogo(recorder, httptest.NewRequest(http.MethodDelete, "/api/admin/settings/logo", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("delete SVG logo status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	removed := decodeSettings(t, recorder)
	if removed.LogoURL != "" || removed.ShowLogo {
		t.Fatalf("deleted SVG settings = %+v", removed)
	}
	entries, err := os.ReadDir(uploadDir)
	if err != nil {
		t.Fatalf("read upload dir: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("SVG files were not deleted: %#v", entries)
	}
}

func TestLogoSVGRejectsUnsafeOrMismatchedUploads(t *testing.T) {
	service := newTestService(t)
	uploadDir := t.TempDir()
	handler := &Handler{Service: service, UploadDir: uploadDir}

	tests := []struct {
		name        string
		filename    string
		contentType string
		data        []byte
		wantStatus  int
		wantMessage string
	}{
		{
			name:        "script",
			filename:    "logo.svg",
			contentType: "image/svg+xml",
			data:        []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "SVG отклонён",
		},
		{
			name:        "onload",
			filename:    "logo.svg",
			contentType: "image/svg+xml",
			data:        []byte(`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>`),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "обработчики событий",
		},
		{
			name:        "onerror",
			filename:    "logo.svg",
			contentType: "image/svg+xml",
			data:        []byte(`<svg xmlns="http://www.w3.org/2000/svg"><rect onerror="alert(1)"/></svg>`),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "обработчики событий",
		},
		{
			name:        "foreignObject with external resource",
			filename:    "logo.svg",
			contentType: "image/svg+xml",
			data:        []byte(`<svg xmlns="http://www.w3.org/2000/svg"><foreignObject><img xmlns="http://www.w3.org/1999/xhtml" src="https://evil.example/x.png"/></foreignObject></svg>`),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "foreignObject",
		},
		{
			name:        "external URL",
			filename:    "logo.svg",
			contentType: "image/svg+xml",
			data:        []byte(`<svg xmlns="http://www.w3.org/2000/svg"><rect fill="url(https://evil.example/paint)"/></svg>`),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "внешние ссылки",
		},
		{
			name:        "DOCTYPE and external entity",
			filename:    "logo.svg",
			contentType: "image/svg+xml",
			data:        []byte(`<!DOCTYPE svg [<!ENTITY xxe SYSTEM "file:///etc/passwd">]><svg xmlns="http://www.w3.org/2000/svg">&xxe;</svg>`),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "DOCTYPE",
		},
		{
			name:        "MIME mismatch",
			filename:    "logo.svg",
			contentType: "image/png",
			data:        []byte(validLogoSVG),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "MIME-тип",
		},
		{
			name:        "SVG extension with raster content",
			filename:    "logo.svg",
			contentType: "image/svg+xml",
			data:        testImage(t, testTransparentPNG),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "SVG отклонён",
		},
		{
			name:        "SVG content under raster extension",
			filename:    "logo.png",
			contentType: "image/svg+xml",
			data:        []byte(validLogoSVG),
			wantStatus:  http.StatusUnsupportedMediaType,
			wantMessage: "PNG",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			handler.UploadLogo(recorder, uploadLogoRequestWithType(
				t,
				test.filename,
				test.contentType,
				test.data,
			))
			if recorder.Code != test.wantStatus {
				t.Fatalf(
					"status = %d, want %d, body: %s",
					recorder.Code,
					test.wantStatus,
					recorder.Body.String(),
				)
			}
			if !strings.Contains(recorder.Body.String(), test.wantMessage) {
				t.Fatalf(
					"error %q does not contain %q",
					recorder.Body.String(),
					test.wantMessage,
				)
			}
			if value, err := service.Get(); err != nil {
				t.Fatalf("read settings: %v", err)
			} else if value.LogoURL != "" || value.ShowLogo {
				t.Fatalf("rejected upload changed settings: %+v", value)
			}
		})
	}

	entries, err := os.ReadDir(uploadDir)
	if err != nil {
		t.Fatalf("read upload dir: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("rejected SVG files were stored: %#v", entries)
	}
}

func TestHeroPhotoStillRejectsSVG(t *testing.T) {
	service := newTestService(t)
	uploadDir := t.TempDir()
	handler := &Handler{Service: service, UploadDir: uploadDir}

	recorder := httptest.NewRecorder()
	handler.UploadHeroPhoto(recorder, uploadSiteImageRequestWithType(
		t,
		"hero_photo",
		"/api/admin/settings/hero-photo",
		"hero.svg",
		"image/svg+xml",
		[]byte(validLogoSVG),
	))
	if recorder.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("hero SVG status = %d, want 415, body: %s", recorder.Code, recorder.Body.String())
	}

	value, err := service.Get()
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	if value.HeroPhotoURL != "" {
		t.Fatalf("hero SVG was stored: %+v", value)
	}
	entries, err := os.ReadDir(uploadDir)
	if err != nil {
		t.Fatalf("read upload dir: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("hero SVG file was stored: %#v", entries)
	}
}

package settings

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Small real images: transparent PNG, JPEG and WebP. Embedding them keeps the
// upload tests independent of image processing tools on the build machine.
const (
	testTransparentPNG = "iVBORw0KGgoAAAANSUhEUgAAAAgAAAAICAYAAADED76LAAAAD0lEQVR4nGNgGAUMDAwMAAEIAAGRKR9tAAAAAElFTkSuQmCC"
	testJPEG           = "/9j/4AAQSkZJRgABAQAAAQABAAD/2wBDAAgGBgcGBQgHBwcJCQgKDBQNDAsLDBkSEw8UHRofHh0aHBwgJC4nICIsIxwcKDcpLDAxNDQ0Hyc5PTgyPC4zNDL/2wBDAQkJCQwLDBgNDRgyIRwhMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjL/wAARCAAIAAgDASIAAhEBAxEB/8QAHwAAAQUBAQEBAQEAAAAAAAAAAAECAwQFBgcICQoL/8QAtRAAAgEDAwIEAwUFBAQAAAF9AQIDAAQRBRIhMUEGE1FhByJxFDKBkaEII0KxwRVS0fAkM2JyggkKFhcYGRolJicoKSo0NTY3ODk6Q0RFRkdISUpTVFVWV1hZWmNkZWZnaGlqc3R1dnd4eXqDhIWGh4iJipKTlJWWl5iZmqKjpKWmp6ipqrKztLW2t7i5usLDxMXGx8jJytLT1NXW19jZ2uHi4+Tl5ufo6erx8vP09fb3+Pn6/8QAHwEAAwEBAQEBAQEBAQAAAAAAAAECAwQFBgcICQoL/8QAtREAAgECBAQDBAcFBAQAAQJ3AAECAxEEBSExBhJBUQdhcRMiMoEIFEKRobHBCSMzUvAVYnLRChYkNOEl8RcYGRomJygpKjU2Nzg5OkNERUZHSElKU1RVVldYWVpjZGVmZ2hpanN0dXZ3eHl6goOEhYaHiImKkpOUlZaXmJmaoqOkpaanqKmqsrO0tba3uLm6wsPExcbHyMnK0tPU1dbX2Nna4uPk5ebn6Onq8vP09fb3+Pn6/9oADAMBAAIRAxEAPwD3+iiigD//2Q=="
	testWebP           = "UklGRkgAAABXRUJQVlA4WAoAAAAQAAAABwAABwAAQUxQSAkAAAABBxAREYiI/gcAVlA4IBgAAAAwAQCdASoIAAgAAUAmJaQAA3AA/v02aAA="
)

func testImage(t *testing.T, encoded string) []byte {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatalf("decode test image: %v", err)
	}
	return data
}

func uploadLogoRequest(t *testing.T, filename string, data []byte) *http.Request {
	t.Helper()
	return uploadSiteImageRequest(t, "logo", "/api/admin/settings/logo", filename, data)
}

func uploadHeroPhotoRequest(t *testing.T, filename string, data []byte) *http.Request {
	t.Helper()
	return uploadSiteImageRequest(t, "hero_photo", "/api/admin/settings/hero-photo", filename, data)
}

func uploadSiteImageRequest(t *testing.T, field, path, filename string, data []byte) *http.Request {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile(field, filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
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

func TestPublicHandlerReturnsStoredSettings(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	recorder := httptest.NewRecorder()
	handler.GetPublic(recorder, httptest.NewRequest(http.MethodGet, "/api/settings", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	if got := recorder.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}

	var value SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&value); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !value.ShowPrices || value.Currency != CurrencyRUB {
		t.Errorf("response = %+v, want defaults", value)
	}
	if value.BrandName != DefaultBrandName {
		t.Errorf("brand name = %q, want default %q", value.BrandName, DefaultBrandName)
	}
}

func TestUpdateHandlerRejectsLegacyMXN(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	for _, currency := range []string{"MXN", "EUR"} {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(
			http.MethodPut,
			"/api/admin/settings",
			strings.NewReader(`{"show_prices":false,"currency":"`+currency+`"}`),
		)
		handler.Update(recorder, request)

		if recorder.Code != http.StatusBadRequest {
			t.Fatalf("currency %s status = %d, want 400", currency, recorder.Code)
		}
	}

	value, err := service.Get()
	if err != nil {
		t.Fatalf("get settings: %v", err)
	}
	if !value.ShowPrices || value.Currency != CurrencyRUB {
		t.Errorf("settings changed by invalid request: %+v", value)
	}
}

func TestUpdateHandlerSavesSettings(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPut,
		"/api/admin/settings",
		strings.NewReader(`{"show_prices":false,"currency":"ARS","brand_name":"Casa Tatiana"}`),
	)
	handler.Update(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", recorder.Code, recorder.Body.String())
	}

	var value SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&value); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if value.ShowPrices || value.Currency != CurrencyARS {
		t.Errorf("response = %+v, want show_prices=false currency=ARS", value)
	}
	if value.BrandName != "Casa Tatiana" {
		t.Errorf("brand name = %q, want %q", value.BrandName, "Casa Tatiana")
	}

	saved, err := service.Get()
	if err != nil {
		t.Fatalf("read saved settings: %v", err)
	}
	if saved.BrandName != "Casa Tatiana" {
		t.Errorf("saved brand name = %q, want %q", saved.BrandName, "Casa Tatiana")
	}
}

func TestLogoUploadReplaceAndDelete(t *testing.T) {
	service := newTestService(t)
	uploadDir := t.TempDir()
	handler := &Handler{Service: service, UploadDir: uploadDir}

	// Transparent PNG is stored byte-for-byte, so alpha is preserved.
	pngData := testImage(t, testTransparentPNG)
	recorder := httptest.NewRecorder()
	handler.UploadLogo(recorder, uploadLogoRequest(t, "logo.png", pngData))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("PNG upload status = %d, body: %s", recorder.Code, recorder.Body.String())
	}

	var uploaded SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&uploaded); err != nil {
		t.Fatalf("decode upload response: %v", err)
	}
	if !strings.HasPrefix(uploaded.LogoURL, LogoURLPrefix) || uploaded.ShowLogo {
		t.Fatalf("uploaded settings = %+v, want stored and disabled logo", uploaded)
	}
	firstName := strings.TrimPrefix(uploaded.LogoURL, LogoURLPrefix)
	firstPath := filepath.Join(uploadDir, firstName)
	saved, err := os.ReadFile(firstPath)
	if err != nil {
		t.Fatalf("read stored logo: %v", err)
	}
	if !bytes.Equal(saved, pngData) {
		t.Fatal("stored PNG differs from the uploaded bytes")
	}

	// Enabling is allowed only while the referenced file exists.
	recorder = httptest.NewRecorder()
	handler.Update(recorder, httptest.NewRequest(
		http.MethodPut,
		"/api/admin/settings",
		strings.NewReader(`{"show_logo":true}`),
	))
	if recorder.Code != http.StatusOK {
		t.Fatalf("enable logo status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	var enabled SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&enabled); err != nil {
		t.Fatalf("decode enable response: %v", err)
	}
	if !enabled.ShowLogo {
		t.Fatalf("logo was not enabled: %+v", enabled)
	}

	// Replacing uses a new file name, keeps the switch and removes the old file.
	recorder = httptest.NewRecorder()
	handler.UploadLogo(recorder, uploadLogoRequest(t, "logo.jpg", testImage(t, testJPEG)))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("JPEG upload status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	var replaced SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&replaced); err != nil {
		t.Fatalf("decode replace response: %v", err)
	}
	if replaced.LogoURL == uploaded.LogoURL || !replaced.ShowLogo {
		t.Fatalf("replaced settings = %+v", replaced)
	}
	if _, err := os.Stat(firstPath); !os.IsNotExist(err) {
		t.Fatalf("previous logo file was not removed")
	}
	if _, err := os.Stat(filepath.Join(uploadDir, strings.TrimPrefix(replaced.LogoURL, LogoURLPrefix))); err != nil {
		t.Fatalf("replacement logo file is missing: %v", err)
	}

	// WebP is accepted and still replaces the previous file.
	recorder = httptest.NewRecorder()
	handler.UploadLogo(recorder, uploadLogoRequest(t, "logo.webp", testImage(t, testWebP)))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("WebP upload status = %d, body: %s", recorder.Code, recorder.Body.String())
	}

	recorder = httptest.NewRecorder()
	handler.DeleteLogo(recorder, httptest.NewRequest(http.MethodDelete, "/api/admin/settings/logo", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("delete logo status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	var removed SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&removed); err != nil {
		t.Fatalf("decode delete response: %v", err)
	}
	if removed.LogoURL != "" || removed.ShowLogo {
		t.Fatalf("deleted settings = %+v, want no logo", removed)
	}
	entries, err := os.ReadDir(uploadDir)
	if err != nil {
		t.Fatalf("read upload dir: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("logo files were not deleted: %#v", entries)
	}
}

func TestHeroPhotoUploadReplaceDeleteAndPublicDisplay(t *testing.T) {
	service := newTestService(t)
	uploadDir := t.TempDir()
	handler := &Handler{Service: service, UploadDir: uploadDir}

	firstData := testImage(t, testJPEG)
	recorder := httptest.NewRecorder()
	handler.UploadHeroPhoto(recorder, uploadHeroPhotoRequest(t, "hero.jpg", firstData))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("hero upload status = %d, body: %s", recorder.Code, recorder.Body.String())
	}

	var uploaded SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&uploaded); err != nil {
		t.Fatalf("decode upload response: %v", err)
	}
	if !strings.HasPrefix(uploaded.HeroPhotoURL, LogoURLPrefix) {
		t.Fatalf("uploaded hero photo = %+v, want stored URL", uploaded)
	}
	firstName := strings.TrimPrefix(uploaded.HeroPhotoURL, LogoURLPrefix)
	firstPath := filepath.Join(uploadDir, firstName)
	saved, err := os.ReadFile(firstPath)
	if err != nil {
		t.Fatalf("read stored hero photo: %v", err)
	}
	if !bytes.Equal(saved, firstData) {
		t.Fatal("stored hero photo differs from the uploaded bytes")
	}

	// The public endpoint exposes the uploaded photo to the storefront.
	recorder = httptest.NewRecorder()
	handler.GetPublic(recorder, httptest.NewRequest(http.MethodGet, "/api/settings", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("public settings status = %d", recorder.Code)
	}
	var public SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&public); err != nil {
		t.Fatalf("decode public settings: %v", err)
	}
	if public.HeroPhotoURL != uploaded.HeroPhotoURL {
		t.Fatalf("public hero photo = %q, want %q", public.HeroPhotoURL, uploaded.HeroPhotoURL)
	}

	// Replacing uses a new file name and removes the previous file.
	recorder = httptest.NewRecorder()
	handler.UploadHeroPhoto(recorder, uploadHeroPhotoRequest(t, "hero.png", testImage(t, testTransparentPNG)))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("hero replace status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	var replaced SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&replaced); err != nil {
		t.Fatalf("decode replace response: %v", err)
	}
	if replaced.HeroPhotoURL == uploaded.HeroPhotoURL {
		t.Fatalf("replaced hero photo did not change: %+v", replaced)
	}
	if _, err := os.Stat(firstPath); !os.IsNotExist(err) {
		t.Fatalf("previous hero photo file was not removed")
	}

	// Deleting clears the setting, removes the file and restores the fallback.
	recorder = httptest.NewRecorder()
	handler.DeleteHeroPhoto(recorder, httptest.NewRequest(http.MethodDelete, "/api/admin/settings/hero-photo", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("delete hero photo status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	var removed SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&removed); err != nil {
		t.Fatalf("decode delete response: %v", err)
	}
	if removed.HeroPhotoURL != "" {
		t.Fatalf("deleted settings = %+v, want no hero photo", removed)
	}
	entries, err := os.ReadDir(uploadDir)
	if err != nil {
		t.Fatalf("read upload dir: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("hero photo files were not deleted: %#v", entries)
	}
}

func TestHeroPhotoMissingFileFallsBack(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service, UploadDir: t.TempDir()}

	if _, err := service.SetHeroPhoto(LogoURLPrefix + "missing-hero.jpg"); err != nil {
		t.Fatalf("store stale hero photo: %v", err)
	}

	recorder := httptest.NewRecorder()
	handler.GetPublic(recorder, httptest.NewRequest(http.MethodGet, "/api/settings", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("public settings status = %d", recorder.Code)
	}
	var value SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&value); err != nil {
		t.Fatalf("decode public settings: %v", err)
	}
	if value.HeroPhotoURL != "" {
		t.Fatalf("missing hero photo was exposed: %+v", value)
	}
}

func TestHeroPhotoRejectsNonImageUpload(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service, UploadDir: t.TempDir()}

	recorder := httptest.NewRecorder()
	handler.UploadHeroPhoto(recorder, uploadHeroPhotoRequest(
		t,
		"evil.jpg",
		[]byte("<script>alert(1)</script>"),
	))
	if recorder.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("status = %d, want 415", recorder.Code)
	}
}

func TestLogoCannotBeEnabledWithoutFile(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service, UploadDir: t.TempDir()}

	recorder := httptest.NewRecorder()
	handler.Update(recorder, httptest.NewRequest(
		http.MethodPut,
		"/api/admin/settings",
		strings.NewReader(`{"show_logo":true}`),
	))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", recorder.Code)
	}

	// A database reference whose file has disappeared must not be shown.
	if _, err := service.SetLogo(LogoURLPrefix + "missing.png"); err != nil {
		t.Fatalf("store stale logo: %v", err)
	}
	recorder = httptest.NewRecorder()
	handler.GetPublic(recorder, httptest.NewRequest(http.MethodGet, "/api/settings", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("public settings status = %d", recorder.Code)
	}
	var value SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&value); err != nil {
		t.Fatalf("decode public settings: %v", err)
	}
	if value.LogoURL != "" || value.ShowLogo {
		t.Fatalf("missing logo was exposed: %+v", value)
	}
}

func TestLogoRejectsNonImageUpload(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service, UploadDir: t.TempDir()}

	for name, data := range map[string][]byte{
		"plain text":       []byte("<script>alert(1)</script>"),
		"spoofed PNG head": append([]byte("\x89PNG\r\n\x1a\n"), []byte("<script>alert(1)</script>")...),
		"spoofed WebP":     []byte("RIFF\x10\x00\x00\x00WEBPVP8 <script>"),
	} {
		recorder := httptest.NewRecorder()
		handler.UploadLogo(recorder, uploadLogoRequest(t, "evil.png", data))
		if recorder.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("%s: status = %d, want 415", name, recorder.Code)
		}
	}
}

func TestUpdateHandlerSavesContactsAndPublicHandlerReturnsThem(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPut,
		"/api/admin/settings",
		strings.NewReader(`{"contacts":[{"name":"Instagram","value":"https://instagram.com/example","show_qr":true},{"name":"Телефон","value":"+5491112345678","order_notice":true}]}`),
	)
	handler.Update(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("update status = %d, body = %s", recorder.Code, recorder.Body.String())
	}

	var updated SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&updated); err != nil {
		t.Fatalf("decode update response: %v", err)
	}
	if len(updated.Contacts) != 2 || updated.Contacts[1].Name != "Телефон" {
		t.Fatalf("updated contacts = %#v", updated.Contacts)
	}
	if !updated.Contacts[0].ShowQR || updated.Contacts[1].ShowQR {
		t.Errorf("updated contact QR switches = %#v", updated.Contacts)
	}
	if updated.Contacts[0].OrderNotice || !updated.Contacts[1].OrderNotice {
		t.Errorf("updated contact order notice flags = %#v", updated.Contacts)
	}
	if !updated.ShowPrices || updated.BrandName != DefaultBrandName {
		t.Errorf("other settings changed by contacts update: %+v", updated)
	}

	recorder = httptest.NewRecorder()
	handler.GetPublic(recorder, httptest.NewRequest(http.MethodGet, "/api/settings", nil))

	var public SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&public); err != nil {
		t.Fatalf("decode public settings: %v", err)
	}
	if len(public.Contacts) != 2 ||
		public.Contacts[0].Value != "https://instagram.com/example" ||
		public.Contacts[1].Value != "+5491112345678" {
		t.Fatalf("public contacts = %#v", public.Contacts)
	}
	if !public.Contacts[0].ShowQR || public.Contacts[1].ShowQR {
		t.Errorf("public contact QR switches = %#v", public.Contacts)
	}
	if public.Contacts[0].OrderNotice || !public.Contacts[1].OrderNotice {
		t.Errorf("public contact order notice flags = %#v", public.Contacts)
	}
}

func TestUpdateHandlerRejectsIncompleteContact(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPut,
		"/api/admin/settings",
		strings.NewReader(`{"contacts":[{"name":"Instagram","value":""}]}`),
	)
	handler.Update(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", recorder.Code)
	}

	value, err := service.Get()
	if err != nil {
		t.Fatalf("get settings: %v", err)
	}
	if len(value.Contacts) != 0 {
		t.Errorf("invalid request stored contacts: %#v", value.Contacts)
	}
}

func TestUpdateHandlerSavesCoverageZonesAndPublicHandlerReturnsThem(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPut,
		"/api/admin/settings",
		strings.NewReader(`{"coverage_zones":["palermo","recoleta","palermo"]}`),
	)
	handler.Update(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", recorder.Code, recorder.Body.String())
	}

	var updated SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&updated); err != nil {
		t.Fatalf("decode update response: %v", err)
	}
	if len(updated.CoverageZones) != 2 ||
		updated.CoverageZones[0] != "palermo" ||
		updated.CoverageZones[1] != "recoleta" {
		t.Fatalf("updated coverage zones = %#v", updated.CoverageZones)
	}

	publicRecorder := httptest.NewRecorder()
	handler.GetPublic(publicRecorder, httptest.NewRequest(http.MethodGet, "/api/settings", nil))
	if publicRecorder.Code != http.StatusOK {
		t.Fatalf("public status = %d, want 200", publicRecorder.Code)
	}

	var public SiteSettings
	if err := json.NewDecoder(publicRecorder.Body).Decode(&public); err != nil {
		t.Fatalf("decode public response: %v", err)
	}
	if len(public.CoverageZones) != 2 || public.CoverageZones[0] != "palermo" {
		t.Fatalf("public coverage zones = %#v", public.CoverageZones)
	}
}

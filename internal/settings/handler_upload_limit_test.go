package settings

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLogoUploadSizeLimit(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service, UploadDir: t.TempDir()}

	basePNG := testImage(t, testTransparentPNG)
	pngWithSize := func(size int) []byte {
		data := make([]byte, size)
		copy(data, basePNG)
		return data
	}

	t.Run("20 MiB is accepted", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		handler.UploadLogo(recorder, uploadLogoRequest(t, "logo.png", pngWithSize(maxSiteLogoBytes)))
		if recorder.Code != http.StatusCreated {
			t.Fatalf("status = %d, want 201, body: %s", recorder.Code, recorder.Body.String())
		}
	})

	t.Run("20 MiB plus one byte is rejected", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		handler.UploadLogo(recorder, uploadLogoRequest(t, "logo.png", pngWithSize(maxSiteLogoBytes+1)))
		if recorder.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("status = %d, want 413, body: %s", recorder.Code, recorder.Body.String())
		}
		if !strings.Contains(recorder.Body.String(), "20 МБ") {
			t.Fatalf("error message does not mention the 20 MiB limit: %s", recorder.Body.String())
		}
	})

	t.Run("multipart request over the request limit is rejected", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		handler.UploadLogo(recorder, uploadLogoRequest(t, "logo.png", pngWithSize(maxSiteLogoBytes+(1<<20)+1)))
		if recorder.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("status = %d, want 413, body: %s", recorder.Code, recorder.Body.String())
		}
	})
}

func TestHeroPhotoUploadSizeLimit(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service, UploadDir: t.TempDir()}

	basePNG := testImage(t, testTransparentPNG)
	pngWithSize := func(size int) []byte {
		data := make([]byte, size)
		copy(data, basePNG)
		return data
	}

	t.Run("20 MiB is accepted", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		handler.UploadHeroPhoto(recorder, uploadHeroPhotoRequest(t, "hero.png", pngWithSize(maxSiteLogoBytes)))
		if recorder.Code != http.StatusCreated {
			t.Fatalf("status = %d, want 201, body: %s", recorder.Code, recorder.Body.String())
		}
	})

	t.Run("20 MiB plus one byte is rejected", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		handler.UploadHeroPhoto(recorder, uploadHeroPhotoRequest(t, "hero.png", pngWithSize(maxSiteLogoBytes+1)))
		if recorder.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("status = %d, want 413, body: %s", recorder.Code, recorder.Body.String())
		}
		if !strings.Contains(recorder.Body.String(), "20 МБ") {
			t.Fatalf("error message does not mention the 20 MiB limit: %s", recorder.Body.String())
		}
	})
}

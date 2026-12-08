package settings

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func faviconRequest(asset string) *http.Request {
	request := httptest.NewRequest(http.MethodGet, FaviconAssetPrefix+asset, nil)
	request.SetPathValue("asset", asset)
	return request
}

func TestFaviconWithoutLogoRedirectsToDefault(t *testing.T) {
	handler := &Handler{Service: newTestService(t), UploadDir: t.TempDir()}

	recorder := httptest.NewRecorder()
	handler.ServeFavicon(recorder, faviconRequest("favicon-32.png"))

	if recorder.Code != http.StatusTemporaryRedirect {
		t.Fatalf("status = %d, want 307", recorder.Code)
	}
	if got := recorder.Header().Get("Location"); got != "/favicon-32.png" {
		t.Fatalf("Location = %q, want /favicon-32.png", got)
	}
}

func TestFaviconIsGeneratedFromUploadedLogo(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service, UploadDir: t.TempDir()}

	recorder := httptest.NewRecorder()
	handler.UploadLogo(recorder, uploadLogoRequest(t, "logo.png", testImage(t, testTransparentPNG)))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("upload status = %d, body: %s", recorder.Code, recorder.Body.String())
	}

	recorder = httptest.NewRecorder()
	handler.ServeFavicon(recorder, faviconRequest("favicon-32.png"))
	if recorder.Code != http.StatusOK {
		t.Fatalf("favicon status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	if got := recorder.Header().Get("Content-Type"); got != "image/png" {
		t.Fatalf("Content-Type = %q, want image/png", got)
	}
	if got := recorder.Header().Get("Cache-Control"); got != "no-cache" {
		t.Fatalf("Cache-Control = %q, want no-cache", got)
	}

	favicon, _, err := image.Decode(bytes.NewReader(recorder.Body.Bytes()))
	if err != nil {
		t.Fatalf("decode favicon: %v", err)
	}
	if bounds := favicon.Bounds(); bounds.Dx() != 32 || bounds.Dy() != 32 {
		t.Fatalf("favicon size = %dx%d, want 32x32", bounds.Dx(), bounds.Dy())
	}

	etag := recorder.Header().Get("ETag")
	if etag == "" {
		t.Fatal("favicon response has no ETag")
	}

	request := faviconRequest("favicon-32.png")
	request.Header.Set("If-None-Match", etag)
	recorder = httptest.NewRecorder()
	handler.ServeFavicon(recorder, request)
	if recorder.Code != http.StatusNotModified {
		t.Fatalf("revalidated favicon status = %d, want 304", recorder.Code)
	}

	// A logo is not shown in the header until the administrator enables it,
	// but it is still the current brand image for the favicon.
	value, err := service.Get()
	if err != nil {
		t.Fatalf("get settings: %v", err)
	}
	if value.LogoURL == "" || value.ShowLogo {
		t.Fatalf("settings = %+v, want uploaded logo with show_logo=false", value)
	}
}

func TestFaviconTouchAndPWAArtifactsUseThemeBackground(t *testing.T) {
	handler := &Handler{Service: newTestService(t), UploadDir: t.TempDir()}

	recorder := httptest.NewRecorder()
	handler.UploadLogo(recorder, uploadLogoRequest(t, "logo.png", testImage(t, testTransparentPNG)))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("upload status = %d, body: %s", recorder.Code, recorder.Body.String())
	}

	cases := []struct {
		asset string
		size  int
	}{
		{asset: "apple-touch-icon.png", size: 180},
		{asset: "icon-192.png", size: 192},
		{asset: "icon-512.png", size: 512},
		{asset: "icon-maskable-192.png", size: 192},
		{asset: "icon-maskable-512.png", size: 512},
	}

	for _, testCase := range cases {
		t.Run(testCase.asset, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			handler.ServeFavicon(recorder, faviconRequest(testCase.asset))
			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, body: %s", recorder.Code, recorder.Body.String())
			}

			icon, _, err := image.Decode(bytes.NewReader(recorder.Body.Bytes()))
			if err != nil {
				t.Fatalf("decode icon: %v", err)
			}
			if bounds := icon.Bounds(); bounds.Dx() != testCase.size || bounds.Dy() != testCase.size {
				t.Fatalf("icon size = %dx%d, want %dx%d", bounds.Dx(), bounds.Dy(), testCase.size, testCase.size)
			}
			got := color.NRGBAModel.Convert(icon.At(0, 0)).(color.NRGBA)
			want := color.NRGBAModel.Convert(faviconIconBackground).(color.NRGBA)
			if got != want {
				t.Fatalf("icon corner = %#v, want %#v", got, want)
			}
		})
	}
}

func TestFaviconICOContainsAllExpectedFrames(t *testing.T) {
	handler := &Handler{Service: newTestService(t), UploadDir: t.TempDir()}

	recorder := httptest.NewRecorder()
	handler.UploadLogo(recorder, uploadLogoRequest(t, "logo.png", testImage(t, testTransparentPNG)))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("upload status = %d, body: %s", recorder.Code, recorder.Body.String())
	}

	recorder = httptest.NewRecorder()
	handler.ServeFavicon(recorder, faviconRequest("favicon.ico"))
	if recorder.Code != http.StatusOK {
		t.Fatalf("ICO status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	if got := recorder.Header().Get("Content-Type"); got != "image/x-icon" {
		t.Fatalf("Content-Type = %q, want image/x-icon", got)
	}

	data := recorder.Body.Bytes()
	if len(data) < 6 {
		t.Fatalf("ICO is too short: %d bytes", len(data))
	}
	if binary.LittleEndian.Uint16(data[0:2]) != 0 || binary.LittleEndian.Uint16(data[2:4]) != 1 {
		t.Fatal("ICO has an invalid header")
	}
	count := int(binary.LittleEndian.Uint16(data[4:6]))
	if count != len(faviconICOSizes) {
		t.Fatalf("ICO frame count = %d, want %d", count, len(faviconICOSizes))
	}

	for index, wantSize := range faviconICOSizes {
		entry := data[6+index*16 : 6+(index+1)*16]
		if got := int(entry[0]); got != wantSize {
			t.Fatalf("ICO frame %d width = %d, want %d", index, got, wantSize)
		}
		if got := int(entry[1]); got != wantSize {
			t.Fatalf("ICO frame %d height = %d, want %d", index, got, wantSize)
		}

		size := int(binary.LittleEndian.Uint32(entry[8:12]))
		offset := int(binary.LittleEndian.Uint32(entry[12:16]))
		if offset < 0 || size <= 0 || offset+size > len(data) {
			t.Fatalf("ICO frame %d has invalid bounds", index)
		}
		frame, _, err := image.Decode(bytes.NewReader(data[offset : offset+size]))
		if err != nil {
			t.Fatalf("decode ICO frame %d: %v", index, err)
		}
		if bounds := frame.Bounds(); bounds.Dx() != wantSize || bounds.Dy() != wantSize {
			t.Fatalf("ICO frame %d size = %dx%d, want %dx%d", index, bounds.Dx(), bounds.Dy(), wantSize, wantSize)
		}
	}
}

func TestFaviconCacheIsRemovedWithLogo(t *testing.T) {
	service := newTestService(t)
	uploadDir := t.TempDir()
	handler := &Handler{Service: service, UploadDir: uploadDir}

	recorder := httptest.NewRecorder()
	handler.UploadLogo(recorder, uploadLogoRequest(t, "logo.png", testImage(t, testTransparentPNG)))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("upload status = %d, body: %s", recorder.Code, recorder.Body.String())
	}

	recorder = httptest.NewRecorder()
	handler.ServeFavicon(recorder, faviconRequest("favicon-32.png"))
	if recorder.Code != http.StatusOK {
		t.Fatalf("favicon status = %d, body: %s", recorder.Code, recorder.Body.String())
	}

	matches, err := filepath.Glob(filepath.Join(uploadDir, faviconCacheDirName, "*"+faviconCacheMarker+"*"))
	if err != nil {
		t.Fatalf("list favicon cache: %v", err)
	}
	if len(matches) == 0 {
		t.Fatal("favicon cache was not created")
	}

	recorder = httptest.NewRecorder()
	handler.DeleteLogo(recorder, httptest.NewRequest(http.MethodDelete, "/api/admin/settings/logo", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("delete status = %d, body: %s", recorder.Code, recorder.Body.String())
	}

	entries, err := os.ReadDir(uploadDir)
	if err != nil {
		t.Fatalf("read upload dir: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("logo cache was not deleted: %#v", entries)
	}
}

func TestFaviconAcceptsRasterLogoFormats(t *testing.T) {
	cases := map[string]string{
		"logo.jpg":  testJPEG,
		"logo.webp": testWebP,
	}

	for name, encoded := range cases {
		t.Run(name, func(t *testing.T) {
			handler := &Handler{Service: newTestService(t), UploadDir: t.TempDir()}

			recorder := httptest.NewRecorder()
			handler.UploadLogo(recorder, uploadLogoRequest(t, name, testImage(t, encoded)))
			if recorder.Code != http.StatusCreated {
				t.Fatalf("upload status = %d, body: %s", recorder.Code, recorder.Body.String())
			}

			recorder = httptest.NewRecorder()
			handler.ServeFavicon(recorder, faviconRequest("favicon-32.png"))
			if recorder.Code != http.StatusOK {
				t.Fatalf("favicon status = %d, body: %s", recorder.Code, recorder.Body.String())
			}

			icon, _, err := image.Decode(bytes.NewReader(recorder.Body.Bytes()))
			if err != nil {
				t.Fatalf("decode favicon: %v", err)
			}
			if bounds := icon.Bounds(); bounds.Dx() != 32 || bounds.Dy() != 32 {
				t.Fatalf("favicon size = %dx%d, want 32x32", bounds.Dx(), bounds.Dy())
			}
		})
	}
}

func TestFaviconAcceptsSVGLogo(t *testing.T) {
	if !faviconSVGRasterizerAvailable() {
		t.Skip("neither rsvg-convert nor ffmpeg is installed")
	}

	handler := &Handler{Service: newTestService(t), UploadDir: t.TempDir()}
	logo := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><rect width="100" height="100" fill="#b45a3c"/></svg>`)

	recorder := httptest.NewRecorder()
	handler.UploadLogo(recorder, uploadLogoRequest(t, "logo.svg", logo))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("SVG upload status = %d, body: %s", recorder.Code, recorder.Body.String())
	}

	recorder = httptest.NewRecorder()
	handler.ServeFavicon(recorder, faviconRequest("favicon-32.png"))
	if recorder.Code != http.StatusOK {
		t.Fatalf("SVG favicon status = %d, body: %s", recorder.Code, recorder.Body.String())
	}

	icon, _, err := image.Decode(bytes.NewReader(recorder.Body.Bytes()))
	if err != nil {
		t.Fatalf("decode SVG favicon: %v", err)
	}
	if bounds := icon.Bounds(); bounds.Dx() != 32 || bounds.Dy() != 32 {
		t.Fatalf("SVG favicon size = %dx%d, want 32x32", bounds.Dx(), bounds.Dy())
	}
}

func TestFaviconRejectsUnknownAsset(t *testing.T) {
	handler := &Handler{Service: newTestService(t), UploadDir: t.TempDir()}

	recorder := httptest.NewRecorder()
	handler.ServeFavicon(recorder, faviconRequest("../../etc/passwd"))
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", recorder.Code)
	}
}

func faviconSVGRasterizerAvailable() bool {
	if _, err := exec.LookPath("rsvg-convert"); err == nil {
		return true
	}
	_, err := exec.LookPath("ffmpeg")
	return err == nil
}

func TestSVGAspectRatio(t *testing.T) {
	dir := t.TempDir()

	cases := []struct {
		name string
		svg  string
		want float64
	}{
		{
			name: "viewBox",
			svg:  `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 300 100"></svg>`,
			want: 3,
		},
		{
			name: "width and height",
			svg:  `<svg xmlns="http://www.w3.org/2000/svg" width="100px" height="50px"></svg>`,
			want: 2,
		},
		{
			name: "missing dimensions",
			svg:  `<svg xmlns="http://www.w3.org/2000/svg"></svg>`,
			want: 1,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			path := filepath.Join(dir, strings.ReplaceAll(testCase.name, " ", "-")+".svg")
			if err := os.WriteFile(path, []byte(testCase.svg), 0o600); err != nil {
				t.Fatalf("write SVG: %v", err)
			}
			if got := svgAspectRatio(path); got != testCase.want {
				t.Fatalf("aspect = %v, want %v", got, testCase.want)
			}
		})
	}
}

package gallery

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"food-service/internal/database"
)

const testPNG = "iVBORw0KGgoAAAANSUhEUgAAAAgAAAAICAYAAADED76LAAAAD0lEQVR4nGNgGAUMDAwMAAEIAAGRKR9tAAAAAElFTkSuQmCC"

func newTestHandler(t *testing.T) (*Handler, string) {
	t.Helper()

	db, err := database.ConnectAt(filepath.Join(t.TempDir(), "orders.db"))
	if err != nil {
		t.Fatalf("connect database: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := database.InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}

	uploadDir := filepath.Join(t.TempDir(), "uploads", "gallery")
	return &Handler{Service: &Service{DB: db}, UploadDir: uploadDir}, uploadDir
}

func testPNGBytes(t *testing.T) []byte {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString(testPNG)
	if err != nil {
		t.Fatalf("decode png: %v", err)
	}
	return data
}

func uploadRequest(t *testing.T, field, filename, description string, data []byte) *http.Request {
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
	if description != "" {
		if err := writer.WriteField("description", description); err != nil {
			t.Fatalf("write description: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/admin/gallery", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return request
}

func decodePhoto(t *testing.T, recorder *httptest.ResponseRecorder) Photo {
	t.Helper()
	var photo Photo
	if err := json.NewDecoder(recorder.Body).Decode(&photo); err != nil {
		t.Fatalf("decode photo: %v", err)
	}
	return photo
}

func listPhotos(t *testing.T, handler *Handler, public bool) []Photo {
	t.Helper()

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/gallery", nil)
	if public {
		handler.ListPublic(recorder, request)
	} else {
		handler.ListAdmin(recorder, request)
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("list status = %d, body: %s", recorder.Code, recorder.Body.String())
	}

	var response photosResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	return response.Photos
}

func TestUploadDescriptionOrderingAndDelete(t *testing.T) {
	handler, uploadDir := newTestHandler(t)
	png := testPNGBytes(t)

	firstRecorder := httptest.NewRecorder()
	handler.Upload(firstRecorder, uploadRequest(t, "photo", "event.png", "  Свадебный банкет  ", png))
	if firstRecorder.Code != http.StatusCreated {
		t.Fatalf("first upload status = %d, body: %s", firstRecorder.Code, firstRecorder.Body.String())
	}
	first := decodePhoto(t, firstRecorder)
	if first.Description != "Свадебный банкет" {
		t.Fatalf("description = %q", first.Description)
	}
	if !strings.HasPrefix(first.URL, URLPrefix) || !validGalleryFilename(first.Filename) {
		t.Fatalf("unsafe stored photo: %+v", first)
	}
	if _, err := os.Stat(filepath.Join(uploadDir, first.Filename)); err != nil {
		t.Fatalf("uploaded file missing: %v", err)
	}

	secondRecorder := httptest.NewRecorder()
	handler.Upload(secondRecorder, uploadRequest(t, "photo", "birthday.png", "", png))
	if secondRecorder.Code != http.StatusCreated {
		t.Fatalf("second upload status = %d, body: %s", secondRecorder.Code, secondRecorder.Body.String())
	}
	second := decodePhoto(t, secondRecorder)
	if second.Description != "" {
		t.Fatalf("empty description became %q", second.Description)
	}

	// New photos appear first.
	photos := listPhotos(t, handler, false)
	if len(photos) != 2 || photos[0].ID != second.ID || photos[1].ID != first.ID {
		t.Fatalf("unexpected order: %+v", photos)
	}

	// Move the newest photo down and back up.
	recorder := httptest.NewRecorder()
	handler.Move(recorder, photoActionRequest(http.MethodPost, second.ID, "/move", `{"direction":"down"}`))
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("move down status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	photos = listPhotos(t, handler, false)
	if photos[0].ID != first.ID || photos[1].ID != second.ID {
		t.Fatalf("move down did not change order: %+v", photos)
	}

	recorder = httptest.NewRecorder()
	handler.Move(recorder, photoActionRequest(http.MethodPost, second.ID, "/move", `{"direction":"up"}`))
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("move up status = %d", recorder.Code)
	}
	photos = listPhotos(t, handler, false)
	if photos[0].ID != second.ID {
		t.Fatalf("move up did not change order: %+v", photos)
	}

	// Clear the description without deleting the photo.
	recorder = httptest.NewRecorder()
	handler.UpdateDescription(recorder, photoActionRequest(http.MethodPatch, first.ID, "", `{"description":"   "}`))
	if recorder.Code != http.StatusOK {
		t.Fatalf("clear description status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	updated := decodePhoto(t, recorder)
	if updated.Description != "" {
		t.Fatalf("description was not cleared: %q", updated.Description)
	}

	// Delete the row and its file.
	recorder = httptest.NewRecorder()
	handler.Delete(recorder, photoActionRequest(http.MethodDelete, second.ID, "", ""))
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	if _, err := os.Stat(filepath.Join(uploadDir, second.Filename)); !os.IsNotExist(err) {
		t.Fatalf("deleted photo file still exists: %v", err)
	}
	if photos = listPhotos(t, handler, false); len(photos) != 1 || photos[0].ID != first.ID {
		t.Fatalf("unexpected photos after delete: %+v", photos)
	}

	// A file that is already gone must not prevent row deletion.
	if err := os.Remove(filepath.Join(uploadDir, first.Filename)); err != nil {
		t.Fatalf("remove file: %v", err)
	}
	recorder = httptest.NewRecorder()
	handler.Delete(recorder, photoActionRequest(http.MethodDelete, first.ID, "", ""))
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("delete missing file status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	if photos = listPhotos(t, handler, false); len(photos) != 0 {
		t.Fatalf("gallery rows remain: %+v", photos)
	}
}

func photoActionRequest(method string, id int64, suffix, body string) *http.Request {
	idValue := strconv.FormatInt(id, 10)
	request := httptest.NewRequest(method, "/api/admin/gallery/"+idValue+suffix, strings.NewReader(body))
	request.SetPathValue("id", idValue)
	return request
}

func TestPublicListHidesMissingFilesAndRejectsNonImages(t *testing.T) {
	handler, uploadDir := newTestHandler(t)
	png := testPNGBytes(t)

	recorder := httptest.NewRecorder()
	handler.Upload(recorder, uploadRequest(t, "photo", "event.png", "", png))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("upload status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	photo := decodePhoto(t, recorder)

	if photos := listPhotos(t, handler, true); len(photos) != 1 {
		t.Fatalf("public list = %+v, want one photo", photos)
	}
	if err := os.Remove(filepath.Join(uploadDir, photo.Filename)); err != nil {
		t.Fatalf("remove file: %v", err)
	}
	if photos := listPhotos(t, handler, true); len(photos) != 0 {
		t.Fatalf("public list exposed a missing file: %+v", photos)
	}
	if photos := listPhotos(t, handler, false); len(photos) != 1 || !photos[0].Missing {
		t.Fatalf("admin list did not mark the missing file: %+v", photos)
	}

	recorder = httptest.NewRecorder()
	handler.Upload(recorder, uploadRequest(t, "photo", "evil.txt", "", []byte("<script>alert(1)</script>")))
	if recorder.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("non-image status = %d, want 415", recorder.Code)
	}
}

func TestUploadSizeLimit(t *testing.T) {
	handler, _ := newTestHandler(t)
	base := testPNGBytes(t)

	data := make([]byte, maxGalleryPhotoBytes+1)
	copy(data, base)

	recorder := httptest.NewRecorder()
	handler.Upload(recorder, uploadRequest(t, "photo", "large.png", "", data))
	if recorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413, body: %s", recorder.Code, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), "20 МБ") {
		t.Fatalf("error does not mention the limit: %s", recorder.Body.String())
	}
}

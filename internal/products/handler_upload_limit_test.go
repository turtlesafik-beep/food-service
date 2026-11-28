package products

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func dishPhotoRequest(t *testing.T, dishID int64, data []byte) *http.Request {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("photo", "dish.jpg")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	request := httptest.NewRequest(
		http.MethodPost,
		fmt.Sprintf("/api/admin/dishes/%d/photo", dishID),
		&body,
	)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return request
}

func TestDishPhotoUploadSizeLimit(t *testing.T) {
	service := newTestService(t)
	dishID := createTestDish(t, service, "photo limit", stringPtr(MenuTypeHome))
	handler := &Handler{Service: service, UploadDir: t.TempDir()}

	jpegHeader := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 0x4A, 0x46, 0x49, 0x46, 0x00, 0x01}
	jpegWithSize := func(size int) []byte {
		data := make([]byte, size)
		copy(data, jpegHeader)
		return data
	}

	t.Run("20 MiB is accepted", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		handler.UploadDishPhoto(recorder, dishPhotoRequest(t, dishID, jpegWithSize(maxDishPhotoBytes)))
		if recorder.Code != http.StatusCreated {
			t.Fatalf("status = %d, want 201, body: %s", recorder.Code, recorder.Body.String())
		}
	})

	t.Run("20 MiB plus one byte is rejected", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		handler.UploadDishPhoto(recorder, dishPhotoRequest(t, dishID, jpegWithSize(maxDishPhotoBytes+1)))
		if recorder.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("status = %d, want 413, body: %s", recorder.Code, recorder.Body.String())
		}
		if !strings.Contains(recorder.Body.String(), "20 МБ") {
			t.Fatalf("error message does not mention the 20 MiB limit: %s", recorder.Body.String())
		}
	})

	t.Run("multipart request over the request limit is rejected", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		handler.UploadDishPhoto(recorder, dishPhotoRequest(t, dishID, jpegWithSize(maxDishPhotoBytes+(1<<20)+1)))
		if recorder.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("status = %d, want 413, body: %s", recorder.Code, recorder.Body.String())
		}
	})
}

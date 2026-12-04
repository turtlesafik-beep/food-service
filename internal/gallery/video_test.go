package gallery

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

type fakeMediaProcessor struct {
	mu         sync.Mutex
	info       MediaInfo
	probeErr   error
	posterErr  error
	posterData []byte
	inputs     [][]byte
	calls      int
}

func (f *fakeMediaProcessor) Probe(ctx context.Context, path string) (MediaInfo, error) {
	if f.probeErr != nil {
		return MediaInfo{}, f.probeErr
	}
	if f.info.Container == "" {
		return MediaInfo{
			Container:  "mov,mp4,m4a,3gp,3g2,mj2",
			VideoCodec: "h264",
			AudioCodec: "aac",
			VideoTag:   "avc1",
			Width:      1920,
			Height:     1080,
		}, nil
	}
	return f.info, nil
}

func (f *fakeMediaProcessor) MakePoster(ctx context.Context, input, output string) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.calls++
	data, err := os.ReadFile(input)
	if err == nil {
		f.inputs = append(f.inputs, data)
	}
	if f.posterErr != nil {
		return f.posterErr
	}
	if err := os.WriteFile(output, f.posterData, 0o644); err != nil {
		return err
	}
	return nil
}

func (f *fakeMediaProcessor) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func (f *fakeMediaProcessor) lastInput() []byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.inputs) == 0 {
		return nil
	}
	return f.inputs[len(f.inputs)-1]
}

func videoUploadRequest(t *testing.T, filename, description string, data, poster []byte) *http.Request {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("photo", filename)
	if err != nil {
		t.Fatalf("create video form file: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("write video form file: %v", err)
	}
	if description != "" {
		if err := writer.WriteField("description", description); err != nil {
			t.Fatalf("write description: %v", err)
		}
	}
	if poster != nil {
		posterPart, err := writer.CreateFormFile("poster", "cover.png")
		if err != nil {
			t.Fatalf("create poster form file: %v", err)
		}
		if _, err := posterPart.Write(poster); err != nil {
			t.Fatalf("write poster: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close video multipart writer: %v", err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/admin/gallery", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return request
}

func newVideoHandler(t *testing.T) (*Handler, string, *fakeMediaProcessor) {
	t.Helper()
	handler, uploadDir := newTestHandler(t)
	processor := &fakeMediaProcessor{posterData: testPNGBytes(t)}
	handler.Processor = processor
	return handler, uploadDir, processor
}

func uploadVideo(t *testing.T, handler *Handler, filename, description string, data, poster []byte) (Photo, *httptest.ResponseRecorder) {
	t.Helper()
	recorder := httptest.NewRecorder()
	handler.Upload(recorder, videoUploadRequest(t, filename, description, data, poster))
	return decodePhoto(t, recorder), recorder
}

func TestUploadVideoWithAutomaticPoster(t *testing.T) {
	handler, uploadDir, processor := newVideoHandler(t)
	processor.info = MediaInfo{
		Container:  "mov,mp4,m4a,3gp,3g2,mj2",
		VideoCodec: "hevc",
		AudioCodec: "aac",
		VideoTag:   "hvc1",
		Width:      1920,
		Height:     1080,
	}

	recorder := httptest.NewRecorder()
	handler.Upload(recorder, videoUploadRequest(t, "IMG_0001.MOV", "  Свадебный вечер  ", []byte("iphone-hevc-bytes"), nil))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("video upload status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	video := decodePhoto(t, recorder)
	if video.Kind != KindVideo || video.Description != "Свадебный вечер" {
		t.Fatalf("unexpected video: %+v", video)
	}
	if video.URL != video.PosterURL || !strings.HasSuffix(video.URL, ".jpg") {
		t.Fatalf("poster URL is not backward compatible: %+v", video)
	}
	if !strings.HasSuffix(video.VideoURL, ".mov") {
		t.Fatalf("video URL lost the MOV extension: %+v", video)
	}

	stored, err := handler.Service.Get(video.ID)
	if err != nil {
		t.Fatalf("read stored video: %v", err)
	}
	if !strings.HasSuffix(stored.VideoFilename, ".mov") {
		t.Fatalf("stored video filename = %q", stored.VideoFilename)
	}
	if _, err := os.Stat(filepath.Join(uploadDir, stored.Filename)); err != nil {
		t.Fatalf("poster file missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(uploadDir, stored.VideoFilename)); err != nil {
		t.Fatalf("video file missing: %v", err)
	}
	if string(processor.lastInput()) != "iphone-hevc-bytes" {
		t.Fatalf("automatic poster was not generated from the video")
	}
	if photos := listPhotos(t, handler, true); len(photos) != 1 || photos[0].Kind != KindVideo {
		t.Fatalf("public gallery = %+v", photos)
	}
}

func TestUploadVideoWithCustomPoster(t *testing.T) {
	handler, _, processor := newVideoHandler(t)
	customPoster := testPNGBytes(t)

	video, recorder := uploadVideo(t, handler, "clip.mp4", "Своя обложка", []byte("video-data"), customPoster)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	if video.Kind != KindVideo {
		t.Fatalf("kind = %q", video.Kind)
	}
	if !bytes.Equal(processor.lastInput(), customPoster) {
		t.Fatalf("custom poster was not passed to ffmpeg")
	}
}

func TestVideoLimitAndDeleteReleasesSlot(t *testing.T) {
	handler, _, _ := newVideoHandler(t)

	created := make([]Photo, 0, MaxVideos)
	for i := 0; i < MaxVideos; i++ {
		video, recorder := uploadVideo(t, handler, "clip.mp4", "", []byte("video"), nil)
		if recorder.Code != http.StatusCreated {
			t.Fatalf("upload %d status = %d, body: %s", i+1, recorder.Code, recorder.Body.String())
		}
		created = append(created, video)
	}

	recorder := httptest.NewRecorder()
	handler.Upload(recorder, videoUploadRequest(t, "over-limit.mp4", "", []byte("video"), nil))
	if recorder.Code != http.StatusConflict {
		t.Fatalf("over-limit video status = %d, want 409, body: %s", recorder.Code, recorder.Body.String())
	}
	limitText := fmt.Sprintf("%d", MaxVideos)
	if !strings.Contains(recorder.Body.String(), limitText) {
		t.Fatalf("limit error does not mention %s: %s", limitText, recorder.Body.String())
	}

	recorder = httptest.NewRecorder()
	handler.Delete(recorder, photoActionRequest(http.MethodDelete, created[0].ID, "", ""))
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, body: %s", recorder.Code, recorder.Body.String())
	}

	_, recorder = uploadVideo(t, handler, "after-delete.mp4", "", []byte("video"), nil)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("upload after delete status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
}

func TestConcurrentVideoUploadsDoNotExceedLimit(t *testing.T) {
	handler, _, _ := newVideoHandler(t)

	const attempts = MaxVideos + 4
	var wait sync.WaitGroup
	statuses := make(chan int, attempts)
	for i := 0; i < attempts; i++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			recorder := httptest.NewRecorder()
			handler.Upload(recorder, videoUploadRequest(t, "clip.mp4", "", []byte("video"), nil))
			statuses <- recorder.Code
		}()
	}
	wait.Wait()
	close(statuses)

	created := 0
	for status := range statuses {
		switch status {
		case http.StatusCreated:
			created++
		case http.StatusConflict:
		default:
			t.Fatalf("unexpected concurrent upload status: %d", status)
		}
	}
	if created != MaxVideos {
		t.Fatalf("created %d videos, want %d", created, MaxVideos)
	}
	if count, err := handler.Service.CountVideos(); err != nil || count != MaxVideos {
		t.Fatalf("stored videos = %d, err = %v", count, err)
	}

	entries, err := os.ReadDir(handler.UploadDir)
	if err != nil {
		t.Fatalf("read upload dir: %v", err)
	}
	if len(entries) != MaxVideos*2 {
		t.Fatalf("upload dir has %d files, want %d (video + poster per item)", len(entries), MaxVideos*2)
	}
}

func TestMoveVideoInMixedGallery(t *testing.T) {
	handler, _, _ := newVideoHandler(t)

	recorder := httptest.NewRecorder()
	handler.Upload(recorder, uploadRequest(t, "photo", "event.png", "", testPNGBytes(t)))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("photo upload status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	photo := decodePhoto(t, recorder)

	video, recorder := uploadVideo(t, handler, "clip.mp4", "", []byte("video"), nil)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("video upload status = %d, body: %s", recorder.Code, recorder.Body.String())
	}

	items := listPhotos(t, handler, false)
	if len(items) != 2 || items[0].ID != video.ID || items[1].ID != photo.ID {
		t.Fatalf("initial mixed order = %+v", items)
	}

	recorder = httptest.NewRecorder()
	handler.Move(recorder, photoActionRequest(http.MethodPost, video.ID, "/move", `{"direction":"down"}`))
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("move video status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	items = listPhotos(t, handler, false)
	if len(items) != 2 || items[0].ID != photo.ID || items[1].ID != video.ID {
		t.Fatalf("mixed order after move = %+v", items)
	}
	if items[0].Kind != KindPhoto || items[1].Kind != KindVideo {
		t.Fatalf("mixed kinds = %q/%q", items[0].Kind, items[1].Kind)
	}
}

func TestVideoSizeLimit(t *testing.T) {
	handler, _, _ := newVideoHandler(t)
	data := make([]byte, maxGalleryVideoBytes+1)

	recorder := httptest.NewRecorder()
	handler.Upload(recorder, videoUploadRequest(t, "large.mp4", "", data, nil))
	if recorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413, body: %s", recorder.Code, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), "30 МБ") {
		t.Fatalf("error does not mention 30 MB: %s", recorder.Body.String())
	}
}

func TestUnsupportedVideoDoesNotLeaveFiles(t *testing.T) {
	handler, uploadDir, processor := newVideoHandler(t)
	processor.probeErr = fmt.Errorf("%w: videocodec vp9", ErrUnsupportedVideo)

	recorder := httptest.NewRecorder()
	handler.Upload(recorder, videoUploadRequest(t, "clip.mp4", "", []byte("video"), nil))
	if recorder.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("status = %d, want 415, body: %s", recorder.Code, recorder.Body.String())
	}
	assertDirectoryEmpty(t, uploadDir)
}

func TestPosterFailureDoesNotLeaveFiles(t *testing.T) {
	handler, uploadDir, processor := newVideoHandler(t)
	processor.posterErr = fmt.Errorf("%w: broken frame", ErrMediaProcessing)

	recorder := httptest.NewRecorder()
	handler.Upload(recorder, videoUploadRequest(t, "clip.mp4", "", []byte("video"), nil))
	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422, body: %s", recorder.Code, recorder.Body.String())
	}
	assertDirectoryEmpty(t, uploadDir)
}

func TestDeleteVideoRemovesOriginalAndPoster(t *testing.T) {
	handler, uploadDir, _ := newVideoHandler(t)
	video, recorder := uploadVideo(t, handler, "clip.mp4", "", []byte("video"), nil)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("upload status = %d", recorder.Code)
	}
	stored, err := handler.Service.Get(video.ID)
	if err != nil {
		t.Fatalf("read stored video: %v", err)
	}

	recorder = httptest.NewRecorder()
	handler.Delete(recorder, photoActionRequest(http.MethodDelete, video.ID, "", ""))
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	for _, name := range []string{stored.Filename, stored.VideoFilename} {
		if _, err := os.Stat(filepath.Join(uploadDir, name)); !os.IsNotExist(err) {
			t.Fatalf("file %s survived delete: %v", name, err)
		}
	}
	if _, err := handler.Service.Get(video.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("video row survived delete: %v", err)
	}
}

func TestDeleteVideoFailureKeepsRowForRetry(t *testing.T) {
	handler, uploadDir, _ := newVideoHandler(t)
	video, recorder := uploadVideo(t, handler, "clip.mp4", "", []byte("video"), nil)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("upload status = %d", recorder.Code)
	}
	stored, err := handler.Service.Get(video.ID)
	if err != nil {
		t.Fatalf("read stored video: %v", err)
	}

	handler.removeFile = func(path string) error {
		if strings.HasSuffix(path, ".mp4") {
			return errors.New("simulated remove failure")
		}
		return os.Remove(path)
	}
	recorder = httptest.NewRecorder()
	handler.Delete(recorder, photoActionRequest(http.MethodDelete, video.ID, "", ""))
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("delete failure status = %d, want 500", recorder.Code)
	}
	if _, err := handler.Service.Get(video.ID); err != nil {
		t.Fatalf("row was removed despite file failure: %v", err)
	}
	for _, name := range []string{stored.Filename, stored.VideoFilename} {
		if _, err := os.Stat(filepath.Join(uploadDir, name)); err != nil {
			t.Fatalf("file %s unexpectedly missing: %v", name, err)
		}
	}

	handler.removeFile = nil
	recorder = httptest.NewRecorder()
	handler.Delete(recorder, photoActionRequest(http.MethodDelete, video.ID, "", ""))
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("retry delete status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	for _, name := range []string{stored.Filename, stored.VideoFilename} {
		if _, err := os.Stat(filepath.Join(uploadDir, name)); !os.IsNotExist(err) {
			t.Fatalf("file %s survived retry: %v", name, err)
		}
	}
}

func TestMissingVideoFileIsHiddenFromPublicGallery(t *testing.T) {
	handler, uploadDir, _ := newVideoHandler(t)
	video, recorder := uploadVideo(t, handler, "clip.mp4", "", []byte("video"), nil)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("upload status = %d", recorder.Code)
	}
	stored, err := handler.Service.Get(video.ID)
	if err != nil {
		t.Fatalf("read stored video: %v", err)
	}
	if err := os.Remove(filepath.Join(uploadDir, stored.VideoFilename)); err != nil {
		t.Fatalf("remove video: %v", err)
	}

	if photos := listPhotos(t, handler, true); len(photos) != 0 {
		t.Fatalf("public gallery exposed a missing video: %+v", photos)
	}
	if photos := listPhotos(t, handler, false); len(photos) != 1 || !photos[0].Missing {
		t.Fatalf("admin list did not mark the missing video: %+v", photos)
	}
}

func TestIntegrityReportsOrphansAndMissingFiles(t *testing.T) {
	handler, uploadDir, _ := newVideoHandler(t)
	video, recorder := uploadVideo(t, handler, "clip.mp4", "", []byte("video"), nil)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("upload status = %d", recorder.Code)
	}
	stored, err := handler.Service.Get(video.ID)
	if err != nil {
		t.Fatalf("read stored video: %v", err)
	}
	if err := os.WriteFile(filepath.Join(uploadDir, "orphan.jpg"), []byte("orphan"), 0o644); err != nil {
		t.Fatalf("write orphan: %v", err)
	}
	if err := os.Remove(filepath.Join(uploadDir, stored.Filename)); err != nil {
		t.Fatalf("remove poster: %v", err)
	}

	recorder = httptest.NewRecorder()
	handler.Integrity(recorder, httptest.NewRequest(http.MethodGet, "/api/admin/gallery/integrity", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("integrity status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	var response integrityResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode integrity: %v", err)
	}
	if !containsString(response.Orphans, "orphan.jpg") {
		t.Fatalf("orphan not reported: %+v", response)
	}
	if !containsString(response.Missing, stored.Filename) {
		t.Fatalf("missing poster not reported: %+v", response)
	}
}

func TestServeVideoSupportsRangeAndMIME(t *testing.T) {
	handler, uploadDir := newTestHandler(t)
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		t.Fatalf("create upload dir: %v", err)
	}
	data := bytes.Repeat([]byte("v"), 1000)

	for _, test := range []struct {
		name        string
		contentType string
	}{
		{"clip.mp4", "video/mp4"},
		{"clip.mov", "video/quicktime"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(uploadDir, test.name), data, 0o644); err != nil {
				t.Fatalf("write video: %v", err)
			}
			request := httptest.NewRequest(http.MethodGet, URLPrefix+test.name, nil)
			request.SetPathValue("filename", test.name)
			request.Header.Set("Range", "bytes=0-99")
			recorder := httptest.NewRecorder()

			handler.ServePhoto(recorder, request)
			if recorder.Code != http.StatusPartialContent {
				t.Fatalf("status = %d, want 206, body: %s", recorder.Code, recorder.Body.String())
			}
			if got := recorder.Header().Get("Accept-Ranges"); got != "bytes" {
				t.Fatalf("Accept-Ranges = %q", got)
			}
			if got := recorder.Header().Get("Content-Range"); got != "bytes 0-99/1000" {
				t.Fatalf("Content-Range = %q", got)
			}
			if got := recorder.Header().Get("Content-Type"); got != test.contentType {
				t.Fatalf("Content-Type = %q, want %q", got, test.contentType)
			}
			if recorder.Body.Len() != 100 {
				t.Fatalf("range body length = %d", recorder.Body.Len())
			}
		})
	}
}

func assertDirectoryEmpty(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		t.Fatalf("read directory: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("directory is not empty: %#v", entries)
	}
}

func containsString(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

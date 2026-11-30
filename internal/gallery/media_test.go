package gallery

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func requireFFmpeg(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("ffprobe"); err != nil {
		t.Skip("ffprobe is not installed")
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg is not installed")
	}
}

func TestValidateVideoInfoAcceptsHEVCTagVariants(t *testing.T) {
	for _, tag := range []string{"hvc1", "hev1", "dvh1", "dvhe", ""} {
		info := MediaInfo{
			Container:  "mov,mp4,m4a,3gp,3g2,mj2",
			VideoCodec: "hevc",
			AudioCodec: "aac",
			VideoTag:   tag,
			Width:      1920,
			Height:     1080,
		}
		if err := validateVideoInfo(info); err != nil {
			t.Fatalf("tag %q rejected: %v", tag, err)
		}
	}
}

func TestFFmpegProbeRealPhoneStyleVideos(t *testing.T) {
	requireFFmpeg(t)
	processor := &FFmpegProcessor{ProbeTimeout: 30 * time.Second}

	tests := []struct {
		file   string
		codec  string
		tag    string
		suffix string
	}{
		{"h264.mp4", "h264", "avc1", ".mp4"},
		{"h264.mov", "h264", "avc1", ".mov"},
		{"hevc.mp4", "hevc", "hvc1", ".mp4"},
		{"hevc.mov", "hevc", "hvc1", ".mov"},
	}
	for _, test := range tests {
		t.Run(test.file, func(t *testing.T) {
			path := filepath.Join("testdata", test.file)
			info, err := processor.Probe(context.Background(), path)
			if err != nil {
				t.Fatalf("probe %s: %v", test.file, err)
			}
			if info.VideoCodec != test.codec || info.VideoTag != test.tag {
				t.Fatalf("codec = %q/%q, want %q/%q", info.VideoCodec, info.VideoTag, test.codec, test.tag)
			}
			if info.AudioCodec != "aac" {
				t.Fatalf("audio codec = %q, want aac", info.AudioCodec)
			}
			if !strings.Contains(info.Container, "mp4") || !strings.Contains(info.Container, "mov") {
				t.Fatalf("unexpected container: %q", info.Container)
			}
			if info.Width != 320 || info.Height != 240 {
				t.Fatalf("dimensions = %dx%d", info.Width, info.Height)
			}
			if got := VideoExtension(info, test.file); got != test.suffix {
				t.Fatalf("extension = %q, want %q", got, test.suffix)
			}
		})
	}
}

func TestUploadRealHEVCVideoWithFFmpeg(t *testing.T) {
	requireFFmpeg(t)
	handler, uploadDir := newTestHandler(t)
	handler.Processor = &FFmpegProcessor{}

	data, err := os.ReadFile(filepath.Join("testdata", "hevc.mov"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	recorder := httptest.NewRecorder()
	handler.Upload(recorder, videoUploadRequest(t, "IMG_0001.MOV", "iPhone HEVC", data, nil))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	video := decodePhoto(t, recorder)
	if video.Kind != KindVideo || !strings.HasSuffix(video.VideoURL, ".mov") {
		t.Fatalf("unexpected video: %+v", video)
	}
	config, _, err := image.DecodeConfig(mustOpen(t, filepath.Join(uploadDir, strings.TrimPrefix(video.PosterURL, URLPrefix))))
	if err != nil {
		t.Fatalf("decode generated poster: %v", err)
	}
	if config.Width != 320 || config.Height != 240 {
		t.Fatalf("generated poster = %dx%d", config.Width, config.Height)
	}
	stored, err := handler.Service.Get(video.ID)
	if err != nil {
		t.Fatalf("read stored video: %v", err)
	}
	original, err := os.ReadFile(filepath.Join(uploadDir, stored.VideoFilename))
	if err != nil || !bytes.Equal(original, data) {
		t.Fatalf("original video changed or missing: %v", err)
	}
}

func TestFFmpegPosterIsMadeFromRealVideo(t *testing.T) {
	requireFFmpeg(t)
	processor := &FFmpegProcessor{PosterTimeout: 30 * time.Second}

	for _, file := range []string{"h264.mp4", "hevc.mov"} {
		t.Run(file, func(t *testing.T) {
			output := filepath.Join(t.TempDir(), "poster.jpg")
			if err := processor.MakePoster(context.Background(), filepath.Join("testdata", file), output); err != nil {
				t.Fatalf("make poster: %v", err)
			}
			config, format, err := image.DecodeConfig(mustOpen(t, output))
			if err != nil {
				t.Fatalf("decode poster: %v", err)
			}
			if format != "jpeg" || config.Width <= 0 || config.Height <= 0 {
				t.Fatalf("poster = %s %dx%d", format, config.Width, config.Height)
			}
			if config.Width > maxPosterSide || config.Height > maxPosterSide {
				t.Fatalf("poster exceeds 1280 px: %dx%d", config.Width, config.Height)
			}
		})
	}
}

func TestFFmpegPosterLimitsLongSideForBothOrientations(t *testing.T) {
	requireFFmpeg(t)
	processor := &FFmpegProcessor{PosterTimeout: 30 * time.Second}

	for _, test := range []struct {
		name   string
		width  int
		height int
		wantW  int
		wantH  int
	}{
		{"landscape", 2000, 1000, 1280, 640},
		{"portrait", 1000, 2000, 640, 1280},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := filepath.Join(t.TempDir(), "source.png")
			writeTestPNG(t, source, test.width, test.height)
			output := filepath.Join(t.TempDir(), "poster.jpg")
			if err := processor.MakePoster(context.Background(), source, output); err != nil {
				t.Fatalf("make poster: %v", err)
			}
			config, _, err := image.DecodeConfig(mustOpen(t, output))
			if err != nil {
				t.Fatalf("decode poster: %v", err)
			}
			if config.Width != test.wantW || config.Height != test.wantH {
				t.Fatalf("poster = %dx%d, want %dx%d", config.Width, config.Height, test.wantW, test.wantH)
			}
		})
	}
}

func TestFFmpegRejectsNonVideoContent(t *testing.T) {
	requireFFmpeg(t)
	processor := &FFmpegProcessor{ProbeTimeout: 30 * time.Second}

	path := filepath.Join(t.TempDir(), "fake.mp4")
	if err := os.WriteFile(path, []byte("not a video"), 0o644); err != nil {
		t.Fatalf("write fake video: %v", err)
	}
	_, err := processor.Probe(context.Background(), path)
	if !errors.Is(err, ErrUnsupportedVideo) {
		t.Fatalf("expected ErrUnsupportedVideo, got %v", err)
	}
}

func mustOpen(t *testing.T, path string) *os.File {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	t.Cleanup(func() { file.Close() })
	return file
}

func writeTestPNG(t *testing.T, path string, width, height int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 255), G: uint8(y % 255), B: 80, A: 255})
		}
	}
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	if err := os.WriteFile(path, buffer.Bytes(), 0o644); err != nil {
		t.Fatalf("write png: %v", err)
	}
}

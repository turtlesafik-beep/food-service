package gallery

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	maxProbeOutputBytes  = 1 << 20
	defaultProbeTimeout  = 15 * time.Second
	defaultPosterTimeout = 60 * time.Second
	maxPosterSide        = 1280
)

var (
	ErrUnsupportedVideo = errors.New("видео не поддерживается")
	ErrMediaProcessing  = errors.New("не удалось обработать видео")
)

// MediaInfo is the result of inspecting the actual file contents, not the
// filename extension. For an iPhone recording this normally reports the MP4/MOV
// container plus h264 or hevc video and aac audio.
type MediaInfo struct {
	Container  string
	VideoCodec string
	AudioCodec string
	VideoTag   string
	Width      int
	Height     int
	Duration   float64
}

// MediaProcessor isolates the external ffmpeg tools so handler tests can use a
// deterministic fake. Production uses FFmpegProcessor.
type MediaProcessor interface {
	Probe(ctx context.Context, path string) (MediaInfo, error)
	MakePoster(ctx context.Context, input, output string) error
}

type FFmpegProcessor struct {
	FFprobePath   string
	FFmpegPath    string
	ProbeTimeout  time.Duration
	PosterTimeout time.Duration
}

func (p *FFmpegProcessor) probePath() string {
	if p.FFprobePath != "" {
		return p.FFprobePath
	}
	return "ffprobe"
}

func (p *FFmpegProcessor) ffmpegPath() string {
	if p.FFmpegPath != "" {
		return p.FFmpegPath
	}
	return "ffmpeg"
}

func (p *FFmpegProcessor) probeTimeout() time.Duration {
	if p.ProbeTimeout > 0 {
		return p.ProbeTimeout
	}
	return defaultProbeTimeout
}

func (p *FFmpegProcessor) posterTimeout() time.Duration {
	if p.PosterTimeout > 0 {
		return p.PosterTimeout
	}
	return defaultPosterTimeout
}

type probeOutput struct {
	Format struct {
		FormatName string `json:"format_name"`
		Duration   string `json:"duration"`
	} `json:"format"`
	Streams []struct {
		CodecType      string `json:"codec_type"`
		CodecName      string `json:"codec_name"`
		CodecTagString string `json:"codec_tag_string"`
		Width          int    `json:"width"`
		Height         int    `json:"height"`
	} `json:"streams"`
}

// Probe runs ffprobe without a shell and validates the actual container and
// codecs. Extension checks alone are never enough: both MP4 and MOV can carry
// H.264, HEVC or an unsupported codec.
func (p *FFmpegProcessor) Probe(ctx context.Context, path string) (MediaInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, p.probeTimeout())
	defer cancel()

	cmd := exec.CommandContext(
		ctx,
		p.probePath(),
		"-v", "error",
		"-print_format", "json",
		"-show_entries",
		"format=format_name,duration:stream=codec_type,codec_name,codec_tag_string,width,height",
		"-i", path,
	)
	output, err := cmd.Output()
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return MediaInfo{}, fmt.Errorf("%w: проверка видео заняла слишком много времени", ErrMediaProcessing)
		}
		var execErr *exec.Error
		if errors.As(err, &execErr) {
			return MediaInfo{}, fmt.Errorf("ffprobe недоступен: %w", err)
		}
		return MediaInfo{}, fmt.Errorf("%w: ffprobe не смог прочитать файл", ErrUnsupportedVideo)
	}
	if len(output) > maxProbeOutputBytes {
		return MediaInfo{}, fmt.Errorf("%w: слишком большой ответ ffprobe", ErrUnsupportedVideo)
	}

	var parsed probeOutput
	if err := json.Unmarshal(output, &parsed); err != nil {
		return MediaInfo{}, fmt.Errorf("%w: некорректный ответ ffprobe", ErrUnsupportedVideo)
	}

	info := MediaInfo{
		Container: strings.ToLower(strings.TrimSpace(parsed.Format.FormatName)),
	}
	if parsed.Format.Duration != "" {
		_, _ = fmt.Sscanf(parsed.Format.Duration, "%f", &info.Duration)
	}

	for _, stream := range parsed.Streams {
		switch strings.ToLower(stream.CodecType) {
		case "video":
			if info.VideoCodec == "" {
				info.VideoCodec = strings.ToLower(stream.CodecName)
				info.VideoTag = strings.ToLower(stream.CodecTagString)
				info.Width = stream.Width
				info.Height = stream.Height
			}
		case "audio":
			if info.AudioCodec == "" {
				info.AudioCodec = strings.ToLower(stream.CodecName)
			}
		}
	}

	if err := validateVideoInfo(info); err != nil {
		return MediaInfo{}, err
	}
	return info, nil
}

func validateVideoInfo(info MediaInfo) error {
	if !isMP4OrMOVContainer(info.Container) {
		return fmt.Errorf("%w: поддерживаются только контейнеры MP4 и MOV", ErrUnsupportedVideo)
	}
	if info.Width <= 0 || info.Height <= 0 {
		return fmt.Errorf("%w: не найден видеопоток", ErrUnsupportedVideo)
	}

	switch info.VideoCodec {
	case "h264", "hevc":
	case "":
		return fmt.Errorf("%w: не найден видеопоток", ErrUnsupportedVideo)
	default:
		return fmt.Errorf("%w: кодек %s не поддерживается, нужен H.264 или HEVC", ErrUnsupportedVideo, info.VideoCodec)
	}

	// HEVC tag variants (hvc1, hev1, Dolby Vision) are accepted so iPhone HDR
	// recordings are not rejected. Whether the current browser can decode them
	// is a separate, visible playback error.
	switch info.AudioCodec {
	case "", "aac", "mp3", "opus":
	default:
		return fmt.Errorf(
			"%w: аудиокодек %s не поддерживается, нужен AAC",
			ErrUnsupportedVideo,
			info.AudioCodec,
		)
	}

	return nil
}

// isMP4OrMOVContainer matches ffprobe's shared format name for the ISO-BMFF
// family used by both MP4 and MOV ("mov,mp4,m4a,3gp,3g2,mj2").
func isMP4OrMOVContainer(name string) bool {
	for _, part := range strings.Split(name, ",") {
		switch strings.TrimSpace(part) {
		case "mp4", "mov":
			return true
		}
	}
	return false
}

// MakePoster extracts the first frame (or normalizes a supplied cover) to JPEG
// with the longer side capped at 1280 px. ffmpeg autorotates phone recordings
// using their display matrix.
func (p *FFmpegProcessor) MakePoster(ctx context.Context, input, output string) error {
	ctx, cancel := context.WithTimeout(ctx, p.posterTimeout())
	defer cancel()

	filter := fmt.Sprintf(
		"scale=w='min(%d,iw)':h='min(%d,ih)':force_original_aspect_ratio=decrease",
		maxPosterSide,
		maxPosterSide,
	)
	cmd := exec.CommandContext(
		ctx,
		p.ffmpegPath(),
		"-nostdin",
		"-hide_banner",
		"-loglevel", "error",
		"-y",
		"-i", input,
		"-map", "0:v:0",
		"-frames:v", "1",
		"-vf", filter,
		"-q:v", "2",
		"-threads", "1",
		output,
	)
	if err := cmd.Run(); err != nil {
		_ = os.Remove(output)
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return fmt.Errorf("%w: создание постера заняло слишком много времени", ErrMediaProcessing)
		}
		var execErr *exec.Error
		if errors.As(err, &execErr) {
			return fmt.Errorf("ffmpeg недоступен: %w", err)
		}
		return fmt.Errorf("%w: ffmpeg не смог создать постер", ErrMediaProcessing)
	}

	info, err := os.Stat(output)
	if err != nil || info.IsDir() || info.Size() == 0 {
		_ = os.Remove(output)
		return fmt.Errorf("%w: постер не создан", ErrMediaProcessing)
	}
	return nil
}

// VideoExtension returns the stored extension based on validated container
// data. It keeps a MOV file as .mov and everything else as .mp4.
func VideoExtension(info MediaInfo, original string) string {
	ext := strings.ToLower(filepath.Ext(original))
	if ext == ".mov" && isMP4OrMOVContainer(info.Container) {
		return ".mov"
	}
	return ".mp4"
}

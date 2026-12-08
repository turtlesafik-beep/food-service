package settings

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/xml"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// FaviconAssetPrefix is deliberately under /media/, which Nginx already
// proxies to the Go application. No extra reverse-proxy rule is needed.
const FaviconAssetPrefix = "/media/site/"

const (
	faviconCacheDirName    = ".favicon-cache"
	faviconCacheMarker     = ".favicon-cache-"
	maxFaviconSourcePixels = 25_000_000
	faviconSVGRasterSize   = 1024
	faviconCommandTimeout  = 20 * time.Second
	faviconPNGCompression  = png.BestCompression
	faviconApplePadding    = 0.10
	// Maskable icons may be cropped to a circle, so the logo stays inside the
	// central safe zone. A 0.22 padding leaves a 56% square, whose diagonal
	// still fits the recommended 80% safe circle.
	faviconMaskablePadding = 0.22
)

// The site theme colour keeps transparent logos readable on iOS and in the
// installed PWA. Small browser favicons stay transparent.
var faviconIconBackground = color.NRGBA{R: 0xf8, G: 0xf2, B: 0xe8, A: 0xff}

type faviconAsset struct {
	Size       int
	Background color.Color
	Padding    float64
	ICO        bool
}

var faviconAssets = map[string]faviconAsset{
	"favicon-16.png": {
		Size: 16,
	},
	"favicon-32.png": {
		Size: 32,
	},
	"apple-touch-icon.png": {
		Size:       180,
		Background: faviconIconBackground,
		Padding:    faviconApplePadding,
	},
	"icon-192.png": {
		Size:       192,
		Background: faviconIconBackground,
		Padding:    faviconApplePadding,
	},
	"icon-512.png": {
		Size:       512,
		Background: faviconIconBackground,
		Padding:    faviconApplePadding,
	},
	"icon-maskable-192.png": {
		Size:       192,
		Background: faviconIconBackground,
		Padding:    faviconMaskablePadding,
	},
	"icon-maskable-512.png": {
		Size:       512,
		Background: faviconIconBackground,
		Padding:    faviconMaskablePadding,
	},
	"favicon.ico": {
		ICO: true,
	},
}

var faviconICOSizes = []int{16, 32, 48}

// faviconBuildMu serializes cache generation. Icons are tiny and only built
// once per uploaded logo, so a single mutex is simpler and safer than a
// per-file lock map. It also prevents a burst of first page loads from running
// several identical image conversions at the same time.
var faviconBuildMu sync.Mutex

// ServeFavicon serves stable icon URLs that follow the currently uploaded site
// logo. The uploaded logo itself is never sent to browsers: a 20 MiB source
// image must not become a favicon download.
func (h *Handler) ServeFavicon(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("asset")
	asset, ok := faviconAssets[name]
	if !ok {
		http.NotFound(w, r)
		return
	}

	sourcePath, ok := h.currentLogoFile()
	if !ok {
		h.redirectDefaultFavicon(w, r, name)
		return
	}

	cachePath, err := h.ensureFaviconAsset(sourcePath, name, asset)
	if err != nil {
		// A broken or unreadable logo must never break every page load. Keep
		// serving the built-in icon set instead of returning a server error.
		log.Printf("favicon %s: %v", name, err)
		h.redirectDefaultFavicon(w, r, name)
		return
	}

	file, err := os.Open(cachePath)
	if err != nil {
		log.Printf("open favicon %s: %v", name, err)
		h.redirectDefaultFavicon(w, r, name)
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		log.Printf("stat favicon %s: %v", name, err)
		h.redirectDefaultFavicon(w, r, name)
		return
	}

	// The URL is stable while the logo can change. Revalidation with an ETag
	// makes a new logo appear on the next page load without forcing a full
	// icon download every time.
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("ETag", fmt.Sprintf(
		`"%s-%d-%d"`,
		name,
		info.ModTime().UnixNano(),
		info.Size(),
	))
	if strings.HasSuffix(name, ".png") {
		w.Header().Set("Content-Type", "image/png")
	} else {
		w.Header().Set("Content-Type", "image/x-icon")
	}

	http.ServeContent(w, r, name, info.ModTime(), file)
}

// currentLogoFile resolves the same safely stored logo URL that the public
// settings endpoint exposes. ShowLogo intentionally does not matter here: a
// freshly uploaded logo is disabled in the header until the administrator
// enables it, but it is still the current brand image for the favicon.
func (h *Handler) currentLogoFile() (string, bool) {
	value, err := h.Service.Get()
	if err != nil {
		log.Printf("favicon settings: %v", err)
		return "", false
	}
	if value.LogoURL == "" {
		return "", false
	}

	path, ok := h.logoFile(value.LogoURL)
	if !ok {
		return "", false
	}
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return "", false
	}
	return path, true
}

func (h *Handler) redirectDefaultFavicon(w http.ResponseWriter, r *http.Request, name string) {
	w.Header().Set("Cache-Control", "no-cache")
	http.Redirect(w, r, "/"+name, http.StatusTemporaryRedirect)
}

func (h *Handler) ensureFaviconAsset(sourcePath, name string, asset faviconAsset) (string, error) {
	sourceInfo, err := os.Stat(sourcePath)
	if err != nil {
		return "", fmt.Errorf("stat logo: %w", err)
	}

	targetPath := filepath.Join(
		h.faviconCacheDir(),
		filepath.Base(sourcePath)+faviconCacheMarker+name,
	)
	if faviconCacheIsFresh(targetPath, sourceInfo.ModTime()) {
		return targetPath, nil
	}

	faviconBuildMu.Lock()
	defer faviconBuildMu.Unlock()

	// Another request may have generated the file while this one waited.
	if faviconCacheIsFresh(targetPath, sourceInfo.ModTime()) {
		return targetPath, nil
	}

	data, err := buildFaviconAsset(sourcePath, asset)
	if err != nil {
		return "", err
	}
	if err := writeFaviconCache(targetPath, data); err != nil {
		return "", err
	}
	return targetPath, nil
}

func faviconCacheIsFresh(path string, sourceModTime time.Time) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	return !info.ModTime().Before(sourceModTime)
}

func writeFaviconCache(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create favicon dir: %w", err)
	}

	file, err := os.CreateTemp(dir, ".favicon-*")
	if err != nil {
		return fmt.Errorf("create favicon temp file: %w", err)
	}
	tempPath := file.Name()
	cleanup := func() {
		_ = file.Close()
		_ = os.Remove(tempPath)
	}

	if _, err := file.Write(data); err != nil {
		cleanup()
		return fmt.Errorf("write favicon temp file: %w", err)
	}
	if err := file.Chmod(0o644); err != nil {
		cleanup()
		return fmt.Errorf("chmod favicon temp file: %w", err)
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(tempPath)
		return fmt.Errorf("close favicon temp file: %w", err)
	}
	if err := os.Rename(tempPath, path); err != nil {
		_ = os.Remove(tempPath)
		return fmt.Errorf("install favicon: %w", err)
	}
	return nil
}

// removeFaviconCache deletes every generated variant for one logo file. It is
// called together with removeLogoFile on replacement and deletion.
func (h *Handler) removeFaviconCache(logoPath string) {
	dir := h.faviconCacheDir()
	base := filepath.Base(logoPath) + faviconCacheMarker
	for name := range faviconAssets {
		path := filepath.Join(dir, base+name)
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			log.Printf("remove favicon cache %s: %v", path, err)
		}
	}
	// Keep the upload directory tidy when the last logo is removed. A
	// non-empty directory is left alone for another logo or a concurrent
	// request.
	_ = os.Remove(dir)
}

func (h *Handler) faviconCacheDir() string {
	return filepath.Join(h.uploadDir(), faviconCacheDirName)
}

func buildFaviconAsset(sourcePath string, asset faviconAsset) ([]byte, error) {
	source, err := loadFaviconSource(sourcePath)
	if err != nil {
		return nil, err
	}

	if asset.ICO {
		return encodeFaviconICO(source, faviconICOSizes)
	}

	target := renderFaviconSquare(source, asset.Size, asset.Background, asset.Padding)
	var out bytes.Buffer
	encoder := png.Encoder{CompressionLevel: faviconPNGCompression}
	if err := encoder.Encode(&out, target); err != nil {
		return nil, fmt.Errorf("encode favicon PNG: %w", err)
	}
	return out.Bytes(), nil
}

func loadFaviconSource(path string) (image.Image, error) {
	if strings.EqualFold(filepath.Ext(path), ".svg") {
		return rasterizeFaviconSVG(path)
	}
	return decodeFaviconRaster(path)
}

func decodeFaviconRaster(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open logo: %w", err)
	}
	defer file.Close()

	config, _, err := image.DecodeConfig(file)
	if err != nil {
		return nil, fmt.Errorf("decode logo header: %w", err)
	}
	if config.Width <= 0 || config.Height <= 0 {
		return nil, fmt.Errorf("logo has invalid dimensions")
	}

	// Decoding a decompression-bomb PNG can consume a lot of memory. Larger
	// sources are downscaled by ffmpeg before they reach the Go image decoder.
	if int64(config.Width)*int64(config.Height) > maxFaviconSourcePixels {
		return rasterizeFaviconWithFFmpeg(path, 0, 0)
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("rewind logo: %w", err)
	}
	img, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("decode logo: %w", err)
	}
	return img, nil
}

func rasterizeFaviconSVG(path string) (image.Image, error) {
	aspect := svgAspectRatio(path)
	width, height := faviconRasterDimensions(aspect)

	if rsvg, err := exec.LookPath("rsvg-convert"); err == nil {
		img, err := rasterizeFaviconWithRSVG(rsvg, path, width, height)
		if err == nil {
			return img, nil
		}
		log.Printf("rsvg-convert failed, trying ffmpeg: %v", err)
	}

	img, err := rasterizeFaviconWithFFmpeg(path, width, height)
	if err != nil {
		return nil, fmt.Errorf("render SVG logo: %w", err)
	}
	return img, nil
}

func faviconRasterDimensions(aspect float64) (int, int) {
	if aspect <= 0 || math.IsNaN(aspect) || math.IsInf(aspect, 0) {
		aspect = 1
	}

	if aspect >= 1 {
		width := faviconSVGRasterSize
		height := int(math.Round(float64(width) / aspect))
		if height < 1 {
			height = 1
		}
		return width, height
	}

	height := faviconSVGRasterSize
	width := int(math.Round(float64(height) * aspect))
	if width < 1 {
		width = 1
	}
	return width, height
}

// svgAspectRatio reads only the root element. viewBox is the most reliable
// source; numeric width/height are the fallback. Unusual or missing values are
// treated as a square.
func svgAspectRatio(path string) float64 {
	file, err := os.Open(path)
	if err != nil {
		return 1
	}
	defer file.Close()

	decoder := xml.NewDecoder(file)
	for {
		token, err := decoder.Token()
		if err != nil {
			return 1
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if start.Name.Local != "svg" {
			return 1
		}

		var width, height, viewBox string
		for _, attr := range start.Attr {
			switch attr.Name.Local {
			case "width":
				width = attr.Value
			case "height":
				height = attr.Value
			case "viewBox":
				viewBox = attr.Value
			}
		}

		if fields := strings.Fields(viewBox); len(fields) == 4 {
			boxWidth, errWidth := strconv.ParseFloat(fields[2], 64)
			boxHeight, errHeight := strconv.ParseFloat(fields[3], 64)
			if errWidth == nil && errHeight == nil && boxWidth > 0 && boxHeight > 0 {
				return boxWidth / boxHeight
			}
		}

		parsedWidth, okWidth := parseSVGLength(width)
		parsedHeight, okHeight := parseSVGLength(height)
		if okWidth && okHeight && parsedHeight > 0 {
			return parsedWidth / parsedHeight
		}
		return 1
	}
}

func parseSVGLength(value string) (float64, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, false
	}

	end := 0
	for end < len(value) {
		char := value[end]
		if (char >= '0' && char <= '9') || char == '.' || char == '-' || char == '+' {
			end++
			continue
		}
		break
	}
	if end == 0 {
		return 0, false
	}

	parsed, err := strconv.ParseFloat(value[:end], 64)
	if err != nil || parsed <= 0 {
		return 0, false
	}
	return parsed, true
}

func rasterizeFaviconWithRSVG(binary, sourcePath string, width, height int) (image.Image, error) {
	tempPath, cleanup, err := newFaviconTempPath()
	if err != nil {
		return nil, err
	}
	defer cleanup()

	args := []string{
		"--format=png",
		"--output=" + tempPath,
	}
	if width >= height {
		args = append(args, fmt.Sprintf("--width=%d", width))
	} else {
		args = append(args, fmt.Sprintf("--height=%d", height))
	}
	args = append(args, sourcePath)

	ctx, cancel := context.WithTimeout(context.Background(), faviconCommandTimeout)
	defer cancel()
	if err := runFaviconCommand(ctx, binary, args...); err != nil {
		return nil, err
	}
	return decodeFaviconRenderedPNG(tempPath)
}

func rasterizeFaviconWithFFmpeg(sourcePath string, width, height int) (image.Image, error) {
	binary, err := exec.LookPath("ffmpeg")
	if err != nil {
		return nil, fmt.Errorf("ffmpeg is not installed")
	}
	if width <= 0 || height <= 0 {
		width = faviconSVGRasterSize
		height = faviconSVGRasterSize
	}

	tempPath, cleanup, err := newFaviconTempPath()
	if err != nil {
		return nil, err
	}
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), faviconCommandTimeout)
	defer cancel()
	err = runFaviconCommand(
		ctx,
		binary,
		"-hide_banner",
		"-loglevel", "error",
		"-y",
		"-i", sourcePath,
		"-vf", fmt.Sprintf(
			"scale=%d:%d:force_original_aspect_ratio=decrease",
			width,
			height,
		),
		"-frames:v", "1",
		"-pix_fmt", "rgba",
		"-f", "image2",
		"-vcodec", "png",
		tempPath,
	)
	if err != nil {
		return nil, err
	}
	return decodeFaviconRenderedPNG(tempPath)
}

func newFaviconTempPath() (string, func(), error) {
	file, err := os.CreateTemp("", "food-service-favicon-*.png")
	if err != nil {
		return "", nil, fmt.Errorf("create favicon render file: %w", err)
	}
	path := file.Name()
	if err := file.Close(); err != nil {
		_ = os.Remove(path)
		return "", nil, fmt.Errorf("close favicon render file: %w", err)
	}
	return path, func() { _ = os.Remove(path) }, nil
}

func runFaviconCommand(ctx context.Context, binary string, args ...string) error {
	command := exec.CommandContext(ctx, binary, args...)
	var stderr bytes.Buffer
	command.Stdout = io.Discard
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("%s timed out: %w", filepath.Base(binary), ctx.Err())
		}
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			return fmt.Errorf("%s: %w", filepath.Base(binary), err)
		}
		return fmt.Errorf("%s: %w: %s", filepath.Base(binary), err, message)
	}
	return nil
}

func decodeFaviconRenderedPNG(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open rendered favicon: %w", err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("decode rendered favicon: %w", err)
	}
	return img, nil
}

// renderFaviconSquare fits the source into a square canvas without stretching
// it. Transparent icons stay transparent; iOS and PWA icons use the site
// background so a transparent logo does not turn black on a home screen.
func renderFaviconSquare(source image.Image, size int, background color.Color, padding float64) *image.NRGBA {
	if size < 1 {
		size = 1
	}

	target := image.NewNRGBA(image.Rect(0, 0, size, size))
	if background != nil {
		draw.Draw(target, target.Bounds(), image.NewUniform(background), image.Point{}, draw.Src)
	}

	bounds := source.Bounds()
	sourceWidth := bounds.Dx()
	sourceHeight := bounds.Dy()
	if sourceWidth <= 0 || sourceHeight <= 0 {
		return target
	}

	inner := float64(size) * (1 - 2*padding)
	if inner < 1 {
		inner = 1
	}
	scale := math.Min(
		inner/float64(sourceWidth),
		inner/float64(sourceHeight),
	)
	if scale <= 0 {
		return target
	}

	drawWidth := int(math.Round(float64(sourceWidth) * scale))
	drawHeight := int(math.Round(float64(sourceHeight) * scale))
	if drawWidth < 1 {
		drawWidth = 1
	}
	if drawHeight < 1 {
		drawHeight = 1
	}
	x := (size - drawWidth) / 2
	y := (size - drawHeight) / 2
	draw.CatmullRom.Scale(
		target,
		image.Rect(x, y, x+drawWidth, y+drawHeight),
		source,
		bounds,
		draw.Over,
		nil,
	)
	return target
}

func encodeFaviconICO(source image.Image, sizes []int) ([]byte, error) {
	type iconEntry struct {
		size int
		data []byte
	}

	entries := make([]iconEntry, 0, len(sizes))
	for _, size := range sizes {
		if size < 1 || size > 255 {
			continue
		}
		icon := renderFaviconSquare(source, size, nil, 0)
		var data bytes.Buffer
		encoder := png.Encoder{CompressionLevel: faviconPNGCompression}
		if err := encoder.Encode(&data, icon); err != nil {
			return nil, fmt.Errorf("encode ICO frame %d: %w", size, err)
		}
		entries = append(entries, iconEntry{size: size, data: data.Bytes()})
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("no ICO frames were generated")
	}

	var out bytes.Buffer
	writeUint16 := func(value uint16) {
		var data [2]byte
		binary.LittleEndian.PutUint16(data[:], value)
		out.Write(data[:])
	}
	writeUint32 := func(value uint32) {
		var data [4]byte
		binary.LittleEndian.PutUint32(data[:], value)
		out.Write(data[:])
	}

	writeUint16(0) // reserved
	writeUint16(1) // icon resource
	writeUint16(uint16(len(entries)))

	offset := uint32(6 + 16*len(entries))
	for _, entry := range entries {
		out.WriteByte(byte(entry.size))
		out.WriteByte(byte(entry.size))
		out.WriteByte(0) // colour palette
		out.WriteByte(0) // reserved
		writeUint16(1)   // colour planes
		writeUint16(32)  // bits per pixel
		writeUint32(uint32(len(entry.data)))
		writeUint32(offset)
		offset += uint32(len(entry.data))
	}
	for _, entry := range entries {
		out.Write(entry.data)
	}
	return out.Bytes(), nil
}

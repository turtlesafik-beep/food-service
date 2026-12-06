package settings

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	maxSiteLogoBytes       = 20 << 20
	logoNotUploadedMessage = "Сначала загрузите логотип."
)

type Handler struct {
	Service   *Service
	UploadDir string
}

func writeSettingsJSON(w http.ResponseWriter, value SiteSettings) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(value)
}

func writeSettingsError(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrLogoNotUploaded) {
		http.Error(w, logoNotUploadedMessage, http.StatusBadRequest)
		return
	}
	if errors.Is(err, ErrInvalidCurrency) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if errors.Is(err, ErrInvalidContact) ||
		errors.Is(err, ErrTooManyContacts) ||
		errors.Is(err, ErrContactTooLong) ||
		errors.Is(err, ErrInvalidHeroCopy) ||
		errors.Is(err, ErrHeroTextTooLong) ||
		errors.Is(err, ErrInvalidGalleryCopy) ||
		errors.Is(err, ErrGalleryTextTooLong) ||
		errors.Is(err, ErrInvalidCoverageCopy) ||
		errors.Is(err, ErrCoverageTextTooLong) ||
		errors.Is(err, ErrInvalidCoverageZone) ||
		errors.Is(err, ErrTooManyCoverageZones) ||
		errors.Is(err, ErrInvalidSteps) ||
		errors.Is(err, ErrStepsRequired) ||
		errors.Is(err, ErrTooManySteps) ||
		errors.Is(err, ErrStepTextTooLong) ||
		errors.Is(err, ErrInvalidStepsCopy) ||
		errors.Is(err, ErrStepsCopyTextTooLong) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	log.Printf("settings API error: %v", err)
	http.Error(w, "Internal server error", http.StatusInternalServerError)
}

func (h *Handler) uploadDir() string {
	if h.UploadDir != "" {
		return h.UploadDir
	}
	return "data/uploads/dishes"
}

// logoExtension verifies the actual image structure, not only the browser
// supplied MIME type or a spoofable signature. PNG and JPEG are checked by the
// standard decoder; WebP is checked against its RIFF container.
func logoExtension(data []byte) (string, bool) {
	switch http.DetectContentType(data) {
	case "image/jpeg", "image/png":
		config, format, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || config.Width <= 0 || config.Height <= 0 {
			return "", false
		}
		if format == "jpeg" {
			return ".jpg", true
		}
		if format == "png" {
			return ".png", true
		}
		return "", false
	case "image/webp":
		if !validWebP(data) {
			return "", false
		}
		return ".webp", true
	default:
		return "", false
	}
}

// validateSVGUpload checks the browser supplied MIME type and then parses and
// rebuilds the SVG from an explicit allowlist. The MIME header is only a
// compatibility check: the XML content and the sanitized result are what make
// the file safe to store. Multipart clients that send no type or the generic
// application/octet-stream are still accepted because the content is verified.
func validateSVGUpload(data []byte, contentType string) ([]byte, error) {
	if contentType != "" {
		mediaType, _, err := mime.ParseMediaType(contentType)
		if err != nil {
			return nil, fmt.Errorf("%w: некорректный MIME-тип файла", errUnsafeSVG)
		}
		switch strings.ToLower(mediaType) {
		case "image/svg+xml", "application/xml", "text/xml", "application/octet-stream":
		default:
			return nil, fmt.Errorf(
				"%w: MIME-тип %q не соответствует SVG",
				errUnsafeSVG,
				mediaType,
			)
		}
	}

	return sanitizeLogoSVG(data)
}

func validWebP(data []byte) bool {
	if len(data) < 20 ||
		string(data[0:4]) != "RIFF" ||
		string(data[8:12]) != "WEBP" {
		return false
	}

	riffSize := binary.LittleEndian.Uint32(data[4:8])
	if int64(riffSize)+8 > int64(len(data)) {
		return false
	}

	switch string(data[12:16]) {
	case "VP8 ", "VP8L", "VP8X":
	default:
		return false
	}

	chunkSize := binary.LittleEndian.Uint32(data[16:20])
	return int64(chunkSize)+20 <= int64(len(data))
}

// logoFile verifies that a stored site image URL points to a safely named file
// in the same upload directory as dish photos. Logos and the home page photo
// deliberately share this directory and media route.
func (h *Handler) logoFile(logoURL string) (string, bool) {
	if !strings.HasPrefix(logoURL, LogoURLPrefix) {
		return "", false
	}

	rawName := strings.TrimPrefix(logoURL, LogoURLPrefix)
	name := filepath.Base(rawName)
	if name == "" || name == "." || name == ".." || name != rawName ||
		strings.ContainsAny(name, `/\`) {
		return "", false
	}

	return filepath.Join(h.uploadDir(), name), true
}

// sanitizeLogo prevents a stale database reference or a missing file from
// enabling a broken image. The public site then falls back to the plate emoji.
func (h *Handler) sanitizeLogo(value SiteSettings) SiteSettings {
	if value.LogoURL == "" {
		value.ShowLogo = false
		return value
	}

	path, ok := h.logoFile(value.LogoURL)
	if !ok {
		value.LogoURL = ""
		value.ShowLogo = false
		return value
	}

	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		value.LogoURL = ""
		value.ShowLogo = false
	}

	return value
}

// sanitizeHeroPhoto prevents a stale database reference or a missing file from
// enabling a broken image. The public site then falls back to the original
// illustration.
func (h *Handler) sanitizeHeroPhoto(value SiteSettings) SiteSettings {
	if value.HeroPhotoURL == "" {
		return value
	}

	path, ok := h.logoFile(value.HeroPhotoURL)
	if !ok {
		value.HeroPhotoURL = ""
		return value
	}

	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		value.HeroPhotoURL = ""
	}

	return value
}

func (h *Handler) sanitizeAssets(value SiteSettings) SiteSettings {
	return h.sanitizeHeroPhoto(h.sanitizeLogo(value))
}

func (h *Handler) removeLogoFile(logoURL string) {
	path, ok := h.logoFile(logoURL)
	if !ok {
		return
	}

	h.removeFaviconCache(path)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		log.Printf("remove site image %s: %v", path, err)
	}
}

func (h *Handler) GetPublic(w http.ResponseWriter, r *http.Request) {
	value, err := h.Service.Get()
	if err != nil {
		writeSettingsError(w, err)
		return
	}

	// Only the public home page welcome block, the gallery title block and the
	// coverage heading block are localized. The stored values stay untouched,
	// and the admin endpoints keep returning the full "Russian | Spanish"
	// strings.
	value = h.sanitizeAssets(value)
	language := RequestLanguage(r)
	value.HeroCopy = LocalizeHeroCopy(value.HeroCopy, language)
	value.GalleryCopy = LocalizeGalleryCopy(value.GalleryCopy, language)
	value.CoverageCopy = LocalizeCoverageCopy(value.CoverageCopy, language)
	value.StepsCopy = LocalizeStepsCopy(value.StepsCopy, language)
	// The built-in block keeps its historical price-free wording while no
	// administrator steps are saved and prices are hidden.
	if !value.stepsConfigured && !value.ShowPrices {
		value.Steps = LocalizeSteps(DefaultStepsNoPrices, language)
	} else {
		value.Steps = LocalizeSteps(value.Steps, language)
	}

	// The language can come from Accept-Language when no explicit "lang"
	// parameter is present, so shared caches must split the response by it.
	w.Header().Set("Vary", "Accept-Language")
	writeSettingsJSON(w, value)
}

func (h *Handler) GetAdmin(w http.ResponseWriter, r *http.Request) {
	value, err := h.Service.Get()
	if err != nil {
		writeSettingsError(w, err)
		return
	}

	writeSettingsJSON(w, h.sanitizeAssets(value))
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	var input UpdateInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if input.ShowLogo != nil && *input.ShowLogo {
		current, err := h.Service.Get()
		if err != nil {
			writeSettingsError(w, err)
			return
		}
		logoPath, ok := h.logoFile(current.LogoURL)
		if !ok {
			http.Error(w, logoNotUploadedMessage, http.StatusBadRequest)
			return
		}
		if info, err := os.Stat(logoPath); err != nil || info.IsDir() {
			http.Error(w, logoNotUploadedMessage, http.StatusBadRequest)
			return
		}
	}

	value, err := h.Service.Update(input)
	if err != nil {
		writeSettingsError(w, err)
		return
	}

	writeSettingsJSON(w, h.sanitizeAssets(value))
}

// saveSiteImage validates and stores an uploaded site image in the shared
// uploads directory. It is used for both the logo and the home page photo, so
// both keep the existing UPLOAD_DIR, media endpoint and 20 MiB limit. SVG is
// allowed only when allowSVG is true, which is the logo upload path.
func (h *Handler) saveSiteImage(w http.ResponseWriter, r *http.Request, field, noun string, allowSVG bool) (string, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxSiteLogoBytes+(1<<20))

	if err := r.ParseMultipartForm(maxSiteLogoBytes); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			http.Error(w, "Файл слишком большой. Максимум 20 МБ.", http.StatusRequestEntityTooLarge)
			return "", false
		}
		http.Error(w, "Не удалось прочитать файл.", http.StatusBadRequest)
		return "", false
	}

	file, header, err := r.FormFile(field)
	if err != nil {
		http.Error(w, "Файл не выбран.", http.StatusBadRequest)
		return "", false
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxSiteLogoBytes+1))
	if err != nil {
		http.Error(w, "Не удалось прочитать файл.", http.StatusBadRequest)
		return "", false
	}
	if len(data) == 0 {
		http.Error(w, "Файл пустой.", http.StatusBadRequest)
		return "", false
	}
	if len(data) > maxSiteLogoBytes {
		http.Error(w, "Файл слишком большой. Максимум 20 МБ.", http.StatusRequestEntityTooLarge)
		return "", false
	}

	stored := data
	var extension string
	if allowSVG && header != nil && strings.EqualFold(filepath.Ext(header.Filename), ".svg") {
		sanitized, err := validateSVGUpload(data, header.Header.Get("Content-Type"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return "", false
		}
		stored = sanitized
		extension = ".svg"
	} else {
		detected, ok := logoExtension(data)
		if !ok {
			message := "Поддерживаются только PNG, JPG/JPEG и WebP."
			if allowSVG {
				message = "Поддерживаются только PNG, JPG/JPEG, WebP и SVG."
			}
			http.Error(w, message, http.StatusUnsupportedMediaType)
			return "", false
		}
		extension = detected
	}

	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		http.Error(w, "Не удалось сохранить "+noun+".", http.StatusInternalServerError)
		return "", false
	}

	filename := hex.EncodeToString(randomBytes) + extension
	dir := h.uploadDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Printf("create site image dir: %v", err)
		http.Error(w, "Не удалось сохранить "+noun+".", http.StatusInternalServerError)
		return "", false
	}

	fullPath := filepath.Join(dir, filename)
	if err := os.WriteFile(fullPath, stored, 0o644); err != nil {
		log.Printf("write site image: %v", err)
		http.Error(w, "Не удалось сохранить "+noun+".", http.StatusInternalServerError)
		return "", false
	}

	return filename, true
}

func (h *Handler) UploadLogo(w http.ResponseWriter, r *http.Request) {
	filename, ok := h.saveSiteImage(w, r, "logo", "логотип", true)
	if !ok {
		return
	}

	fullPath := filepath.Join(h.uploadDir(), filename)
	logoURL := LogoURLPrefix + filename
	previous, err := h.Service.SetLogo(logoURL)
	if err != nil {
		_ = os.Remove(fullPath)
		writeSettingsError(w, err)
		return
	}

	if previous != "" && previous != logoURL {
		h.removeLogoFile(previous)
	}

	value, err := h.Service.Get()
	if err != nil {
		writeSettingsError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(h.sanitizeAssets(value))
}

func (h *Handler) UploadHeroPhoto(w http.ResponseWriter, r *http.Request) {
	filename, ok := h.saveSiteImage(w, r, "hero_photo", "фотографию", false)
	if !ok {
		return
	}

	fullPath := filepath.Join(h.uploadDir(), filename)
	heroPhotoURL := LogoURLPrefix + filename
	previous, err := h.Service.SetHeroPhoto(heroPhotoURL)
	if err != nil {
		_ = os.Remove(fullPath)
		writeSettingsError(w, err)
		return
	}

	if previous != "" && previous != heroPhotoURL {
		h.removeLogoFile(previous)
	}

	value, err := h.Service.Get()
	if err != nil {
		writeSettingsError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(h.sanitizeAssets(value))
}

func (h *Handler) DeleteLogo(w http.ResponseWriter, r *http.Request) {
	previous, err := h.Service.ClearLogo()
	if err != nil {
		writeSettingsError(w, err)
		return
	}

	h.removeLogoFile(previous)

	value, err := h.Service.Get()
	if err != nil {
		writeSettingsError(w, err)
		return
	}

	writeSettingsJSON(w, h.sanitizeAssets(value))
}

func (h *Handler) DeleteHeroPhoto(w http.ResponseWriter, r *http.Request) {
	previous, err := h.Service.ClearHeroPhoto()
	if err != nil {
		writeSettingsError(w, err)
		return
	}

	h.removeLogoFile(previous)

	value, err := h.Service.Get()
	if err != nil {
		writeSettingsError(w, err)
		return
	}

	writeSettingsJSON(w, h.sanitizeAssets(value))
}

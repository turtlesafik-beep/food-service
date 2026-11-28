package settings

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log"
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

// logoFile verifies that a stored logo URL points to a safely named file in
// the same upload directory as dish photos.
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

func (h *Handler) removeLogoFile(logoURL string) {
	path, ok := h.logoFile(logoURL)
	if !ok {
		return
	}

	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		log.Printf("remove site logo %s: %v", path, err)
	}
}

func (h *Handler) GetPublic(w http.ResponseWriter, r *http.Request) {
	value, err := h.Service.Get()
	if err != nil {
		writeSettingsError(w, err)
		return
	}

	writeSettingsJSON(w, h.sanitizeLogo(value))
}

func (h *Handler) GetAdmin(w http.ResponseWriter, r *http.Request) {
	value, err := h.Service.Get()
	if err != nil {
		writeSettingsError(w, err)
		return
	}

	writeSettingsJSON(w, h.sanitizeLogo(value))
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

	writeSettingsJSON(w, h.sanitizeLogo(value))
}

func (h *Handler) UploadLogo(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxSiteLogoBytes+(1<<20))

	if err := r.ParseMultipartForm(maxSiteLogoBytes); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			http.Error(w, "Файл слишком большой. Максимум 20 МБ.", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Не удалось прочитать файл.", http.StatusBadRequest)
		return
	}

	file, _, err := r.FormFile("logo")
	if err != nil {
		http.Error(w, "Файл не выбран.", http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxSiteLogoBytes+1))
	if err != nil {
		http.Error(w, "Не удалось прочитать файл.", http.StatusBadRequest)
		return
	}
	if len(data) == 0 {
		http.Error(w, "Файл пустой.", http.StatusBadRequest)
		return
	}
	if len(data) > maxSiteLogoBytes {
		http.Error(w, "Файл слишком большой. Максимум 20 МБ.", http.StatusRequestEntityTooLarge)
		return
	}

	extension, ok := logoExtension(data)
	if !ok {
		http.Error(w, "Поддерживаются только PNG, JPG/JPEG и WebP.", http.StatusUnsupportedMediaType)
		return
	}

	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		http.Error(w, "Не удалось сохранить логотип.", http.StatusInternalServerError)
		return
	}

	filename := hex.EncodeToString(randomBytes) + extension
	dir := h.uploadDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Printf("create site logo dir: %v", err)
		http.Error(w, "Не удалось сохранить логотип.", http.StatusInternalServerError)
		return
	}

	fullPath := filepath.Join(dir, filename)
	if err := os.WriteFile(fullPath, data, 0o644); err != nil {
		log.Printf("write site logo: %v", err)
		http.Error(w, "Не удалось сохранить логотип.", http.StatusInternalServerError)
		return
	}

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
	json.NewEncoder(w).Encode(h.sanitizeLogo(value))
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

	writeSettingsJSON(w, h.sanitizeLogo(value))
}

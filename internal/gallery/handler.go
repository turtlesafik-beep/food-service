package gallery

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
	"strconv"
	"strings"
)

const maxGalleryPhotoBytes = 20 << 20

type Handler struct {
	Service   *Service
	UploadDir string
}

type photosResponse struct {
	Photos []Photo `json:"photos"`
}

func (h *Handler) uploadDir() string {
	if h.UploadDir != "" {
		return h.UploadDir
	}
	return filepath.Join("data", "uploads", "gallery")
}

func writePhotos(w http.ResponseWriter, photos []Photo) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(photosResponse{Photos: photos})
}

func writePhoto(w http.ResponseWriter, status int, photo Photo) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(photo)
}

func writeGalleryError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, ErrInvalidDescription), errors.Is(err, ErrInvalidDirection):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		log.Printf("gallery API error: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

func (h *Handler) ListPublic(w http.ResponseWriter, r *http.Request) {
	photos, err := h.Service.List()
	if err != nil {
		writeGalleryError(w, err)
		return
	}

	visible := make([]Photo, 0, len(photos))
	for _, photo := range photos {
		path, ok := h.photoPath(photo.Filename)
		if !ok {
			continue
		}
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			continue
		}
		visible = append(visible, photo)
	}
	writePhotos(w, visible)
}

func (h *Handler) ListAdmin(w http.ResponseWriter, r *http.Request) {
	photos, err := h.Service.List()
	if err != nil {
		writeGalleryError(w, err)
		return
	}

	for i := range photos {
		path, ok := h.photoPath(photos[i].Filename)
		if !ok {
			photos[i].Missing = true
			continue
		}
		info, err := os.Stat(path)
		photos[i].Missing = err != nil || info.IsDir()
	}
	writePhotos(w, photos)
}

// photoPath accepts only a basename with a generated image extension. It is
// used for serving and deleting files, so a compromised database value can
// never escape the gallery directory.
func (h *Handler) photoPath(filename string) (string, bool) {
	name := filepath.Base(filename)
	if name == "" || name == "." || name == ".." || name != filename ||
		strings.ContainsAny(name, `/\`) || !validGalleryFilename(name) {
		return "", false
	}
	return filepath.Join(h.uploadDir(), name), true
}

func validGalleryFilename(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg", ".png", ".webp":
		return true
	default:
		return false
	}
}

// galleryImageExtension validates the file content rather than trusting the
// browser MIME type. PNG/JPEG are decoded by the standard library; WebP is
// checked against its RIFF container. SVG and executable formats are rejected.
func galleryImageExtension(data []byte) (string, bool) {
	switch http.DetectContentType(data) {
	case "image/jpeg", "image/png":
		config, format, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || config.Width <= 0 || config.Height <= 0 {
			return "", false
		}
		switch format {
		case "jpeg":
			return ".jpg", true
		case "png":
			return ".png", true
		default:
			return "", false
		}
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

func parsePhotoID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, ErrNotFound
	}
	return id, nil
}

func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxGalleryPhotoBytes+(1<<20))

	if err := r.ParseMultipartForm(maxGalleryPhotoBytes); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			http.Error(w, "Файл слишком большой. Максимум 20 МБ.", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Не удалось прочитать файл.", http.StatusBadRequest)
		return
	}

	file, _, err := r.FormFile("photo")
	if err != nil {
		http.Error(w, "Файл не выбран.", http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxGalleryPhotoBytes+1))
	if err != nil {
		http.Error(w, "Не удалось прочитать файл.", http.StatusBadRequest)
		return
	}
	if len(data) == 0 {
		http.Error(w, "Файл пустой.", http.StatusBadRequest)
		return
	}
	if len(data) > maxGalleryPhotoBytes {
		http.Error(w, "Файл слишком большой. Максимум 20 МБ.", http.StatusRequestEntityTooLarge)
		return
	}

	description, err := NormalizeDescription(r.FormValue("description"))
	if err != nil {
		writeGalleryError(w, err)
		return
	}

	extension, ok := galleryImageExtension(data)
	if !ok {
		http.Error(w, "Поддерживаются только JPEG, PNG и WebP.", http.StatusUnsupportedMediaType)
		return
	}

	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		http.Error(w, "Не удалось сохранить фотографию.", http.StatusInternalServerError)
		return
	}
	filename := hex.EncodeToString(randomBytes) + extension

	dir := h.uploadDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Printf("create gallery dir: %v", err)
		http.Error(w, "Не удалось сохранить фотографию.", http.StatusInternalServerError)
		return
	}

	fullPath := filepath.Join(dir, filename)
	if err := os.WriteFile(fullPath, data, 0o644); err != nil {
		log.Printf("write gallery photo: %v", err)
		http.Error(w, "Не удалось сохранить фотографию.", http.StatusInternalServerError)
		return
	}

	photo, err := h.Service.Create(filename, description)
	if err != nil {
		_ = os.Remove(fullPath)
		writeGalleryError(w, err)
		return
	}
	writePhoto(w, http.StatusCreated, photo)
}

func (h *Handler) UpdateDescription(w http.ResponseWriter, r *http.Request) {
	id, err := parsePhotoID(r)
	if err != nil {
		writeGalleryError(w, err)
		return
	}

	var input struct {
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	photo, err := h.Service.UpdateDescription(id, input.Description)
	if err != nil {
		writeGalleryError(w, err)
		return
	}
	writePhoto(w, http.StatusOK, photo)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parsePhotoID(r)
	if err != nil {
		writeGalleryError(w, err)
		return
	}

	photo, err := h.Service.Delete(id)
	if err != nil {
		writeGalleryError(w, err)
		return
	}

	if path, ok := h.photoPath(photo.Filename); ok {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			log.Printf("remove gallery photo %s: %v", path, err)
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Move(w http.ResponseWriter, r *http.Request) {
	id, err := parsePhotoID(r)
	if err != nil {
		writeGalleryError(w, err)
		return
	}

	var input struct {
		Direction string `json:"direction"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if err := h.Service.Move(id, input.Direction); err != nil {
		writeGalleryError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ServePhoto(w http.ResponseWriter, r *http.Request) {
	filename := r.PathValue("filename")
	path, ok := h.photoPath(filename)
	if !ok {
		http.NotFound(w, r)
		return
	}

	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFile(w, r, path)
}

package gallery

import (
	"bufio"
	"bytes"
	"context"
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
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
)

const (
	maxGalleryPhotoBytes       = 20 << 20
	maxGalleryVideoBytes       = 30 << 20
	maxGalleryVideoPosterBytes = 20 << 20
	maxGalleryUploadBytes      = maxGalleryVideoBytes + maxGalleryVideoPosterBytes + (2 << 20)
)

type Handler struct {
	Service   *Service
	UploadDir string
	Processor MediaProcessor

	mediaOnce  sync.Once
	mediaSlots chan struct{}

	// removeFile is replaceable in tests to exercise deletion failures.
	removeFile func(string) error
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
	case errors.Is(err, ErrVideoLimit):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, ErrUnsupportedVideo):
		http.Error(w, err.Error(), http.StatusUnsupportedMediaType)
	case errors.Is(err, ErrMediaProcessing):
		log.Printf("gallery media error: %v", err)
		http.Error(w, "Не удалось обработать видео. Попробуйте другой файл.", http.StatusUnprocessableEntity)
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
		if !h.itemFilesExist(photo) {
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
		photos[i].Missing = !h.itemFilesExist(photos[i])
	}
	writePhotos(w, photos)
}

func (h *Handler) itemFilesExist(photo Photo) bool {
	path, ok := h.photoPath(photo.Filename)
	if !ok || !fileExists(path) {
		return false
	}
	if photo.IsVideo() {
		videoPath, ok := h.videoPath(photo.VideoFilename)
		if !ok || !fileExists(videoPath) {
			return false
		}
	}
	return true
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// photoPath accepts only a basename with a generated image extension. It is
// used for serving and deleting files, so a compromised database value can
// never escape the gallery directory.
func (h *Handler) photoPath(filename string) (string, bool) {
	return h.checkedPath(filename, validGalleryFilename)
}

func (h *Handler) videoPath(filename string) (string, bool) {
	return h.checkedPath(filename, validGalleryVideoFilename)
}

func (h *Handler) mediaPath(filename string) (string, bool) {
	return h.checkedPath(filename, validGalleryMediaFilename)
}

func (h *Handler) checkedPath(filename string, valid func(string) bool) (string, bool) {
	name := filepath.Base(filename)
	if name == "" || name == "." || name == ".." || name != filename ||
		strings.ContainsAny(name, `/\`) || !valid(name) {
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

func validGalleryVideoFilename(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".mp4", ".mov":
		return true
	default:
		return false
	}
}

func validGalleryMediaFilename(name string) bool {
	return validGalleryFilename(name) || validGalleryVideoFilename(name)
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
	r.Body = http.MaxBytesReader(w, r.Body, maxGalleryUploadBytes)

	if err := r.ParseMultipartForm(4 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			http.Error(w, "Файл слишком большой. Максимум 30 МБ для видео и 20 МБ для фото.", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Не удалось прочитать файл.", http.StatusBadRequest)
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	file, header, err := r.FormFile("photo")
	if err != nil {
		http.Error(w, "Файл не выбран.", http.StatusBadRequest)
		return
	}
	defer file.Close()

	reader := bufio.NewReader(file)
	head, _ := reader.Peek(512)
	contentType := http.DetectContentType(head)
	isVideo := strings.HasPrefix(contentType, "video/") ||
		(!isGalleryImageContentType(contentType) && validGalleryVideoFilename(header.Filename))

	if isVideo {
		h.uploadVideo(w, r, reader, header.Filename)
		return
	}
	h.uploadPhoto(w, r, reader)
}

func isGalleryImageContentType(contentType string) bool {
	switch contentType {
	case "image/jpeg", "image/png", "image/webp":
		return true
	default:
		return false
	}
}

func (h *Handler) uploadPhoto(w http.ResponseWriter, r *http.Request, reader io.Reader) {
	data, err := io.ReadAll(io.LimitReader(reader, maxGalleryPhotoBytes+1))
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

func (h *Handler) uploadVideo(w http.ResponseWriter, r *http.Request, reader io.Reader, originalName string) {
	if count, err := h.Service.CountVideos(); err != nil {
		writeGalleryError(w, err)
		return
	} else if count >= MaxVideos {
		writeGalleryError(w, ErrVideoLimit)
		return
	}

	description, err := NormalizeDescription(r.FormValue("description"))
	if err != nil {
		writeGalleryError(w, err)
		return
	}

	dir := h.uploadDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Printf("create gallery dir: %v", err)
		http.Error(w, "Не удалось сохранить видео.", http.StatusInternalServerError)
		return
	}

	tempVideo, err := os.CreateTemp(dir, ".upload-video-*")
	if err != nil {
		log.Printf("create gallery video temp: %v", err)
		http.Error(w, "Не удалось сохранить видео.", http.StatusInternalServerError)
		return
	}
	tempVideoPath := tempVideo.Name()
	defer os.Remove(tempVideoPath)

	written, copyErr := io.Copy(tempVideo, io.LimitReader(reader, maxGalleryVideoBytes+1))
	closeErr := tempVideo.Close()
	if copyErr != nil {
		http.Error(w, "Не удалось прочитать видео.", http.StatusBadRequest)
		return
	}
	if closeErr != nil {
		log.Printf("close gallery video temp: %v", closeErr)
		http.Error(w, "Не удалось сохранить видео.", http.StatusInternalServerError)
		return
	}
	if err := os.Chmod(tempVideoPath, 0o644); err != nil {
		log.Printf("chmod gallery video temp: %v", err)
		http.Error(w, "Не удалось сохранить видео.", http.StatusInternalServerError)
		return
	}
	if written == 0 {
		http.Error(w, "Файл пустой.", http.StatusBadRequest)
		return
	}
	if written > maxGalleryVideoBytes {
		http.Error(w, "Видео слишком большое. Максимум 30 МБ.", http.StatusRequestEntityTooLarge)
		return
	}

	processor := h.mediaProcessor()
	release, err := h.acquireMediaSlot(r.Context())
	if err != nil {
		http.Error(w, "Загрузка прервана.", http.StatusRequestTimeout)
		return
	}
	defer release()

	info, err := processor.Probe(r.Context(), tempVideoPath)
	if err != nil {
		writeGalleryError(w, err)
		return
	}

	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		http.Error(w, "Не удалось сохранить видео.", http.StatusInternalServerError)
		return
	}
	base := hex.EncodeToString(randomBytes)
	videoFilename := base + VideoExtension(info, originalName)
	posterFilename := base + ".jpg"

	tempPoster, err := os.CreateTemp(dir, ".upload-poster-*.jpg")
	if err != nil {
		log.Printf("create gallery poster temp: %v", err)
		http.Error(w, "Не удалось сохранить видео.", http.StatusInternalServerError)
		return
	}
	tempPosterPath := tempPoster.Name()
	if err := tempPoster.Close(); err != nil {
		_ = os.Remove(tempPosterPath)
		log.Printf("close gallery poster temp: %v", err)
		http.Error(w, "Не удалось сохранить видео.", http.StatusInternalServerError)
		return
	}
	if err := os.Chmod(tempPosterPath, 0o644); err != nil {
		_ = os.Remove(tempPosterPath)
		log.Printf("chmod gallery poster temp: %v", err)
		http.Error(w, "Не удалось сохранить видео.", http.StatusInternalServerError)
		return
	}
	defer os.Remove(tempPosterPath)

	if err := h.makeVideoPoster(r, processor, tempVideoPath, tempPosterPath); err != nil {
		writeGalleryError(w, err)
		return
	}

	finalVideo := filepath.Join(dir, videoFilename)
	finalPoster := filepath.Join(dir, posterFilename)
	if err := os.Rename(tempVideoPath, finalVideo); err != nil {
		log.Printf("publish gallery video %s: %v", finalVideo, err)
		http.Error(w, "Не удалось сохранить видео.", http.StatusInternalServerError)
		return
	}
	if err := os.Rename(tempPosterPath, finalPoster); err != nil {
		_ = os.Remove(finalVideo)
		log.Printf("publish gallery poster %s: %v", finalPoster, err)
		http.Error(w, "Не удалось сохранить видео.", http.StatusInternalServerError)
		return
	}

	photo, err := h.Service.CreateVideo(posterFilename, videoFilename, description)
	if err != nil {
		_ = os.Remove(finalVideo)
		_ = os.Remove(finalPoster)
		writeGalleryError(w, err)
		return
	}
	writePhoto(w, http.StatusCreated, photo)
}

func (h *Handler) makeVideoPoster(r *http.Request, processor MediaProcessor, videoPath, outputPath string) error {
	posterFile, _, err := r.FormFile("poster")
	if errors.Is(err, http.ErrMissingFile) {
		return processor.MakePoster(r.Context(), videoPath, outputPath)
	}
	if err != nil {
		return fmt.Errorf("%w: не удалось прочитать обложку", ErrMediaProcessing)
	}
	defer posterFile.Close()

	data, err := io.ReadAll(io.LimitReader(posterFile, maxGalleryVideoPosterBytes+1))
	if err != nil {
		return fmt.Errorf("%w: не удалось прочитать обложку", ErrMediaProcessing)
	}
	if len(data) == 0 {
		return fmt.Errorf("%w: пустая обложка", ErrMediaProcessing)
	}
	if len(data) > maxGalleryVideoPosterBytes {
		return fmt.Errorf("%w: обложка больше 20 МБ", ErrMediaProcessing)
	}
	if _, ok := galleryImageExtension(data); !ok {
		return fmt.Errorf("%w: обложка должна быть JPEG, PNG или WebP", ErrMediaProcessing)
	}

	dir := h.uploadDir()
	tempCover, err := os.CreateTemp(dir, ".upload-cover-*")
	if err != nil {
		return fmt.Errorf("%w: не удалось сохранить обложку", ErrMediaProcessing)
	}
	tempCoverPath := tempCover.Name()
	defer os.Remove(tempCoverPath)

	if _, err := tempCover.Write(data); err != nil {
		_ = tempCover.Close()
		return fmt.Errorf("%w: не удалось сохранить обложку", ErrMediaProcessing)
	}
	if err := tempCover.Close(); err != nil {
		return fmt.Errorf("%w: не удалось сохранить обложку", ErrMediaProcessing)
	}
	return processor.MakePoster(r.Context(), tempCoverPath, outputPath)
}

func (h *Handler) mediaProcessor() MediaProcessor {
	if h.Processor != nil {
		return h.Processor
	}
	return &FFmpegProcessor{}
}

func (h *Handler) acquireMediaSlot(ctx context.Context) (func(), error) {
	h.mediaOnce.Do(func() {
		h.mediaSlots = make(chan struct{}, 1)
	})
	select {
	case h.mediaSlots <- struct{}{}:
		return func() { <-h.mediaSlots }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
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

	photo, err := h.Service.Get(id)
	if err != nil {
		writeGalleryError(w, err)
		return
	}

	posterPath, ok := h.photoPath(photo.Filename)
	if !ok {
		log.Printf("gallery: refusing invalid gallery filename for id=%d: %q", photo.ID, photo.Filename)
		http.Error(w, "Не удалось удалить файл: некорректное имя файла.", http.StatusInternalServerError)
		return
	}
	videoPath := ""
	if photo.IsVideo() {
		videoPath, ok = h.videoPath(photo.VideoFilename)
		if !ok {
			log.Printf("gallery: refusing invalid video filename for id=%d: %q", photo.ID, photo.VideoFilename)
			http.Error(w, "Не удалось удалить видео: некорректное имя файла.", http.StatusInternalServerError)
			return
		}
	}

	// Delete heavy files first. If a removal fails, the database row stays and
	// the administrator can retry; a video never disappears from the admin
	// panel while its original file remains orphaned without a reference.
	if videoPath != "" {
		if err := h.removeStoredFile(videoPath); err != nil {
			log.Printf("gallery: remove video id=%d path=%s: %v; retry delete to finish cleanup", photo.ID, videoPath, err)
			http.Error(w, "Не удалось удалить видеофайл. Повторите удаление.", http.StatusInternalServerError)
			return
		}
	}
	if err := h.removeStoredFile(posterPath); err != nil {
		log.Printf("gallery: remove poster/photo id=%d path=%s: %v; retry delete to finish cleanup", photo.ID, posterPath, err)
		http.Error(w, "Не удалось удалить файл галереи. Повторите удаление.", http.StatusInternalServerError)
		return
	}

	if _, err := h.Service.Delete(id); err != nil {
		log.Printf("gallery: delete row id=%d after files were removed: %v", id, err)
		writeGalleryError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) removeStoredFile(path string) error {
	remove := h.removeFile
	if remove == nil {
		remove = os.Remove
	}
	if err := remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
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
	path, ok := h.mediaPath(filename)
	if !ok {
		http.NotFound(w, r)
		return
	}

	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}

	// Minimal container images do not always have /etc/mime.types, so the Go
	// fallback can report application/octet-stream for MOV. Set the expected
	// video MIME explicitly; ServeFile keeps an existing Content-Type.
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".mp4":
		w.Header().Set("Content-Type", "video/mp4")
	case ".mov":
		w.Header().Set("Content-Type", "video/quicktime")
	}

	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFile(w, r, path)
}

type integrityResponse struct {
	Orphans []string `json:"orphans"`
	Missing []string `json:"missing"`
}

// Integrity reports files that are no longer referenced by the database and
// database references whose files are gone. It never deletes anything: an
// administrator must decide what to do with the listed files.
func (h *Handler) Integrity(w http.ResponseWriter, r *http.Request) {
	items, err := h.Service.List()
	if err != nil {
		writeGalleryError(w, err)
		return
	}

	referenced := make(map[string]struct{}, len(items)*2)
	missing := make([]string, 0)
	addMissing := func(name string) {
		if name != "" {
			missing = append(missing, name)
		}
	}

	for _, item := range items {
		referenced[item.Filename] = struct{}{}
		if path, ok := h.photoPath(item.Filename); !ok || !fileExists(path) {
			addMissing(item.Filename)
		}
		if item.IsVideo() {
			referenced[item.VideoFilename] = struct{}{}
			if path, ok := h.videoPath(item.VideoFilename); !ok || !fileExists(path) {
				addMissing(item.VideoFilename)
			}
		}
	}

	entries, err := os.ReadDir(h.uploadDir())
	if err != nil && !os.IsNotExist(err) {
		log.Printf("gallery integrity: read upload dir: %v", err)
		http.Error(w, "Не удалось проверить каталог галереи.", http.StatusInternalServerError)
		return
	}

	orphans := make([]string, 0)
	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		if _, ok := referenced[entry.Name()]; !ok {
			orphans = append(orphans, entry.Name())
		}
	}

	sort.Strings(orphans)
	sort.Strings(missing)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(integrityResponse{Orphans: orphans, Missing: missing})
}

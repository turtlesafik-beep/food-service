package gallery

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type Service struct {
	DB *sql.DB
}

const photoColumns = `id, kind, filename, video_filename, description, created_at, sort_order`

func scanPhoto(scanner interface {
	Scan(dest ...any) error
}) (Photo, error) {
	var (
		photo         Photo
		kind          string
		filename      string
		videoFilename string
		createdAt     string
		sortOrder     int64
		description   string
	)
	if err := scanner.Scan(
		&photo.ID,
		&kind,
		&filename,
		&videoFilename,
		&description,
		&createdAt,
		&sortOrder,
	); err != nil {
		return Photo{}, err
	}

	if kind == "" {
		kind = KindPhoto
	}
	photo.Kind = kind
	photo.Filename = filename
	photo.VideoFilename = videoFilename
	photo.Description = description
	photo.CreatedAt = createdAt
	photo.SortOrder = sortOrder
	photo.URL = URLPrefix + filename
	if photo.IsVideo() {
		photo.PosterURL = photo.URL
		photo.VideoURL = URLPrefix + videoFilename
	}
	return photo, nil
}

// CountVideos returns the number of videos in the gallery. It is used for an
// early rejection; CreateVideo repeats the check inside a write transaction.
func (s *Service) CountVideos() (int, error) {
	var count int
	if err := s.DB.QueryRow(`
		SELECT COUNT(*) FROM gallery_photos WHERE video_filename <> ''
	`).Scan(&count); err != nil {
		return 0, fmt.Errorf("count gallery videos: %w", err)
	}
	return count, nil
}

// List returns every gallery photo in display order. New photos have a smaller
// sort_order, so the newest uploads appear first.
func (s *Service) List() ([]Photo, error) {
	rows, err := s.DB.Query(`
		SELECT ` + photoColumns + `
		FROM gallery_photos
		ORDER BY sort_order ASC, id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list gallery photos: %w", err)
	}
	defer rows.Close()

	photos := make([]Photo, 0)
	for rows.Next() {
		photo, err := scanPhoto(rows)
		if err != nil {
			return nil, fmt.Errorf("scan gallery photo: %w", err)
		}
		photos = append(photos, photo)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate gallery photos: %w", err)
	}
	return photos, nil
}

// Get returns one gallery item by id.
func (s *Service) Get(id int64) (Photo, error) {
	return s.get(id)
}

func (s *Service) get(id int64) (Photo, error) {
	photo, err := scanPhoto(s.DB.QueryRow(`
		SELECT `+photoColumns+`
		FROM gallery_photos
		WHERE id = ?
	`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Photo{}, ErrNotFound
	}
	if err != nil {
		return Photo{}, fmt.Errorf("get gallery photo: %w", err)
	}
	return photo, nil
}

// Create stores metadata for a file that has already been validated and
// written by the handler. The new photo is placed before every existing one.
func (s *Service) Create(filename, description string) (Photo, error) {
	description, err := NormalizeDescription(description)
	if err != nil {
		return Photo{}, err
	}

	tx, err := s.DB.Begin()
	if err != nil {
		return Photo{}, fmt.Errorf("begin gallery insert: %w", err)
	}
	defer tx.Rollback()

	var minOrder sql.NullInt64
	if err := tx.QueryRow(`SELECT MIN(sort_order) FROM gallery_photos`).Scan(&minOrder); err != nil {
		return Photo{}, fmt.Errorf("read gallery order: %w", err)
	}

	order := int64(0)
	if minOrder.Valid {
		order = minOrder.Int64 - 1
	}

	result, err := tx.Exec(`
		INSERT INTO gallery_photos (kind, filename, video_filename, description, sort_order)
		VALUES (?, ?, '', ?, ?)
	`, KindPhoto, filename, description, order)
	if err != nil {
		return Photo{}, fmt.Errorf("insert gallery photo: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Photo{}, fmt.Errorf("read gallery photo id: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return Photo{}, fmt.Errorf("commit gallery photo: %w", err)
	}
	return s.get(id)
}

// CreateVideo stores a video together with the poster that is already written
// on disk. The video limit is checked and the row inserted under BEGIN
// IMMEDIATE, so concurrent uploads cannot exceed MaxVideos.
func (s *Service) CreateVideo(posterFilename, videoFilename, description string) (Photo, error) {
	description, err := NormalizeDescription(description)
	if err != nil {
		return Photo{}, err
	}

	ctx := context.Background()
	conn, err := s.DB.Conn(ctx)
	if err != nil {
		return Photo{}, fmt.Errorf("get gallery video connection: %w", err)
	}
	defer conn.Close()

	if _, err := conn.ExecContext(ctx, `BEGIN IMMEDIATE`); err != nil {
		return Photo{}, fmt.Errorf("begin gallery video insert: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_, _ = conn.ExecContext(context.Background(), `ROLLBACK`)
		}
	}()

	var videoCount int
	if err := conn.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM gallery_photos WHERE video_filename <> ''
	`).Scan(&videoCount); err != nil {
		return Photo{}, fmt.Errorf("count gallery videos: %w", err)
	}
	if videoCount >= MaxVideos {
		return Photo{}, ErrVideoLimit
	}

	var minOrder sql.NullInt64
	if err := conn.QueryRowContext(ctx, `SELECT MIN(sort_order) FROM gallery_photos`).Scan(&minOrder); err != nil {
		return Photo{}, fmt.Errorf("read gallery order: %w", err)
	}
	order := int64(0)
	if minOrder.Valid {
		order = minOrder.Int64 - 1
	}

	result, err := conn.ExecContext(ctx, `
		INSERT INTO gallery_photos (kind, filename, video_filename, description, sort_order)
		VALUES (?, ?, ?, ?, ?)
	`, KindVideo, posterFilename, videoFilename, description, order)
	if err != nil {
		return Photo{}, fmt.Errorf("insert gallery video: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Photo{}, fmt.Errorf("read gallery video id: %w", err)
	}

	if _, err := conn.ExecContext(ctx, `COMMIT`); err != nil {
		return Photo{}, fmt.Errorf("commit gallery video: %w", err)
	}
	committed = true

	return s.get(id)
}

// UpdateDescription sets the caption. An empty value removes the description
// without touching the photo itself.
func (s *Service) UpdateDescription(id int64, description string) (Photo, error) {
	description, err := NormalizeDescription(description)
	if err != nil {
		return Photo{}, err
	}

	result, err := s.DB.Exec(`
		UPDATE gallery_photos
		SET description = ?
		WHERE id = ?
	`, description, id)
	if err != nil {
		return Photo{}, fmt.Errorf("update gallery description: %w", err)
	}
	if affected, err := result.RowsAffected(); err != nil {
		return Photo{}, fmt.Errorf("read updated gallery rows: %w", err)
	} else if affected == 0 {
		return Photo{}, ErrNotFound
	}
	return s.get(id)
}

// Delete removes the database row and returns it so the handler can remove the
// file. A missing file is not an error.
func (s *Service) Delete(id int64) (Photo, error) {
	photo, err := s.get(id)
	if err != nil {
		return Photo{}, err
	}
	if _, err := s.DB.Exec(`DELETE FROM gallery_photos WHERE id = ?`, id); err != nil {
		return Photo{}, fmt.Errorf("delete gallery photo: %w", err)
	}
	return photo, nil
}

// Move swaps a photo with its visible neighbour and renumbers the whole list.
// Renumbering keeps the order deterministic even if old rows share a value.
func (s *Service) Move(id int64, direction string) error {
	if direction != DirectionUp && direction != DirectionDown {
		return ErrInvalidDirection
	}

	tx, err := s.DB.Begin()
	if err != nil {
		return fmt.Errorf("begin gallery reorder: %w", err)
	}
	defer tx.Rollback()

	rows, err := tx.Query(`
		SELECT id
		FROM gallery_photos
		ORDER BY sort_order ASC, id ASC
	`)
	if err != nil {
		return fmt.Errorf("read gallery order: %w", err)
	}
	var ids []int64
	for rows.Next() {
		var current int64
		if err := rows.Scan(&current); err != nil {
			rows.Close()
			return fmt.Errorf("scan gallery order: %w", err)
		}
		ids = append(ids, current)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("iterate gallery order: %w", err)
	}
	rows.Close()

	index := -1
	for i, current := range ids {
		if current == id {
			index = i
			break
		}
	}
	if index < 0 {
		return ErrNotFound
	}

	target := index - 1
	if direction == DirectionDown {
		target = index + 1
	}
	if target < 0 || target >= len(ids) {
		return nil
	}

	ids[index], ids[target] = ids[target], ids[index]
	for position, current := range ids {
		if _, err := tx.Exec(
			`UPDATE gallery_photos SET sort_order = ? WHERE id = ?`,
			position, current,
		); err != nil {
			return fmt.Errorf("save gallery order: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit gallery order: %w", err)
	}
	return nil
}

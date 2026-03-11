package attachment

import (
	"database/sql"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/lightnote/app/internal/auth"
	"github.com/lightnote/app/internal/logger"
)

const maxUploadBytes = 10 << 20 // 10MB

var allowedTypes = map[string]bool{
	"image/jpeg": true, "image/png": true, "image/gif": true, "image/webp": true,
}

type Service struct {
	DB        *sql.DB
	UploadDir string
}

func (s *Service) Upload(w http.ResponseWriter, r *http.Request) {
	claims := auth.UserFromContext(r.Context())
	if claims == nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	noteID := r.PathValue("id")
	if noteID == "" {
		http.Error(w, `{"error":"note id required"}`, http.StatusBadRequest)
		return
	}
	var ok bool
	if err := s.DB.QueryRow("SELECT 1 FROM notes WHERE id = ? AND user_id = ?", noteID, claims.UserID).Scan(&ok); err == sql.ErrNoRows || !ok {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	if r.ContentLength > maxUploadBytes {
		http.Error(w, `{"error":"file too large"}`, http.StatusBadRequest)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes)
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, `{"error":"missing file"}`, http.StatusBadRequest)
		return
	}
	defer file.Close()
	ct := header.Header.Get("Content-Type")
	if ct == "" {
		ct = "application/octet-stream"
	}
	if !allowedTypes[ct] {
		http.Error(w, `{"error":"unsupported type, use image only"}`, http.StatusBadRequest)
		return
	}
	ext := map[string]string{
		"image/jpeg": ".jpg", "image/png": ".png", "image/gif": ".gif", "image/webp": ".webp",
	}[ct]
	if ext == "" {
		ext = ".bin"
	}
	id := uuid.New().String()
	dir := filepath.Join(s.UploadDir, claims.UserID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		logger.Error.Printf("attachment upload mkdir err=%v", err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	relPath := filepath.Join(claims.UserID, id+ext)
	storagePath := filepath.Join(dir, id+ext)
	f, err := os.Create(storagePath)
	if err != nil {
		logger.Error.Printf("attachment upload create err=%v", err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	defer f.Close()
	if _, err := io.Copy(f, file); err != nil {
		os.Remove(storagePath)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	_, err = s.DB.Exec(
		"INSERT INTO attachments (id, user_id, note_id, file_name, storage_path, content_type) VALUES (?, ?, ?, ?, ?, ?)",
		id, claims.UserID, noteID, header.Filename, relPath, ct,
	)
	if err != nil {
		os.Remove(storagePath)
		logger.Error.Printf("attachment upload db err=%v", err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	logger.Info.Printf("attachment upload success id=%s note_id=%s user_id=%s", id, noteID, claims.UserID)
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"id":"` + id + `","url":"/api/attachments/` + id + `"}`))
}

func (s *Service) Get(w http.ResponseWriter, r *http.Request) {
	claims := auth.UserFromContext(r.Context())
	if claims == nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	var storagePath, contentType string
	err := s.DB.QueryRow(
		"SELECT storage_path, content_type FROM attachments WHERE id = ? AND user_id = ?",
		id, claims.UserID,
	).Scan(&storagePath, &contentType)
	if err == sql.ErrNoRows {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	if err != nil {
		logger.Error.Printf("attachment get db err=%v", err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	storagePath = filepath.Join(s.UploadDir, storagePath)
	if !strings.HasPrefix(filepath.Clean(storagePath), filepath.Clean(s.UploadDir)) {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	f, err := os.Open(storagePath)
	if err != nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "private, max-age=3600")
	io.Copy(w, f)
}

package public

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/lightnote/app/internal/logger"
)

type Service struct {
	DB *sql.DB
}

// PublicNoteMeta 公开笔记列表项
type PublicNoteMeta struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	UpdatedAt string `json:"updated_at"`
}

// ListByUsername 按用户名返回其公开笔记列表（无需登录）
func (s *Service) ListByUsername(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("username")
	if username == "" {
		http.Error(w, `{"error":"username required"}`, http.StatusBadRequest)
		return
	}
	var userID string
	if err := s.DB.QueryRow("SELECT id FROM users WHERE username = ?", username).Scan(&userID); err == sql.ErrNoRows {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	} else if err != nil {
		logger.Error.Printf("public list user_error username=%s err=%v", username, err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	rows, err := s.DB.Query(`
		SELECT n.id, p.title, p.updated_at
		FROM notes n
		INNER JOIN note_public_content p ON p.note_id = n.id
		WHERE n.user_id = ? AND n.is_public = 1
		ORDER BY p.updated_at DESC
	`, userID)
	if err != nil {
		logger.Error.Printf("public list db_error username=%s err=%v", username, err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var list []PublicNoteMeta
	for rows.Next() {
		var id, title, updatedAt string
		if err := rows.Scan(&id, &title, &updatedAt); err != nil {
			continue
		}
		list = append(list, PublicNoteMeta{ID: id, Title: title, UpdatedAt: updatedAt})
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"username": username, "notes": list})
}

// GetNote 返回单篇公开笔记正文（无需登录）
func (s *Service) GetNote(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	var title, body, updatedAt string
	err := s.DB.QueryRow(`
		SELECT p.title, p.body, p.updated_at
		FROM note_public_content p
		INNER JOIN notes n ON n.id = p.note_id AND n.is_public = 1
		WHERE p.note_id = ?
	`, id).Scan(&title, &body, &updatedAt)
	if err == sql.ErrNoRows {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	if err != nil {
		logger.Error.Printf("public get db_error note_id=%s err=%v", id, err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"id":         id,
		"title":      title,
		"body":       body,
		"updated_at": updatedAt,
	})
}

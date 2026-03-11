package note

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/lightnote/app/internal/auth"
	"github.com/lightnote/app/internal/encrypt"
	"github.com/lightnote/app/internal/logger"
)

type Service struct {
	DB *sql.DB
}

type NoteMeta struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	IsPublic  bool   `json:"is_public"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type NoteBody struct {
	NoteMeta
	Body string `json:"body"`
}

type CreateRequest struct {
	Title    string `json:"title"`
	Body     string `json:"body"`
	IsPublic bool   `json:"is_public"`
}

type UpdateRequest struct {
	Title    *string `json:"title"`
	Body     *string `json:"body"`
	IsPublic *bool   `json:"is_public"`
}

func (s *Service) List(w http.ResponseWriter, r *http.Request) {
	claims := auth.UserFromContext(r.Context())
	key := auth.DataKeyFromContext(r.Context())
	if claims == nil || len(key) == 0 {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	rows, err := s.DB.Query(
		"SELECT id, title_ciphertext, body_ciphertext, is_public, created_at, updated_at FROM notes WHERE user_id = ? ORDER BY updated_at DESC",
		claims.UserID,
	)
	if err != nil {
		logger.Error.Printf("note list db_error user_id=%s err=%v", claims.UserID, err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var list []NoteMeta
	for rows.Next() {
		var id, titleCt, bodyCt, createdAt, updatedAt string
		var isPublic int
		if err := rows.Scan(&id, &titleCt, &bodyCt, &isPublic, &createdAt, &updatedAt); err != nil {
			continue
		}
		title, err := decryptField(titleCt, key)
		if err != nil {
			logger.Warn.Printf("note list decrypt_title note_id=%s err=%v", id, err)
			title = "(无法解密)"
		}
		list = append(list, NoteMeta{
			ID:        id,
			Title:     title,
			IsPublic:   isPublic != 0,
			CreatedAt:  createdAt,
			UpdatedAt:  updatedAt,
		})
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"notes": list})
}

func (s *Service) Create(w http.ResponseWriter, r *http.Request) {
	claims := auth.UserFromContext(r.Context())
	key := auth.DataKeyFromContext(r.Context())
	if claims == nil || len(key) == 0 {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	var req CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
		return
	}
	titleCt, err := encryptField(req.Title, key)
	if err != nil {
		logger.Error.Printf("note create encrypt_title err=%v", err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	bodyCt, err := encryptField(req.Body, key)
	if err != nil {
		logger.Error.Printf("note create encrypt_body err=%v", err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	id := uuid.New().String()
	isPublic := 0
	if req.IsPublic {
		isPublic = 1
	}
	_, err = s.DB.Exec(
		"INSERT INTO notes (id, user_id, title_ciphertext, body_ciphertext, is_public) VALUES (?, ?, ?, ?, ?)",
		id, claims.UserID, titleCt, bodyCt, isPublic,
	)
	if err != nil {
		logger.Error.Printf("note create db_error user_id=%s err=%v", claims.UserID, err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	if versionKey, err := NewVersionKey(); err == nil {
		_, _ = s.DB.Exec(
			"INSERT INTO note_history (note_id, version_key, title_ciphertext, body_ciphertext) VALUES (?, ?, ?, ?)",
			id, versionKey, titleCt, bodyCt,
		)
	}
	var createdAt, updatedAt string
	_ = s.DB.QueryRow("SELECT created_at, updated_at FROM notes WHERE id = ?", id).Scan(&createdAt, &updatedAt)
	logger.Info.Printf("note create success note_id=%s user_id=%s", id, claims.UserID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"id":         id,
		"is_public": req.IsPublic,
		"created_at": createdAt,
		"updated_at": updatedAt,
	})
}

func (s *Service) Get(w http.ResponseWriter, r *http.Request) {
	claims := auth.UserFromContext(r.Context())
	key := auth.DataKeyFromContext(r.Context())
	if claims == nil || len(key) == 0 {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, `{"error":"note id required"}`, http.StatusBadRequest)
		return
	}
	var titleCt, bodyCt, createdAt, updatedAt string
	var isPublic int
	err := s.DB.QueryRow(
		"SELECT title_ciphertext, body_ciphertext, is_public, created_at, updated_at FROM notes WHERE id = ? AND user_id = ?",
		id, claims.UserID,
	).Scan(&titleCt, &bodyCt, &isPublic, &createdAt, &updatedAt)
	if err == sql.ErrNoRows {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	if err != nil {
		logger.Error.Printf("note get db_error note_id=%s err=%v", id, err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	title, err := decryptField(titleCt, key)
	if err != nil {
		http.Error(w, `{"error":"decrypt failed"}`, http.StatusInternalServerError)
		return
	}
	body, err := decryptField(bodyCt, key)
	if err != nil {
		http.Error(w, `{"error":"decrypt failed"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(NoteBody{
		NoteMeta: NoteMeta{ID: id, Title: title, IsPublic: isPublic != 0, CreatedAt: createdAt, UpdatedAt: updatedAt},
		Body:     body,
	})
}

func (s *Service) Update(w http.ResponseWriter, r *http.Request) {
	claims := auth.UserFromContext(r.Context())
	key := auth.DataKeyFromContext(r.Context())
	if claims == nil || len(key) == 0 {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, `{"error":"note id required"}`, http.StatusBadRequest)
		return
	}
	var req UpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
		return
	}
	var titleCt, bodyCt string
	var isPublic int
	err := s.DB.QueryRow(
		"SELECT title_ciphertext, body_ciphertext, is_public FROM notes WHERE id = ? AND user_id = ?",
		id, claims.UserID,
	).Scan(&titleCt, &bodyCt, &isPublic)
	if err == sql.ErrNoRows {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	if err != nil {
		logger.Error.Printf("note update db_error note_id=%s err=%v", id, err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	if req.Title != nil {
		var err error
		titleCt, err = encryptField(*req.Title, key)
		if err != nil {
			http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
			return
		}
	}
	if req.Body != nil {
		var err error
		bodyCt, err = encryptField(*req.Body, key)
		if err != nil {
			http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
			return
		}
	}
	if req.IsPublic != nil {
		if *req.IsPublic {
			isPublic = 1
		} else {
			isPublic = 0
			_, _ = s.DB.Exec("DELETE FROM note_public_content WHERE note_id = ?", id)
		}
	}
	_, err = s.DB.Exec(
		"UPDATE notes SET title_ciphertext = ?, body_ciphertext = ?, is_public = ?, updated_at = datetime('now') WHERE id = ? AND user_id = ?",
		titleCt, bodyCt, isPublic, id, claims.UserID,
	)
	if err != nil {
		logger.Error.Printf("note update db_error note_id=%s err=%v", id, err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	if versionKey, err := NewVersionKey(); err == nil {
		_, _ = s.DB.Exec(
			"INSERT INTO note_history (note_id, version_key, title_ciphertext, body_ciphertext) VALUES (?, ?, ?, ?)",
			id, versionKey, titleCt, bodyCt,
		)
	}
	logger.Info.Printf("note update success note_id=%s user_id=%s", id, claims.UserID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"id": id})
}

// PublishRequest 发布为公开（写入明文副本供未登录用户浏览）
type PublishRequest struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (s *Service) Publish(w http.ResponseWriter, r *http.Request) {
	claims := auth.UserFromContext(r.Context())
	if claims == nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, `{"error":"note id required"}`, http.StatusBadRequest)
		return
	}
	var req PublishRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
		return
	}
	var isPublic int
	if err := s.DB.QueryRow("SELECT is_public FROM notes WHERE id = ? AND user_id = ?", id, claims.UserID).Scan(&isPublic); err == sql.ErrNoRows {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	_, err := s.DB.Exec(
		`INSERT INTO note_public_content (note_id, title, body, updated_at) VALUES (?, ?, ?, datetime('now'))
		 ON CONFLICT(note_id) DO UPDATE SET title=excluded.title, body=excluded.body, updated_at=excluded.updated_at`,
		id, req.Title, req.Body,
	)
	if err != nil {
		logger.Error.Printf("note publish db_error note_id=%s err=%v", id, err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	logger.Info.Printf("note publish success note_id=%s user_id=%s", id, claims.UserID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"id": id})
}

func (s *Service) Delete(w http.ResponseWriter, r *http.Request) {
	claims := auth.UserFromContext(r.Context())
	if claims == nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, `{"error":"note id required"}`, http.StatusBadRequest)
		return
	}
	_, _ = s.DB.Exec("DELETE FROM note_public_content WHERE note_id = ?", id)
	res, err := s.DB.Exec("DELETE FROM notes WHERE id = ? AND user_id = ?", id, claims.UserID)
	if err != nil {
		logger.Error.Printf("note delete db_error note_id=%s err=%v", id, err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	logger.Info.Printf("note delete success note_id=%s user_id=%s", id, claims.UserID)
	w.WriteHeader(http.StatusNoContent)
}

func encryptField(s string, key []byte) (string, error) {
	return encrypt.Encrypt([]byte(s), key)
}

func decryptField(b64 string, key []byte) (string, error) {
	b, err := encrypt.Decrypt(b64, key)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

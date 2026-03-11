package note

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/lightnote/app/internal/auth"
	"github.com/lightnote/app/internal/logger"
)

// HistoryEntry 历史版本摘要（列表用）
type HistoryEntry struct {
	Key       string `json:"key"`
	CreatedAt string `json:"created_at"`
}

// ListHistory 返回某笔记的历史版本列表（按时间倒序）
func (s *Service) ListHistory(w http.ResponseWriter, r *http.Request) {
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
	var exists int
	if err := s.DB.QueryRow("SELECT 1 FROM notes WHERE id = ? AND user_id = ?", id, claims.UserID).Scan(&exists); err == sql.ErrNoRows {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	rows, err := s.DB.Query(
		"SELECT version_key, created_at FROM note_history WHERE note_id = ? ORDER BY created_at DESC LIMIT 200",
		id,
	)
	if err != nil {
		logger.Error.Printf("note history list db_error note_id=%s err=%v", id, err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var list []HistoryEntry
	for rows.Next() {
		var key, createdAt string
		if err := rows.Scan(&key, &createdAt); err != nil {
			continue
		}
		list = append(list, HistoryEntry{Key: key, CreatedAt: createdAt})
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"history": list})
}

// GetHistory 按 key 返回该版本的笔记内容（解密后）
func (s *Service) GetHistory(w http.ResponseWriter, r *http.Request) {
	claims := auth.UserFromContext(r.Context())
	key := auth.DataKeyFromContext(r.Context())
	if claims == nil || len(key) == 0 {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	id := r.PathValue("id")
	versionKey := r.PathValue("key")
	if id == "" || versionKey == "" {
		http.Error(w, `{"error":"note id and key required"}`, http.StatusBadRequest)
		return
	}
	var titleCt, bodyCt, createdAt string
	err := s.DB.QueryRow(
		"SELECT nh.title_ciphertext, nh.body_ciphertext, nh.created_at FROM note_history nh INNER JOIN notes n ON n.id = nh.note_id WHERE nh.note_id = ? AND nh.version_key = ? AND n.user_id = ?",
		id, versionKey, claims.UserID,
	).Scan(&titleCt, &bodyCt, &createdAt)
	if err == sql.ErrNoRows {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	if err != nil {
		logger.Error.Printf("note history get db_error note_id=%s key=%s err=%v", id, versionKey, err)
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
	json.NewEncoder(w).Encode(map[string]any{
		"key":        versionKey,
		"title":     title,
		"body":      body,
		"created_at": createdAt,
	})
}

// RevertRequest 回滚请求体
type RevertRequest struct {
	Key string `json:"key"`
}

// Revert 将笔记恢复为指定历史版本（写入当前内容为密文并更新 note 表）
func (s *Service) Revert(w http.ResponseWriter, r *http.Request) {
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
	var req RevertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Key == "" {
		http.Error(w, `{"error":"body must include key"}`, http.StatusBadRequest)
		return
	}
	var titleCt, bodyCt string
	err := s.DB.QueryRow(
		"SELECT nh.title_ciphertext, nh.body_ciphertext FROM note_history nh INNER JOIN notes n ON n.id = nh.note_id WHERE nh.note_id = ? AND nh.version_key = ? AND n.user_id = ?",
		id, req.Key, claims.UserID,
	).Scan(&titleCt, &bodyCt)
	if err == sql.ErrNoRows {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	if err != nil {
		logger.Error.Printf("note revert db_error note_id=%s key=%s err=%v", id, req.Key, err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	_, err = s.DB.Exec(
		"UPDATE notes SET title_ciphertext = ?, body_ciphertext = ?, updated_at = datetime('now') WHERE id = ? AND user_id = ?",
		titleCt, bodyCt, id, claims.UserID,
	)
	if err != nil {
		logger.Error.Printf("note revert update_error note_id=%s err=%v", id, err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	versionKey, _ := NewVersionKey()
	_, _ = s.DB.Exec(
		"INSERT INTO note_history (note_id, version_key, title_ciphertext, body_ciphertext) VALUES (?, ?, ?, ?)",
		id, versionKey, titleCt, bodyCt,
	)
	logger.Info.Printf("note revert success note_id=%s to_key=%s user_id=%s", id, req.Key, claims.UserID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"id": id})
}

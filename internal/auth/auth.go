package auth

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/lightnote/app/internal/logger"
)

type User struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
	CreatedAt    string `json:"created_at"`
}

type Service struct {
	DB        *sql.DB
	JWTSecret string
}

type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token    string `json:"token"`
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	DataKey  string `json:"data_key"` // 用于笔记加解密的密钥（base64），仅登录时返回，前端需妥善保管
}

func (s *Service) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Warn.Printf("auth register invalid_body username=%s", req.Username)
		http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
		return
	}
	if req.Username == "" || len(req.Password) < 6 {
		logger.Warn.Printf("auth register validation_fail username=%s", req.Username)
		http.Error(w, `{"error":"username required, password at least 6 chars"}`, http.StatusBadRequest)
		return
	}
	hash, err := HashPassword(req.Password)
	if err != nil {
		logger.Error.Printf("auth register hash_error username=%s err=%v", req.Username, err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	salt, err := NewSalt()
	if err != nil {
		logger.Error.Printf("auth register salt_error username=%s err=%v", req.Username, err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	id := uuid.New().String()
	_, err = s.DB.Exec(
		"INSERT INTO users (id, username, password_hash, salt) VALUES (?, ?, ?, ?)",
		id, req.Username, hash, salt,
	)
	if err != nil {
		if isUniqueErr(err) {
			logger.Info.Printf("auth register conflict username=%s", req.Username)
			http.Error(w, `{"error":"username already exists"}`, http.StatusConflict)
			return
		}
		logger.Error.Printf("auth register db_error username=%s err=%v", req.Username, err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	dataKey, _ := DataKeyBase64(req.Password, salt)
	token, _ := NewToken(id, req.Username, s.JWTSecret)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(AuthResponse{Token: token, UserID: id, Username: req.Username, DataKey: dataKey})
	logger.Info.Printf("auth register success user_id=%s username=%s", id, req.Username)
}

func (s *Service) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Warn.Printf("auth login invalid_body username=%s", req.Username)
		http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
		return
	}
	var id, hash, salt string
	err := s.DB.QueryRow("SELECT id, password_hash, COALESCE(salt, '') FROM users WHERE username = ?", req.Username).Scan(&id, &hash, &salt)
	if err == sql.ErrNoRows || !CheckPassword(hash, req.Password) {
		logger.Info.Printf("auth login fail username=%s reason=invalid_credentials", req.Username)
		http.Error(w, `{"error":"invalid username or password"}`, http.StatusUnauthorized)
		return
	}
	if err != nil {
		logger.Error.Printf("auth login db_error username=%s err=%v", req.Username, err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	if salt == "" {
		salt, err = NewSalt()
		if err != nil {
			logger.Error.Printf("auth login salt_error user_id=%s err=%v", id, err)
			http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
			return
		}
		_, _ = s.DB.Exec("UPDATE users SET salt = ? WHERE id = ?", salt, id)
		logger.Info.Printf("auth login backfill_salt user_id=%s", id)
	}
	dataKey, _ := DataKeyBase64(req.Password, salt)
	token, _ := NewToken(id, req.Username, s.JWTSecret)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(AuthResponse{Token: token, UserID: id, Username: req.Username, DataKey: dataKey})
	logger.Info.Printf("auth login success user_id=%s username=%s", id, req.Username)
}

func isUniqueErr(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE")
}

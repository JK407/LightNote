package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/lightnote/app/internal/encrypt"
	"github.com/lightnote/app/internal/logger"
)

type contextKey string

const (
	UserContextKey   contextKey = "user"
	DataKeyContextKey contextKey = "data_key"
)

func (s *Service) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
			logger.Warn.Printf("auth required missing_token path=%s", r.URL.Path)
			http.Error(w, `{"error":"missing or invalid authorization"}`, http.StatusUnauthorized)
			return
		}
		token := strings.TrimPrefix(auth, "Bearer ")
		claims, err := ParseToken(token, s.JWTSecret)
		if err != nil {
			logger.Warn.Printf("auth required invalid_token path=%s err=%v", r.URL.Path, err)
			http.Error(w, `{"error":"invalid token"}`, http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), UserContextKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

// RequireAuthWithDataKey 在 RequireAuth 基础上要求请求头 X-Data-Key（base64），并将解码后的密钥放入 context
func (s *Service) RequireAuthWithDataKey(next http.HandlerFunc) http.HandlerFunc {
	return s.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		keyB64 := r.Header.Get("X-Data-Key")
		if keyB64 == "" {
			logger.Warn.Printf("auth data_key missing path=%s", r.URL.Path)
			http.Error(w, `{"error":"missing X-Data-Key header"}`, http.StatusBadRequest)
			return
		}
		key, err := encrypt.KeyFromBase64(keyB64)
		if err != nil {
			logger.Warn.Printf("auth data_key invalid path=%s err=%v", r.URL.Path, err)
			http.Error(w, `{"error":"invalid X-Data-Key"}`, http.StatusBadRequest)
			return
		}
		ctx := context.WithValue(r.Context(), DataKeyContextKey, key)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func UserFromContext(ctx context.Context) *Claims {
	c, _ := ctx.Value(UserContextKey).(*Claims)
	return c
}

func DataKeyFromContext(ctx context.Context) []byte {
	k, _ := ctx.Value(DataKeyContextKey).([]byte)
	return k
}

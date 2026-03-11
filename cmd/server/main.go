package main

import (
	"io"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/lightnote/app/internal/attachment"
	"github.com/lightnote/app/internal/auth"
	"github.com/lightnote/app/internal/config"
	"github.com/lightnote/app/internal/db"
	"github.com/lightnote/app/internal/logger"
	"github.com/lightnote/app/internal/note"
	"github.com/lightnote/app/internal/public"
)

func main() {
	cfg := config.Load()
	logger.Info.Printf("config loaded port=%d db=%s allow_signup=%v", cfg.HTTPPort, cfg.DBPath, cfg.AllowSignup)
	database, err := db.Open(cfg.DBPath)
	if err != nil {
		logger.Error.Printf("db open failed path=%s err=%v", cfg.DBPath, err)
		log.Fatal("db open:", err)
	}
	defer database.Close()
	logger.Info.Printf("database opened path=%s", cfg.DBPath)

	authSvc := &auth.Service{DB: database, JWTSecret: cfg.JWTSecret}
	noteSvc := &note.Service{DB: database}
	uploadDir := filepath.Join(cfg.DataDir, "uploads")
	attachSvc := &attachment.Service{DB: database, UploadDir: uploadDir}
	publicSvc := &public.Service{DB: database}

	mux := http.NewServeMux()

	// 认证（无需登录）
	mux.HandleFunc("POST /api/auth/register", authSvc.Register)
	mux.HandleFunc("POST /api/auth/login", authSvc.Login)

	// 需要登录的接口
	mux.HandleFunc("GET /api/me", authSvc.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		claims := auth.UserFromContext(r.Context())
		if claims == nil {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"user_id":"` + claims.UserID + `","username":"` + claims.Username + `"}`))
	}))

	// 笔记 CRUD（需登录 + X-Data-Key 头）
	mux.HandleFunc("GET /api/notes", authSvc.RequireAuthWithDataKey(noteSvc.List))
	mux.HandleFunc("POST /api/notes", authSvc.RequireAuthWithDataKey(noteSvc.Create))
	mux.HandleFunc("GET /api/notes/{id}", authSvc.RequireAuthWithDataKey(noteSvc.Get))
	mux.HandleFunc("PUT /api/notes/{id}", authSvc.RequireAuthWithDataKey(noteSvc.Update))
	mux.HandleFunc("DELETE /api/notes/{id}", authSvc.RequireAuth(noteSvc.Delete))

	// 笔记历史（需登录；列表不需 key，按 key 查看/回滚需 X-Data-Key）
	mux.HandleFunc("GET /api/notes/{id}/history", authSvc.RequireAuth(noteSvc.ListHistory))
	mux.HandleFunc("GET /api/notes/{id}/history/{key}", authSvc.RequireAuthWithDataKey(noteSvc.GetHistory))
	mux.HandleFunc("POST /api/notes/{id}/revert", authSvc.RequireAuthWithDataKey(noteSvc.Revert))
	mux.HandleFunc("POST /api/notes/{id}/publish", authSvc.RequireAuthWithDataKey(noteSvc.Publish))

	// 公开笔记（无需登录）
	mux.HandleFunc("GET /api/public/users/{username}/notes", publicSvc.ListByUsername)
	mux.HandleFunc("GET /api/public/notes/{id}", publicSvc.GetNote)

	// 附件（图片上传与鉴权查看）
	mux.HandleFunc("POST /api/notes/{id}/attachments", authSvc.RequireAuth(attachSvc.Upload))
	mux.HandleFunc("GET /api/attachments/{id}", authSvc.RequireAuth(attachSvc.Get))

	// 静态资源（前端）；SPA 回退到 index.html
	mux.Handle("/", spaHandler(http.Dir("web/dist")))

	addr := ":" + strconv.Itoa(cfg.HTTPPort)
	handler := logger.HTTP(cors(mux))
	logger.Info.Printf("server starting addr=%s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		logger.Error.Printf("server exit err=%v", err)
		log.Fatal(err)
	}
}

func cors(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Data-Key")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		h.ServeHTTP(w, r)
	})
}

// spaHandler 先尝试静态文件，不存在则返回 index.html（供 Vue Router 使用）
func spaHandler(fs http.FileSystem) http.Handler {
	fileServer := http.FileServer(fs)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path != "" && path != "/" && !strings.HasPrefix(path, "/api") {
			f, err := fs.Open(path)
			if err == nil {
				defer f.Close()
				if stat, _ := f.Stat(); stat != nil && !stat.IsDir() {
					fileServer.ServeHTTP(w, r)
					return
				}
			}
		}
		index, err := fs.Open("index.html")
		if err != nil {
			fileServer.ServeHTTP(w, r)
			return
		}
		defer index.Close()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.Copy(w, index)
	})
}

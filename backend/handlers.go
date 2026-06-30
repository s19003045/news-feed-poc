package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type server struct {
	db *sql.DB
}

// --- GET /users -----------------------------------------------------------

type userResp struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

func (s *server) handleUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(`SELECT id, username FROM users ORDER BY id`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query users failed")
		return
	}
	defer rows.Close()

	users := []userResp{}
	for rows.Next() {
		var u userResp
		if err := rows.Scan(&u.ID, &u.Username); err != nil {
			writeError(w, http.StatusInternalServerError, "scan user failed")
			return
		}
		users = append(users, u)
	}
	writeJSON(w, http.StatusOK, users)
}

// --- POST /posts ----------------------------------------------------------

type createPostReq struct {
	UserID  int64  `json:"user_id"`
	Content string `json:"content"`
}

type postResp struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

func (s *server) handleCreatePost(w http.ResponseWriter, r *http.Request) {
	var req createPostReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	// 最小驗證:content 非空、user_id 存在。其它一律不做。
	if strings.TrimSpace(req.Content) == "" {
		writeError(w, http.StatusBadRequest, "content must not be empty")
		return
	}
	var exists int
	err := s.db.QueryRow(`SELECT 1 FROM users WHERE id = ?`, req.UserID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusBadRequest, "user_id does not exist")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "check user failed")
		return
	}

	createdAt := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(
		`INSERT INTO posts (user_id, content, created_at) VALUES (?, ?, ?)`,
		req.UserID, req.Content, createdAt,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "insert post failed")
		return
	}
	id, _ := res.LastInsertId()

	writeJSON(w, http.StatusCreated, postResp{
		ID:        id,
		UserID:    req.UserID,
		Content:   req.Content,
		CreatedAt: createdAt,
	})
}

// --- GET /feed?user_id=X&limit=20 -----------------------------------------

type feedItem struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	Username  string `json:"username"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

type feedResp struct {
	Items []feedItem `json:"items"`
}

// feedQuery 是 V0 的核心:naive pull(fan-out-on-read)。
// 照規格的語意原樣實作,刻意不預先優化(不加索引、不改寫)。
const feedQuery = `SELECT p.id, p.user_id, u.username, p.content, p.created_at
FROM posts p
JOIN follows f ON f.followee_id = p.user_id
JOIN users  u ON u.id = p.user_id
WHERE f.follower_id = ?
ORDER BY p.created_at DESC
LIMIT ?;`

func (s *server) handleFeed(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseInt(r.URL.Query().Get("user_id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "user_id is required and must be an integer")
		return
	}

	limit := 20 // 預設
	if l := r.URL.Query().Get("limit"); l != "" {
		parsed, err := strconv.Atoi(l)
		if err != nil || parsed <= 0 {
			writeError(w, http.StatusBadRequest, "limit must be a positive integer")
			return
		}
		limit = parsed
	}

	rows, err := s.db.Query(feedQuery, userID, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query feed failed")
		return
	}
	defer rows.Close()

	items := []feedItem{}
	for rows.Next() {
		var it feedItem
		if err := rows.Scan(&it.ID, &it.UserID, &it.Username, &it.Content, &it.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "scan feed item failed")
			return
		}
		items = append(items, it)
	}
	writeJSON(w, http.StatusOK, feedResp{Items: items})
}

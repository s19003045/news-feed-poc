package main

import (
	"database/sql"
	"time"
)

// seed 建立示範資料。可重複執行:每次先清空三張表再重插,
// 並重設 autoincrement,讓 id 從 1 開始、結果可預測。
//
// user 與 follow 只在 seed 裡建立(V0 不提供建立 user/follow 的 API)。
func seed(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, t := range []string{"posts", "follows", "users"} {
		if _, err := tx.Exec("DELETE FROM " + t); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`DELETE FROM sqlite_sequence WHERE name IN ('users','posts')`); err != nil {
		return err
	}

	// 5 個 users
	usernames := []string{"alice", "bob", "carol", "dave", "erin"}
	userID := map[string]int64{}
	for _, name := range usernames {
		res, err := tx.Exec(`INSERT INTO users (username) VALUES (?)`, name)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		userID[name] = id
	}

	// follow 關係。alice 追蹤 bob、carol、dave(規格範例);
	// 另外給 bob/carol 也加幾條,讓其他 user 的 feed 也看得出東西。
	follows := [][2]string{
		{"alice", "bob"},
		{"alice", "carol"},
		{"alice", "dave"},
		{"bob", "carol"},
		{"carol", "erin"},
	}
	// 每位使用者也追蹤自己,這樣「發文後該文出現在自己 feed 最上面」
	// (規格第 8 節驗收)才成立。feed query 維持原樣不動。
	for _, name := range usernames {
		follows = append(follows, [2]string{name, name})
	}
	for _, f := range follows {
		if _, err := tx.Exec(
			`INSERT INTO follows (follower_id, followee_id) VALUES (?, ?)`,
			userID[f[0]], userID[f[1]],
		); err != nil {
			return err
		}
	}

	// posts:每人 3-4 篇,created_at 用固定 base 往後錯開,
	// index 越大時間越晚 -> 在 feed 越上面。
	posts := []struct {
		user    string
		content string
	}{
		{"alice", "alice: trying out this new feed app"},
		{"bob", "bob: good morning ☕"},
		{"carol", "carol: starting the day with a code review"},
		{"dave", "dave: anyone up for lunch later?"},
		{"erin", "erin: reading about kubernetes"},
		{"bob", "bob: coffee #2, back to work"},
		{"carol", "carol: shipped the feature 🚀"},
		{"dave", "dave: TIL sqlite is just a file"},
		{"alice", "alice: this is my own post"},
		{"erin", "erin: debugging a flaky test"},
		{"bob", "bob: deploying to prod 🤞"},
		{"carol", "carol: heading home, gg"},
		{"dave", "dave: late-night refactor"},
		{"bob", "bob: good night all 🌙"},
		{"erin", "erin: one more chapter then sleep"},
		{"alice", "alice: feed looks good!"},
	}
	base := time.Date(2026, 6, 29, 9, 0, 0, 0, time.UTC)
	for i, p := range posts {
		ts := base.Add(time.Duration(i) * 7 * time.Minute).Format(time.RFC3339)
		if _, err := tx.Exec(
			`INSERT INTO posts (user_id, content, created_at) VALUES (?, ?, ?)`,
			userID[p.user], p.content, ts,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

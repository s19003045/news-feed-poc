# News Feed V0 — 實作規格（交付用）

> 這是「app-V0」：news feed 最天真的單服務版本（naive pull）。
> 它的存在目的，是當作後續「上雲 + 容器化 + K8s + 可觀測性」學習路線的最小載具。
> **核心原則：應用層要無聊到不會搗亂，所有複雜度留給之後的基礎設施階段逐步引入。**
> 實作這份規格的人/agent：請嚴格照做，不要主動「優化」或加功能（理由見最後的「刻意不做」一節）。

---

## 1. 技術棧

- **後端**：Go（標準庫 `net/http` 即可，不強制框架；要用輕量 router 如 `chi` 也行）
- **前端**：React.js + TypeScript（用 Vite 起專案）
- **資料庫**：SQLite（單一檔案，例如 `feed.db`，用 `mattn/go-sqlite3` 或 `modernc.org/sqlite`）
- **不需要**：Docker、Redis、訊息佇列、獨立 DB server、ORM（裸 SQL 即可）

---

## 2. 資料模型（3 張表）

```sql
CREATE TABLE users (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  username   TEXT NOT NULL UNIQUE,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE follows (
  follower_id INTEGER NOT NULL REFERENCES users(id),
  followee_id INTEGER NOT NULL REFERENCES users(id),
  created_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (follower_id, followee_id)
);

CREATE TABLE posts (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id    INTEGER NOT NULL REFERENCES users(id),
  content    TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```

語意：`follows` 一列代表「follower_id 追蹤 followee_id」。
**不要為了效能加額外索引**——讓 feed 查詢維持「裸 JOIN」的狀態，這是刻意的（見第 7 節）。

---

## 3. API 合約

Base URL：`http://localhost:8080`
**前端的 API base URL 必須是可設定的**（用環境變數 / 一個 config 常數），不要 hardcode 散落各處——因為這個位址在上雲時一定會變。

所有回傳皆為 JSON。後端需設定 **CORS**，允許前端 dev 來源（Vite 預設 `http://localhost:5173`）。

### 3.1 `GET /users`
列出所有 user，給前端做「目前使用者」選單用。

回傳 `200`：
```json
[
  { "id": 1, "username": "alice" },
  { "id": 2, "username": "bob" }
]
```

### 3.2 `POST /posts`
以某個 user 身分發一篇貼文。

請求 body：
```json
{ "user_id": 1, "content": "hello world" }
```

回傳 `201`：
```json
{ "id": 10, "user_id": 1, "content": "hello world", "created_at": "2026-06-29T10:00:00Z" }
```

最小驗證即可：`content` 非空、`user_id` 存在。其它一律不做。

### 3.3 `GET /feed?user_id=X&limit=20`
**這是 V0 的核心：naive pull（fan-out-on-read）。**
讀取時即時 JOIN，把 X 所追蹤的所有人的貼文，依時間新到舊撈出來。

`limit` 可選，預設 20。

後端執行的查詢就是這一句（請照這個語意實作，**不要預先優化**）：
```sql
SELECT p.id, p.user_id, u.username, p.content, p.created_at
FROM posts p
JOIN follows f ON f.followee_id = p.user_id
JOIN users  u ON u.id = p.user_id
WHERE f.follower_id = ?
ORDER BY p.created_at DESC
LIMIT ?;
```

回傳 `200`：
```json
{
  "items": [
    { "id": 10, "user_id": 2, "username": "bob", "content": "hi", "created_at": "2026-06-29T10:00:00Z" }
  ]
}
```

---

## 4. Seed 腳本

提供一個可重複執行的 seed（獨立的 Go 程式或一個 `--seed` flag 皆可），建立：

- 約 5 個 users（alice, bob, carol, dave, erin）
- 一組 follow 關係（例如 alice 追蹤 bob、carol、dave）
- 每人約 3–5 篇 posts，`created_at` 錯開，讓 feed 的時間排序看得出效果

目的：讓 `GET /feed?user_id=<alice>` 一執行就能回傳多筆、且新到舊排序正確的資料。

> user 與 follow 的建立**只在 seed 裡做**，V0 不提供建立 user/follow 的 API（刻意縮小範圍）。

---

## 5. 前端（React + TypeScript）

單一頁面，不需 router、不需狀態管理庫，`useState` / `useEffect` 即可。三個區塊：

1. **使用者選單**：載入時打 `GET /users`，下拉選一個「目前使用者」。
2. **發文框**：textarea + 送出鈕，以目前使用者身分打 `POST /posts`；送出後重新抓 feed。
3. **Feed 列表**：打 `GET /feed?user_id=<目前使用者>`，依序顯示 username、content、created_at。

集中一個 `api.ts` 模組封裝呼叫，base URL 從環境變數讀（如 `VITE_API_BASE_URL`）。

---

## 6. 專案結構（建議，非強制）

```
/backend
  main.go            # 路由 + server 啟動
  db.go              # SQLite 連線、schema 建立
  handlers.go        # 三個 endpoint
  seed.go            # seed 資料
  feed.db            # SQLite 檔（執行後產生）
/frontend
  src/
    App.tsx
    api.ts
    components/...
  .env               # VITE_API_BASE_URL=http://localhost:8080
```

---

## 7. 刻意不做（最重要的一節，請勿違反）

以下每一項，都是之後的學習路線「在踩到真實痛點後」才會逐步加入的東西。**現在預先加上去，會讓整個學習設計失效。**

- ❌ 不做認證 / session / 密碼
- ❌ 不做 fan-out-on-write、不做 worker、不做佇列（V0 就是純讀時 pull，這是刻意的）
- ❌ 不加任何快取（Redis 或記憶體快取都不要）
- ❌ 不用獨立 DB server，只用 SQLite 檔
- ❌ 不做容器化 / Docker（那是 V1 的事）
- ❌ 不做 cursor 分頁（單純 `LIMIT` 就夠）
- ❌ 不做即時推播 / websocket
- ❌ 不做 rate limiting
- ❌ **不要為了加速 feed 查詢而加索引或改寫 query**——這句查詢「慢」的本質，正是後面版本要處理的教材

一句話總結：**V0 只要「一個會動、看得出是 news feed 的最小東西」。任何讓它變「正式」的衝動，都請忍住。**

---

## 8. 驗收標準

- 後端在 `:8080` 跑起來，三個 endpoint 都能用 `curl` 打通。
- 執行 seed 後，`GET /feed?user_id=<alice>` 回傳多筆、來自 alice 所追蹤對象、且新到舊排序的貼文。
- 前端：選使用者 → 看到該使用者的 feed → 發一篇文 → 該文出現在 feed 最上面。
- 附一份 `README`，寫清楚後端與前端各自的啟動步驟（含 seed 怎麼跑）。

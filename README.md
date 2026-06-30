# News Feed V0

最天真的單服務 news feed(naive pull / fan-out-on-read),作為後續「上雲 + 容器化 + K8s + 可觀測性」學習路線的最小載具。

> 規格見 [`docs/specs/news-feed-v0-spec.md`](docs/specs/news-feed-v0-spec.md)。本版刻意保持「無聊」:不做認證、不做快取、不做 worker/佇列、不容器化、**也刻意不為 feed 查詢加索引或改寫 SQL**——那些痛點是後續版本的教材。

## 技術棧

- **後端**:Go(標準庫 `net/http`,Go 1.22+ 的 `ServeMux` method routing)+ SQLite(`modernc.org/sqlite`,純 Go、免 CGO)
- **前端**:React + TypeScript + Vite
- **資料庫**:單一檔案 `backend/feed.db`(執行後產生)

## 需求

- Go **1.22+**(用到 `net/http` 的 `GET /path` 路由語法)
- Node **20**

---

## 後端

```bash
cd backend

# 1) 建立 / 重建示範資料(可重複執行,每次先清空再重建)
go run . --seed

# 2) 啟動 server(預設 :8080)
go run .
```

啟動後三個 endpoint 都能用 `curl` 打:

```bash
curl http://localhost:8080/users
curl "http://localhost:8080/feed?user_id=1&limit=20"
curl -X POST http://localhost:8080/posts \
  -H 'Content-Type: application/json' \
  -d '{"user_id":1,"content":"hello world"}'
```

### 換 port(本機 8080 被佔用時)

後端 port 可用 `-addr` 覆寫,DB 路徑可用 `-db` 覆寫:

```bash
go run . -addr :8088              # 改用 8088
go run . --seed -db /tmp/feed.db  # 改用別的 DB 檔
```

> ⚠️ 換 port 後,記得把前端 `frontend/.env` 的 `VITE_API_BASE_URL` 改成對應位址。
> （CORS 目前允許前端 dev 來源 `http://localhost:5173`;前端 port 若改變也要一併調整後端 `withCORS`。）

---

## 前端

```bash
cd frontend
npm install
npm run dev          # http://localhost:5173
```

後端位址由環境變數設定,**不 hardcode**:

```bash
# frontend/.env
VITE_API_BASE_URL=http://localhost:8080
```

上雲或換 port 時只改這個檔,程式碼不動。

---

## Demo 驗收流程

seed 後的 follow 關係:`alice` 追蹤 `bob`、`carol`、`dave`;每位使用者**也追蹤自己**(這樣自己發的文會出現在自己 feed 頂部)。

1. 打開前端,使用者選單選 **alice** → 看到 alice 追蹤對象(含自己)的貼文,**新到舊排序**。
2. 在發文框輸入內容送出 → 該文立刻出現在 **feed 最上面**(因為 alice 追蹤自己)。
3. 也可切到 **bob** 發文,再切回 **alice**(alice 有追蹤 bob)→ bob 的新文出現在 alice 的 feed 頂部,展示 fan-out-on-read 的跨使用者效果。

---

## 專案結構

```
backend/
  main.go        # flag 解析 + CORS + 路由 + server 啟動
  db.go          # SQLite 連線 + schema(刻意不加額外索引)
  handlers.go    # GET /users, POST /posts, GET /feed
  seed.go        # --seed 示範資料(可重複執行)
  feed.db        # SQLite 檔(執行後產生,已 gitignore)
frontend/
  src/
    api.ts                  # 集中封裝 API,base URL 走 VITE_API_BASE_URL
    App.tsx                 # 單頁:使用者選單 + 發文框 + Feed 列表
    components/
      UserSelect.tsx
      PostForm.tsx
      Feed.tsx
  .env                      # VITE_API_BASE_URL
docs/specs/news-feed-v0-spec.md
```

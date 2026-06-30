import { useEffect, useState } from "react";
import { getUsers, getFeed, type User, type FeedItem } from "./api";
import { UserSelect } from "./components/UserSelect";
import { PostForm } from "./components/PostForm";
import { Feed } from "./components/Feed";
import "./App.css";

export default function App() {
  const [users, setUsers] = useState<User[]>([]);
  const [currentUserId, setCurrentUserId] = useState<number | null>(null);
  const [feed, setFeed] = useState<FeedItem[]>([]);
  const [loadingFeed, setLoadingFeed] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // 載入時抓使用者清單,預設選第一個。
  useEffect(() => {
    getUsers()
      .then((us) => {
        setUsers(us);
        if (us.length > 0) setCurrentUserId(us[0].id);
      })
      .catch((e: unknown) => setError(toMessage(e)));
  }, []);

  // 目前使用者一變,就重抓 feed。
  useEffect(() => {
    if (currentUserId == null) return;
    refreshFeed(currentUserId);
  }, [currentUserId]);

  function refreshFeed(userId: number) {
    setLoadingFeed(true);
    setError(null);
    getFeed(userId)
      .then(setFeed)
      .catch((e: unknown) => setError(toMessage(e)))
      .finally(() => setLoadingFeed(false));
  }

  return (
    <main className="app">
      <h1>
        News Feed <span className="badge">V0</span>
      </h1>

      {error && <div className="error">{error}</div>}

      <section className="panel">
        <label className="field-label">目前使用者</label>
        <UserSelect
          users={users}
          value={currentUserId}
          onChange={setCurrentUserId}
        />
      </section>

      <section className="panel">
        <PostForm
          userId={currentUserId}
          onPosted={() => currentUserId != null && refreshFeed(currentUserId)}
          onError={setError}
        />
      </section>

      <section className="panel">
        <h2>Feed</h2>
        {loadingFeed ? <p className="empty">載入中…</p> : <Feed items={feed} />}
      </section>
    </main>
  );
}

function toMessage(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

import type { FeedItem } from "../api";

interface Props {
  items: FeedItem[];
}

// Feed 列表:依序顯示 username、content、created_at(後端已新到舊排序)。
export function Feed({ items }: Props) {
  if (items.length === 0) {
    return <p className="empty">目前沒有貼文。換個使用者,或發一篇文看看。</p>;
  }
  return (
    <ul className="feed">
      {items.map((it) => (
        <li key={it.id} className="feed-item">
          <div className="feed-meta">
            <span className="feed-user">{it.username}</span>
            <span className="feed-time">{formatTime(it.created_at)}</span>
          </div>
          <div className="feed-content">{it.content}</div>
        </li>
      ))}
    </ul>
  );
}

function formatTime(iso: string): string {
  const d = new Date(iso);
  return isNaN(d.getTime()) ? iso : d.toLocaleString();
}

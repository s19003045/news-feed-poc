import { useState, type FormEvent } from "react";
import { createPost } from "../api";

interface Props {
  userId: number | null;
  onPosted: () => void;
  onError: (msg: string) => void;
}

// 發文框:以目前使用者身分打 POST /posts;送出成功後通知父層重抓 feed。
export function PostForm({ userId, onPosted, onError }: Props) {
  const [content, setContent] = useState("");
  const [submitting, setSubmitting] = useState(false);

  const canSubmit = userId != null && content.trim() !== "" && !submitting;

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    if (!canSubmit || userId == null) return;
    setSubmitting(true);
    try {
      await createPost(userId, content.trim());
      setContent("");
      onPosted();
    } catch (err) {
      onError(err instanceof Error ? err.message : String(err));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <form onSubmit={handleSubmit} className="post-form">
      <textarea
        value={content}
        onChange={(e) => setContent(e.target.value)}
        placeholder="說點什麼…"
        rows={3}
      />
      <button type="submit" disabled={!canSubmit}>
        {submitting ? "送出中…" : "發文"}
      </button>
    </form>
  );
}

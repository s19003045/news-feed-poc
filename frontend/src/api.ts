// 集中封裝所有後端呼叫。base URL 從環境變數讀,
// 預設指向規格的 http://localhost:8080——上雲時改 .env 即可,不需動程式碼。
const API_BASE_URL =
  import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8080";

export interface User {
  id: number;
  username: string;
}

export interface Post {
  id: number;
  user_id: number;
  content: string;
  created_at: string;
}

export interface FeedItem {
  id: number;
  user_id: number;
  username: string;
  content: string;
  created_at: string;
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE_URL}${path}`, {
    headers: { "Content-Type": "application/json" },
    ...init,
  });
  if (!res.ok) {
    let msg = `request failed (${res.status})`;
    try {
      const body = (await res.json()) as { error?: string };
      if (body?.error) msg = body.error;
    } catch {
      // 回傳不是 JSON 就維持預設訊息
    }
    throw new Error(msg);
  }
  return (await res.json()) as T;
}

export function getUsers(): Promise<User[]> {
  return request<User[]>("/users");
}

export function createPost(userId: number, content: string): Promise<Post> {
  return request<Post>("/posts", {
    method: "POST",
    body: JSON.stringify({ user_id: userId, content }),
  });
}

export async function getFeed(userId: number, limit = 20): Promise<FeedItem[]> {
  const res = await request<{ items: FeedItem[] }>(
    `/feed?user_id=${userId}&limit=${limit}`,
  );
  return res.items;
}

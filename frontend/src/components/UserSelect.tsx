import type { User } from "../api";

interface Props {
  users: User[];
  value: number | null;
  onChange: (id: number) => void;
}

// 使用者下拉選單:選出「目前使用者」。
export function UserSelect({ users, value, onChange }: Props) {
  return (
    <select
      className="user-select"
      value={value ?? ""}
      onChange={(e) => onChange(Number(e.target.value))}
      disabled={users.length === 0}
    >
      {users.map((u) => (
        <option key={u.id} value={u.id}>
          {u.username}
        </option>
      ))}
    </select>
  );
}

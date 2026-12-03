"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { api, ApiError, homeFor, saveSession, session, type User } from "./lib/api";

// Demo login: pick one of the seeded synthetic accounts. Real login (AITU SSO)
// depends on access to the university's integration parameters.
export default function LoginPage() {
  const router = useRouter();
  const [users, setUsers] = useState<User[] | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const s = session();
    if (s) { router.replace(homeFor(s.user.role)); return; }
    api<User[]>("/demo/users")
      .then((r) => setUsers(r.data))
      .catch((e) => setError(e instanceof ApiError ? e.message : "API недоступен. Запущен ли backend?"));
  }, [router]);

  async function login(email: string) {
    try {
      const r = await api<{ token: string; user: User }>("/auth/demo-login", { method: "POST", body: JSON.stringify({ email }) });
      saveSession(r.data.token, r.data.user);
      router.push(homeFor(r.data.user.role));
    } catch (e) {
      setError(e instanceof ApiError ? e.message : "Не удалось войти");
    }
  }

  return (
    <main className="page" style={{ maxWidth: 560 }}>
      <h1>AIQAS · вход в демо</h1>
      <p className="muted">
        Прототип основного сценария: публикация → регистрация → QR-билет → отметка посещения → отчёт.
        Вход без пароля только для демонстрации, все аккаунты синтетические.
      </p>
      {error && <p className="notice bad" role="alert">{error}</p>}
      {!users && !error && <p className="muted">Загрузка…</p>}
      <div className="stack">
        {users?.map((u) => (
          <button key={u.id} className={u.role === "student" ? "secondary" : ""} onClick={() => login(u.email)}>
            {u.full_name} · {u.role === "student" ? "студент" : u.role === "organizer" ? "организатор" : "админ"}
          </button>
        ))}
      </div>
    </main>
  );
}

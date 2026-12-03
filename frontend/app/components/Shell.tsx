"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useState, type ReactNode } from "react";
import { api, clearSession, session, type Role, type User } from "../lib/api";

// Shell checks the session client-side and renders navigation for the role.
// Access control itself is enforced by the API, not by this component.
export function Shell({ roles, children }: { roles: Role[]; children: (user: User) => ReactNode }) {
  const router = useRouter();
  const path = usePathname();
  const [user, setUser] = useState<User | null>(null);

  const roleKey = roles.join(",");
  useEffect(() => {
    const allowed = roleKey.split(",") as Role[];
    const s = session();
    if (!s) { router.replace("/"); return; }
    if (!allowed.includes(s.user.role)) { router.replace(s.user.role === "student" ? "/events" : "/organizer"); return; }
    setUser(s.user);
  }, [router, roleKey]);

  if (!user) return <main className="page"><p className="muted">Загрузка…</p></main>;

  const links = user.role === "student"
    ? [{ href: "/events", label: "Мероприятия" }, { href: "/tickets", label: "Мои билеты" }]
    : [{ href: "/organizer", label: "Мои мероприятия" }];

  async function logout() {
    try { await api("/auth/logout", { method: "POST" }); } catch { /* session may already be gone */ }
    clearSession();
    router.replace("/");
  }

  return (
    <>
      <header className="topbar">
        <Link href={links[0].href} className="brand">AIQAS</Link>
        <nav>
          {links.map((l) => (
            <Link key={l.href} href={l.href} className={path === l.href ? "active" : ""}>{l.label}</Link>
          ))}
        </nav>
        <div className="who">
          <span>{user.full_name}</span>
          <span className="badge">{user.role === "student" ? "студент" : user.role === "organizer" ? "организатор" : "админ"}</span>
          <button className="link" onClick={logout}>Выйти</button>
        </div>
      </header>
      <main className="page">{children(user)}</main>
    </>
  );
}

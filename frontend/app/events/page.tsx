"use client";

import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { Shell } from "../components/Shell";
import { api, ApiError, fmtDate, type EventT, type Registration, type Ticket } from "../lib/api";

type Msg = { kind: "ok" | "warn" | "bad"; text: string; eventId: number };

function Catalog() {
  const [events, setEvents] = useState<EventT[] | null>(null);
  const [mine, setMine] = useState<Map<number, Ticket>>(new Map());
  const [busy, setBusy] = useState<number | null>(null);
  const [msg, setMsg] = useState<Msg | null>(null);
  const [loadError, setLoadError] = useState<string | null>(null);

  const load = useCallback(async () => {
    try {
      const [ev, tk] = await Promise.all([api<EventT[]>("/events"), api<Ticket[]>("/me/tickets")]);
      setEvents(ev.data);
      setMine(new Map(tk.data.filter((t) => t.status === "active").map((t) => [t.event_id, t])));
      setLoadError(null);
    } catch {
      setLoadError("Не удалось загрузить мероприятия");
    }
  }, []);

  useEffect(() => {
    load();
    const id = setInterval(load, 5000); // seats left stays current (SSE is planned)
    return () => clearInterval(id);
  }, [load]);

  async function register(e: EventT) {
    setBusy(e.id);
    setMsg(null);
    try {
      const r = await api<{ registration: Registration; created: boolean }>(`/events/${e.id}/registrations`, { method: "POST" });
      setMsg(r.data.created
        ? { kind: "ok", text: "Вы зарегистрированы. QR-билет — в разделе «Мои билеты».", eventId: e.id }
        : { kind: "warn", text: "Вы уже зарегистрированы на это мероприятие — повторная запись не создана.", eventId: e.id });
    } catch (err) {
      const code = err instanceof ApiError ? err.code : "";
      setMsg({
        kind: "bad",
        text: code === "event_full" ? "Мест больше нет: последнее место уже занято."
          : code === "event_not_open" ? "Регистрация на это мероприятие закрыта." : "Не удалось зарегистрироваться.",
        eventId: e.id,
      });
    } finally {
      setBusy(null);
      load();
    }
  }

  if (loadError) return <p className="notice bad">{loadError}</p>;
  if (!events) return <p className="muted">Загрузка…</p>;

  return (
    <>
      <h1>Мероприятия</h1>
      {events.length === 0 && <p className="muted">Опубликованных мероприятий пока нет.</p>}
      <div className="grid">
        {events.map((e) => {
          const t = mine.get(e.id);
          const closed = new Date(e.registration_deadline) <= new Date();
          return (
            <article key={e.id} className="card stack">
              <div>
                <div className="muted small">{e.club_name}</div>
                <h2 style={{ margin: ".25rem 0" }}>{e.title}</h2>
                <div className="small">{fmtDate(e.starts_at)} – {fmtDate(e.ends_at)} · {e.location}</div>
                <div className="muted small">Регистрация до {fmtDate(e.registration_deadline)}</div>
              </div>
              {e.description && <p className="small" style={{ margin: 0 }}>{e.description}</p>}
              <div className={`seats ${e.seats_left === 0 ? "none" : ""}`}>
                Свободно мест: {e.seats_left} из {e.capacity}
              </div>
              {t ? (
                <Link className="btn secondary" href="/tickets">Вы записаны · открыть билет</Link>
              ) : (
                <button onClick={() => register(e)} disabled={busy === e.id || closed || e.seats_left === 0}>
                  {busy === e.id ? "Отправка…" : closed ? "Регистрация закрыта" : e.seats_left === 0 ? "Мест нет" : "Зарегистрироваться"}
                </button>
              )}
              {msg?.eventId === e.id && <p className={`notice ${msg.kind}`} role="status">{msg.text}</p>}
            </article>
          );
        })}
      </div>
    </>
  );
}

export default function EventsPage() {
  return <Shell roles={["student"]}>{() => <Catalog />}</Shell>;
}

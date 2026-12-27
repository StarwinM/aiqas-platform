"use client";

import Link from "next/link";
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { Shell } from "../components/Shell";
import { api, ApiError, fmtDate, type EventT } from "../lib/api";

type Club = { id: number; name: string };

// An emptied date field is sent as null, so the API reports it as a missing field.
const toIso = (local: string) => (local ? new Date(local).toISOString() : null);

// By default the event starts in an hour, so check-in (open from two hours
// before the start) can be shown right after publishing.
function hoursFromNow(hours: number) {
  const d = new Date(Date.now() + hours * 3600 * 1000);
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function Organizer() {
  const [clubs, setClubs] = useState<Club[]>([]);
  const [events, setEvents] = useState<EventT[] | null>(null);
  const [form, setForm] = useState({ club_id: 0, title: "", description: "", location: "", starts_at: hoursFromNow(1), ends_at: hoursFromNow(3), registration_deadline: hoursFromNow(1), capacity: 2 });
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [msg, setMsg] = useState<{ kind: "ok" | "bad"; text: string } | null>(null);

  const load = useCallback(async () => {
    const [c, e] = await Promise.all([api<Club[]>("/organizer/clubs"), api<EventT[]>("/organizer/events")]);
    setClubs(c.data);
    setEvents(e.data);
    setForm((f) => (f.club_id || !c.data[0] ? f : { ...f, club_id: c.data[0].id }));
  }, []);
  useEffect(() => {
    load().catch(() => setMsg({ kind: "bad", text: "Не удалось загрузить данные" }));
    const id = setInterval(() => load().catch(() => {}), 5000);
    return () => clearInterval(id);
  }, [load]);

  async function create(ev: FormEvent) {
    ev.preventDefault();
    setFieldErrors({});
    setMsg(null);
    try {
      await api<EventT>("/events", {
        method: "POST",
        body: JSON.stringify({ ...form, capacity: Number(form.capacity), starts_at: toIso(form.starts_at),
          ends_at: toIso(form.ends_at), registration_deadline: toIso(form.registration_deadline) }),
      });
      setMsg({ kind: "ok", text: "Черновик создан. Опубликуйте его, чтобы студенты увидели мероприятие." });
      setForm((f) => ({ ...f, title: "", description: "", location: "" }));
      load();
    } catch (e) {
      if (e instanceof ApiError && e.fields) setFieldErrors(e.fields);
      setMsg({ kind: "bad", text: e instanceof ApiError && e.code === "validation" ? "Проверьте поля формы." : "Не удалось создать мероприятие." });
    }
  }

  async function publish(e: EventT) {
    try { await api(`/events/${e.id}/publish`, { method: "POST" }); load(); }
    catch (err) {
      setMsg({ kind: "bad", text: err instanceof ApiError && err.fields?.registration_deadline
        ? "Срок регистрации уже прошёл. Создайте мероприятие заново с новым сроком." : "Не удалось опубликовать" });
    }
  }

  const err = (k: string) => fieldErrors[k] && <span className="field-error">{fieldErrors[k]}</span>;

  return (
    <div className="stack">
      <h1>Мои мероприятия</h1>
      <form className="card stack" onSubmit={create} noValidate>
        <h2>Новое мероприятие</h2>
        <div className="grid">
          <label>Клуб
            <select value={form.club_id} onChange={(e) => setForm({ ...form, club_id: Number(e.target.value) })}>
              {clubs.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
            </select>
          </label>
          <label>Название<input value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} />{err("title")}</label>
          <label>Место<input value={form.location} onChange={(e) => setForm({ ...form, location: e.target.value })} />{err("location")}</label>
          <label>Начало<input type="datetime-local" value={form.starts_at} onChange={(e) => setForm({ ...form, starts_at: e.target.value })} />{err("starts_at")}</label>
          <label>Окончание<input type="datetime-local" value={form.ends_at} onChange={(e) => setForm({ ...form, ends_at: e.target.value })} />{err("ends_at")}</label>
          <label>Регистрация до<input type="datetime-local" value={form.registration_deadline} onChange={(e) => setForm({ ...form, registration_deadline: e.target.value })} />{err("registration_deadline")}</label>
          <label>Мест<input type="number" min={1} value={form.capacity} onChange={(e) => setForm({ ...form, capacity: Number(e.target.value) })} />{err("capacity")}</label>
        </div>
        <label>Описание<textarea rows={2} value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} /></label>
        <div className="row"><button type="submit">Создать черновик</button>
          {msg && <span className={`notice ${msg.kind}`} role="status">{msg.text}</span>}</div>
      </form>

      {!events ? <p className="muted">Загрузка…</p> : (
        <div className="card">
          <table>
            <thead><tr><th>Мероприятие</th><th>Начало</th><th>Записано</th><th>Статус</th><th></th></tr></thead>
            <tbody>
              {events.length === 0 && <tr><td colSpan={5} className="muted">Пока нет мероприятий</td></tr>}
              {events.map((e) => (
                <tr key={e.id}>
                  <td>{e.title}<div className="muted small">{e.club_name} · {e.location}</div></td>
                  <td>{fmtDate(e.starts_at)}</td>
                  <td>{e.registered_count} / {e.capacity}</td>
                  <td><span className={`pill ${e.status}`}>{e.status === "draft" ? "черновик" : e.status === "published" ? "опубликовано" : "отменено"}</span></td>
                  <td className="row">
                    {e.status === "draft" && (new Date(e.registration_deadline) > new Date()
                      ? <button onClick={() => publish(e)}>Опубликовать</button>
                      : <span className="muted small">Срок регистрации прошёл, опубликовать нельзя</span>)}
                    {e.status === "published" && <>
                      <Link className="btn" href={`/organizer/events/${e.id}/scan`}>Отметка QR</Link>
                      <Link className="btn secondary" href={`/organizer/events/${e.id}/report`}>Отчёт</Link>
                    </>}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}

export default function OrganizerPage() {
  return <Shell roles={["organizer", "admin"]}>{() => <Organizer />}</Shell>;
}

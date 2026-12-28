"use client";

import QRCode from "qrcode";
import { useCallback, useEffect, useState } from "react";
import { Shell } from "../components/Shell";
import { api, ApiError, fmtDate, type Ticket } from "../lib/api";

function Qr({ code }: { code: string }) {
  const [src, setSrc] = useState<string>("");
  useEffect(() => {
    QRCode.toDataURL(code, { width: 220, margin: 1, errorCorrectionLevel: "M" }).then(setSrc);
  }, [code]);
  return src ? <img className="qr" src={src} alt={`QR-код билета ${code}`} /> : null;
}

function Tickets() {
  const [tickets, setTickets] = useState<Ticket[] | null>(null);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    try { setTickets((await api<Ticket[]>("/me/tickets")).data); }
    catch { setError("Не удалось загрузить билеты"); }
  }, []);
  useEffect(() => {
    load();
    const id = setInterval(load, 5000); // shows the check-in as soon as the organizer scans
    return () => clearInterval(id);
  }, [load]);

  async function cancel(t: Ticket) {
    const open = new Date(t.event.registration_deadline) > new Date();
    if (!window.confirm(`Отменить регистрацию на «${t.event.title}»? ${open
      ? "Место освободится для других." : "Регистрация закрыта, поэтому записаться снова не получится."}`)) return;
    try {
      await api(`/registrations/${t.id}/cancel`, { method: "POST" });
      load();
    } catch (e) {
      const code = e instanceof ApiError ? e.code : "";
      setError(code === "already_checked_in" ? "Посещение уже отмечено — регистрацию нельзя отменить."
        : code === "event_started" ? "Мероприятие уже началось — регистрацию нельзя отменить."
          : "Не удалось отменить регистрацию.");
    }
  }

  if (!tickets) return <p className="muted">Загрузка…</p>;
  return (
    <>
      <h1>Мои билеты</h1>
      {error && <p className="notice bad" role="alert">{error}</p>}
      {tickets.length === 0 && <p className="muted">Вы пока никуда не записаны.</p>}
      <div className="grid">
        {tickets.map((t) => (
          <article key={t.id} className="card stack">
            <div>
              <div className="row"><span className={`pill ${t.status}`}>{t.status === "active" ? "активен" : "отменён"}</span>
                {t.checked_in_at && <span className="pill active">посещение отмечено</span>}</div>
              <h2 style={{ margin: ".5rem 0 .25rem" }}>{t.event.title}</h2>
              <div className="small">{fmtDate(t.event.starts_at)} · {t.event.location}</div>
            </div>
            {t.status === "active" ? (
              <>
                <Qr code={t.ticket_code} />
                <code className="ticket">{t.ticket_code}</code>
                {t.checked_in_at
                  ? <p className="notice ok">Отмечено: {fmtDate(t.checked_in_at)}</p>
                  : new Date(t.event.starts_at) > new Date()
                    ? <button className="secondary" onClick={() => cancel(t)}>Отменить регистрацию</button>
                    : <p className="muted small">Мероприятие началось — отменить регистрацию нельзя.</p>}
              </>
            ) : (
              <p className="notice warn">Билет недействителен: регистрация отменена {fmtDate(t.cancelled_at)}.</p>
            )}
          </article>
        ))}
      </div>
    </>
  );
}

export default function TicketsPage() {
  return <Shell roles={["student"]}>{() => <Tickets />}</Shell>;
}

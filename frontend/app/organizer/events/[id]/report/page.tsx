"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { Shell } from "../../../../components/Shell";
import { api, apiRaw, ApiError, fmtDate, type Report } from "../../../../lib/api";

function ReportView({ eventId }: { eventId: string }) {
  const [rep, setRep] = useState<Report | null>(null);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    try { setRep((await api<Report>(`/events/${eventId}/report`)).data); setError(null); }
    catch (e) { setError(e instanceof ApiError && e.status === 403 ? "Нет доступа к отчёту этого мероприятия." : "Не удалось загрузить отчёт."); }
  }, [eventId]);
  useEffect(() => { load(); const id = setInterval(load, 5000); return () => clearInterval(id); }, [load]);

  async function downloadCsv() {
    const res = await apiRaw(`/events/${eventId}/report.csv`);
    if (!res.ok) { setError("Не удалось скачать CSV"); return; }
    const url = URL.createObjectURL(await res.blob());
    const a = document.createElement("a");
    a.href = url;
    a.download = `aiqas-event-${eventId}-report.csv`;
    a.click();
    URL.revokeObjectURL(url);
  }

  if (error) return <p className="notice bad">{error}</p>;
  if (!rep) return <p className="muted">Загрузка…</p>;
  const t = rep.totals;
  const stats: [string, number][] = [
    ["Мест", t.capacity], ["Зарегистрировано", t.active_registrations], ["Пришли", t.attended],
    ["Не пришли", t.no_show], ["Отменили", t.cancelled_registrations], ["Свободно", t.seats_left],
    ["Сканирований", t.scan_attempts], ["Повторных", t.repeated_scans], ["Отклонено", t.rejected_scans],
  ];

  return (
    <div className="stack">
      <div className="row"><Link href="/organizer">← Мои мероприятия</Link><Link href={`/organizer/events/${eventId}/scan`}>Отметка QR →</Link></div>
      <h1>Отчёт · {rep.event.title}</h1>
      <p className="muted small">{fmtDate(rep.event.starts_at)} · {rep.event.location} · сформирован {fmtDate(rep.generated_at)}</p>
      <div className="stats">{stats.map(([k, v]) => <div key={k} className="stat"><span className="muted small">{k}</span><b>{v}</b></div>)}</div>
      <p className={`notice ${rep.consistent ? "ok" : "bad"}`}>
        {rep.consistent ? "Сверка пройдена: счётчик мест совпадает с сохранёнными регистрациями и отметками."
          : "Расхождение между счётчиком мест и сохранёнными записями!"}
      </p>
      <div className="row"><button onClick={downloadCsv}>Скачать CSV</button></div>
      <div className="card">
        <table>
          <thead><tr><th>Участник</th><th>Статус</th><th>Регистрация</th><th>Посещение</th></tr></thead>
          <tbody>
            {rep.rows.length === 0 && <tr><td colSpan={4} className="muted">Регистраций нет</td></tr>}
            {rep.rows.map((r) => (
              <tr key={r.registration_id}>
                <td>{r.student_name}<div className="muted small">{r.student_email}</div></td>
                <td><span className={`pill ${r.status}`}>{r.status === "active" ? "активна" : "отменена"}</span></td>
                <td>{fmtDate(r.registered_at)}</td>
                <td>{r.checked_in_at ? fmtDate(r.checked_in_at) : <span className="muted">—</span>}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

export default function ReportPage() {
  const { id } = useParams<{ id: string }>();
  return <Shell roles={["organizer", "admin"]}>{() => <ReportView eventId={id} />}</Shell>;
}

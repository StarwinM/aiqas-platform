"use client";

import jsQR from "jsqr";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useCallback, useEffect, useRef, useState, type FormEvent } from "react";
import { Shell } from "../../../../components/Shell";
import { api, fmtDate, type CheckInResult, type EventT } from "../../../../lib/api";

const LABELS: Record<CheckInResult["result"], { kind: "ok" | "warn" | "bad"; text: string }> = {
  checked_in: { kind: "ok", text: "Посещение отмечено" },
  already_checked_in: { kind: "warn", text: "Уже отмечен ранее — повторная отметка не создана" },
  unknown_ticket: { kind: "bad", text: "Билет не найден" },
  wrong_event: { kind: "bad", text: "Билет на другое мероприятие" },
  cancelled_ticket: { kind: "bad", text: "Билет отменён" },
  too_early: { kind: "bad", text: "Рано: отметка открывается за 2 часа до начала" },
  event_ended: { kind: "bad", text: "Мероприятие уже закончилось" },
};

type LogItem = CheckInResult & { at: string; code: string };

function Scanner({ eventId }: { eventId: string }) {
  const [event, setEvent] = useState<EventT | null>(null);
  const [log, setLog] = useState<LogItem[]>([]);
  const [manual, setManual] = useState("");
  const [cameraOn, setCameraOn] = useState(false);
  const [cameraError, setCameraError] = useState<string | null>(null);
  const videoRef = useRef<HTMLVideoElement>(null);
  const lastRef = useRef<{ code: string; t: number }>({ code: "", t: 0 });

  useEffect(() => { api<EventT>(`/events/${eventId}`).then((r) => setEvent(r.data)).catch(() => {}); }, [eventId]);

  const submit = useCallback(async (code: string) => {
    code = code.trim();
    if (!code) return;
    try {
      const r = await api<CheckInResult>(`/events/${eventId}/check-ins`, { method: "POST", body: JSON.stringify({ ticket_code: code }) });
      setLog((l) => [{ ...r.data, code, at: new Date().toISOString() }, ...l].slice(0, 30));
    } catch {
      setLog((l) => [{ result: "unknown_ticket" as const, code, at: new Date().toISOString(), student_name: "ошибка запроса" }, ...l]);
    }
  }, [eventId]);

  // Camera scanning with jsQR. The same code seen within 3 s is ignored on the
  // client only to avoid noise; the server stays correct for any number of scans.
  useEffect(() => {
    if (!cameraOn) return;
    let stream: MediaStream | null = null;
    let raf = 0;
    const canvas = document.createElement("canvas");
    const ctx = canvas.getContext("2d", { willReadFrequently: true });
    (async () => {
      try {
        stream = await navigator.mediaDevices.getUserMedia({ video: { facingMode: "environment" } });
        const v = videoRef.current!;
        v.srcObject = stream;
        await v.play();
        const tick = () => {
          if (v.readyState === v.HAVE_ENOUGH_DATA && ctx) {
            canvas.width = v.videoWidth;
            canvas.height = v.videoHeight;
            ctx.drawImage(v, 0, 0);
            const img = ctx.getImageData(0, 0, canvas.width, canvas.height);
            const qr = jsQR(img.data, img.width, img.height, { inversionAttempts: "dontInvert" });
            const now = Date.now();
            if (qr?.data && (qr.data !== lastRef.current.code || now - lastRef.current.t > 3000)) {
              lastRef.current = { code: qr.data, t: now };
              submit(qr.data);
            }
          }
          raf = requestAnimationFrame(tick);
        };
        tick();
      } catch {
        setCameraError("Камера недоступна. Нужен доступ к камере и адрес localhost или HTTPS. Можно ввести код вручную.");
        setCameraOn(false);
      }
    })();
    return () => { cancelAnimationFrame(raf); stream?.getTracks().forEach((t) => t.stop()); };
  }, [cameraOn, submit]);

  function onManual(e: FormEvent) { e.preventDefault(); submit(manual); setManual(""); }

  return (
    <div className="stack">
      <div className="row"><Link href="/organizer">← Мои мероприятия</Link><Link href={`/organizer/events/${eventId}/report`}>Отчёт →</Link></div>
      <h1>Отметка посещения{event ? ` · ${event.title}` : ""}</h1>
      <div className="grid">
        <div className="card stack">
          <h2>Камера</h2>
          {cameraOn ? <video ref={videoRef} className="scanner" muted playsInline /> : null}
          <button onClick={() => { setCameraError(null); setCameraOn((v) => !v); }}>{cameraOn ? "Остановить камеру" : "Включить камеру"}</button>
          {cameraError && <p className="notice warn">{cameraError}</p>}
          <form className="stack" onSubmit={onManual}>
            <label>Код билета вручную<input value={manual} onChange={(e) => setManual(e.target.value)} placeholder="например, A1B2C3…" /></label>
            <button type="submit" className="secondary">Отметить</button>
          </form>
        </div>
        <div className="card">
          <h2>Сканирования</h2>
          {log.length === 0 && <p className="muted small">Пока ничего не отсканировано.</p>}
          <ul className="scan-log">
            {log.map((item, i) => (
              <li key={i}>
                <span className={`notice ${LABELS[item.result].kind}`}>{LABELS[item.result].text}</span>{" "}
                <b>{item.student_name ?? ""}</b>
                <div className="muted small">{fmtDate(item.at)}{item.checked_in_at && item.result === "already_checked_in" ? ` · первая отметка ${fmtDate(item.checked_in_at)}` : ""}</div>
              </li>
            ))}
          </ul>
        </div>
      </div>
    </div>
  );
}

export default function ScanPage() {
  const { id } = useParams<{ id: string }>();
  return <Shell roles={["organizer", "admin"]}>{() => <Scanner eventId={id} />}</Shell>;
}

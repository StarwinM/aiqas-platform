"use client";

export type Role = "student" | "organizer" | "admin";
export type User = { id: number; email: string; full_name: string; role: Role };
export type EventT = {
  id: number; club_id: number; club_name: string; title: string; description: string;
  location: string; starts_at: string; ends_at: string; registration_deadline: string; capacity: number; registered_count: number;
  seats_left: number; status: "draft" | "published" | "cancelled"; published_at?: string;
};
export type Registration = {
  id: number; event_id: number; user_id: number; status: "active" | "cancelled";
  ticket_code: string; created_at: string; cancelled_at?: string;
};
export type Ticket = Registration & { event: EventT; checked_in_at?: string };
export type CheckInResult = {
  result: "checked_in" | "already_checked_in" | "unknown_ticket" | "wrong_event" | "cancelled_ticket"
    | "too_early" | "event_ended";
  registration_id?: number; student_name?: string; checked_in_at?: string;
};
export type Report = {
  event: EventT; generated_at: string; consistent: boolean;
  totals: {
    capacity: number; active_registrations: number; cancelled_registrations: number; attended: number;
    no_show: number; seats_left: number; scan_attempts: number; repeated_scans: number; rejected_scans: number;
  };
  rows: { registration_id: number; student_name: string; student_email: string; status: string;
    registered_at: string; cancelled_at?: string; checked_in_at?: string }[];
};

export class ApiError extends Error {
  constructor(public status: number, public code: string, message: string, public fields?: Record<string, string>) {
    super(message);
  }
}

const TOKEN_KEY = "aiqas.token";
const USER_KEY = "aiqas.user";

function storage(): Storage | null {
  try { return window.localStorage; } catch { return null; }
}

export function session(): { token: string; user: User } | null {
  const s = storage();
  const token = s?.getItem(TOKEN_KEY);
  const user = s?.getItem(USER_KEY);
  if (!token || !user) return null;
  try { return { token, user: JSON.parse(user) as User }; } catch { return null; }
}

export function saveSession(token: string, user: User) {
  storage()?.setItem(TOKEN_KEY, token);
  storage()?.setItem(USER_KEY, JSON.stringify(user));
}

export function clearSession() {
  storage()?.removeItem(TOKEN_KEY);
  storage()?.removeItem(USER_KEY);
}

export async function apiRaw(path: string, init: RequestInit = {}): Promise<Response> {
  const headers = new Headers(init.headers);
  const s = session();
  if (s) headers.set("Authorization", `Bearer ${s.token}`);
  if (init.body) headers.set("Content-Type", "application/json");
  const res = await fetch(`/api${path}`, { ...init, headers, cache: "no-store" });
  if (res.status === 401) {
    clearSession();
    if (typeof window !== "undefined" && window.location.pathname !== "/") window.location.href = "/";
  }
  return res;
}

export async function api<T>(path: string, init: RequestInit = {}): Promise<{ status: number; data: T }> {
  const res = await apiRaw(path, init);
  const text = await res.text();
  const data = text ? JSON.parse(text) : null;
  if (!res.ok) {
    throw new ApiError(res.status, data?.error ?? "error", data?.message ?? res.statusText, data?.fields);
  }
  return { status: res.status, data: data as T };
}

export const fmtDate = (iso?: string) =>
  iso ? new Date(iso).toLocaleString("ru-RU", { dateStyle: "medium", timeStyle: "short" }) : "—";

export const homeFor = (role: Role) => (role === "student" ? "/events" : "/organizer");

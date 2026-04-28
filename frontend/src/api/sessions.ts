import { client, API_BASE, getToken } from "./client";
import type { Session, SessionListItem } from "./types";

export async function listSessions(): Promise<SessionListItem[]> {
  const r = await client.get<SessionListItem[]>("/sessions");
  return r.data ?? [];
}

export async function getSession(id: string): Promise<Session> {
  const r = await client.get<Session>(`/sessions/${id}`);
  return r.data;
}

export async function createSession(source: "text" | "url", content: string): Promise<Session> {
  const r = await client.post<Session>("/sessions", { source, content });
  return r.data;
}

export async function deleteSession(id: string): Promise<void> {
  await client.delete(`/sessions/${id}`);
}

export async function regenerateSession(id: string): Promise<void> {
  await client.post(`/sessions/${id}/regenerate`);
}

export async function generateInterviewAnswer(id: string, question: string): Promise<string> {
  const r = await client.post<{ answer: string }>(`/sessions/${id}/interview-answer`, { question });
  return r.data.answer;
}

export function pdfUrl(id: string, opts: { download?: boolean } = {}): string {
  const tok = getToken() ?? "";
  const dl = opts.download ? "&dl=1" : "";
  return `${API_BASE}/api/sessions/${id}/cv.pdf?token=${encodeURIComponent(tok)}${dl}`;
}

export function texUrl(id: string, opts: { download?: boolean } = {}): string {
  const tok = getToken() ?? "";
  const dl = opts.download ? "&dl=1" : "";
  return `${API_BASE}/api/sessions/${id}/cv.tex?token=${encodeURIComponent(tok)}${dl}`;
}

export function coverUrl(id: string, opts: { download?: boolean } = {}): string {
  const tok = getToken() ?? "";
  const dl = opts.download ? "&dl=1" : "";
  return `${API_BASE}/api/sessions/${id}/cover-letter.md?token=${encodeURIComponent(tok)}${dl}`;
}

import { client, API_BASE, getToken } from "./client";
import type { ChatMessage } from "./types";

export async function getHistory(sessionId: string): Promise<ChatMessage[]> {
  const r = await client.get<ChatMessage[]>(`/sessions/${sessionId}/chat`);
  return r.data ?? [];
}

// Stream the assistant response token-by-token via SSE.
// Returns the final assembled assistant text once the stream ends.
export async function streamMessage(
  sessionId: string,
  message: string,
  onDelta: (delta: string) => void,
  signal?: AbortSignal,
): Promise<string> {
  const res = await fetch(`${API_BASE}/api/sessions/${sessionId}/chat`, {
    method: "POST",
    headers: {
      Authorization: `Bearer ${getToken() ?? ""}`,
      "Content-Type": "application/json",
      Accept: "text/event-stream",
    },
    body: JSON.stringify({ message }),
    signal,
  });
  if (!res.ok || !res.body) {
    throw new Error(`chat request failed: ${res.status}`);
  }
  const reader = res.body.getReader();
  const decoder = new TextDecoder();
  let buf = "";
  let assembled = "";
  for (;;) {
    const { done, value } = await reader.read();
    if (done) break;
    buf += decoder.decode(value, { stream: true });
    const events = buf.split("\n\n");
    buf = events.pop() ?? "";
    for (const ev of events) {
      const lines = ev.split("\n");
      let eventName = "message";
      const dataLines: string[] = [];
      for (const line of lines) {
        if (line.startsWith("event: ")) eventName = line.slice(7).trim();
        else if (line.startsWith("data: ")) dataLines.push(line.slice(6));
      }
      const data = dataLines.join("\n");
      if (!data) continue;
      if (eventName === "done") return assembled;
      if (eventName === "error") {
        try {
          const msg = JSON.parse(data);
          throw new Error(typeof msg === "string" ? msg : JSON.stringify(msg));
        } catch (e) {
          throw e;
        }
      }
      try {
        const delta = JSON.parse(data) as string;
        assembled += delta;
        onDelta(delta);
      } catch {
        // ignore malformed
      }
    }
  }
  return assembled;
}

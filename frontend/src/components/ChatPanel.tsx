import { useEffect, useRef, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { getHistory, streamMessage } from "@/api/chat";
import { Markdown } from "@/components/ui/Markdown";
import { Button } from "@/components/ui/Button";
import { Textarea } from "@/components/ui/Input";
import { Send } from "lucide-react";

export function ChatPanel({ sessionId }: { sessionId: string }) {
  const qc = useQueryClient();
  const history = useQuery({
    queryKey: ["chat", sessionId],
    queryFn: () => getHistory(sessionId),
  });
  const [input, setInput] = useState("");
  const [streaming, setStreaming] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const scrollRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    scrollRef.current?.scrollTo({ top: scrollRef.current.scrollHeight, behavior: "smooth" });
  }, [history.data, streaming]);

  async function send() {
    const msg = input.trim();
    if (!msg || busy) return;
    setBusy(true);
    setError(null);
    setStreaming("");
    setInput("");
    // optimistic user message: refetch will replace it
    qc.setQueryData(["chat", sessionId], (prev: any[] | undefined) => [
      ...(prev ?? []),
      { id: "tmp", session_id: sessionId, role: "user", content: msg, created_at: new Date().toISOString() },
    ]);
    try {
      await streamMessage(sessionId, msg, (delta) => setStreaming((s) => (s ?? "") + delta));
      await qc.invalidateQueries({ queryKey: ["chat", sessionId] });
    } catch (e: any) {
      setError(e.message ?? String(e));
    } finally {
      setStreaming(null);
      setBusy(false);
    }
  }

  return (
    <div className="flex h-full flex-col">
      <div ref={scrollRef} className="flex-1 space-y-3 overflow-auto px-4 py-4" data-testid="chat-history">
        {(history.data ?? []).filter((m) => m.id !== "tmp").map((m) => (
          <Bubble key={m.id} role={m.role} content={m.content} />
        ))}
        {history.data?.some((m) => m.id === "tmp") && (
          <Bubble role="user" content={(history.data ?? []).find((m) => m.id === "tmp")!.content} />
        )}
        {streaming !== null && <Bubble role="assistant" content={streaming || "…"} streaming />}
        {error && <div className="rounded-md border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-700">{error}</div>}
      </div>
      <div className="border-t border-zinc-200 bg-white px-3 py-3">
        <div className="flex gap-2">
          <Textarea
            rows={2}
            value={input}
            onChange={(e) => setInput(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) {
                e.preventDefault();
                send();
              }
            }}
            placeholder="Ask a follow-up question or paste an interviewer's prompt… (Cmd/Ctrl+Enter to send)"
            data-testid="chat-input"
          />
          <Button onClick={send} disabled={busy || !input.trim()} data-testid="chat-send" size="md">
            <Send className="h-4 w-4" />
          </Button>
        </div>
      </div>
    </div>
  );
}

function Bubble({ role, content, streaming }: { role: string; content: string; streaming?: boolean }) {
  const isUser = role === "user";
  return (
    <div className={`flex ${isUser ? "justify-end" : "justify-start"}`}>
      <div
        className={`max-w-[80%] rounded-lg px-3 py-2 text-sm ${
          isUser ? "bg-zinc-900 text-white" : "border border-zinc-200 bg-white text-zinc-800"
        }`}
      >
        {isUser ? <div className="whitespace-pre-wrap">{content}</div> : <Markdown>{content}</Markdown>}
        {streaming && (
          <span className="ml-1 text-zinc-400">
            <span className="dot" />
            <span className="dot" />
            <span className="dot" />
          </span>
        )}
      </div>
    </div>
  );
}

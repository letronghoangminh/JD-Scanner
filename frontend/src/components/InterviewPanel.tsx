import { useState } from "react";
import type { InterviewQuestions, InterviewQuestion } from "@/api/types";
import { ChevronRight, Sparkles, Loader2 } from "lucide-react";
import { cn } from "@/lib/cn";
import { Button } from "@/components/ui/Button";
import { generateInterviewAnswer } from "@/api/sessions";
import { Markdown } from "@/components/ui/Markdown";

const groups: Array<{ key: keyof InterviewQuestions; label: string }> = [
  { key: "theory", label: "Theory" },
  { key: "handson", label: "Hands-on" },
  { key: "scenario", label: "Scenario" },
];

export function InterviewPanel({
  data,
  sessionId,
  ready,
}: {
  data: InterviewQuestions | null;
  sessionId: string;
  ready: boolean;
}) {
  if (!data) return <div className="p-8 text-sm text-zinc-500">Questions will appear once generation finishes.</div>;
  return (
    <div className="mx-auto max-w-3xl space-y-6 p-6" data-testid="interview-panel">
      {groups.map((g) => (
        <section key={g.key}>
          <h2 className="mb-2 text-sm font-semibold uppercase tracking-wide text-zinc-700">{g.label}</h2>
          <ul className="space-y-2">
            {(data[g.key] ?? []).map((q, i) => (
              <Question key={`${g.key}-${i}`} q={q} sessionId={sessionId} ready={ready} />
            ))}
          </ul>
        </section>
      ))}
    </div>
  );
}

function Question({ q, sessionId, ready }: { q: InterviewQuestion; sessionId: string; ready: boolean }) {
  const [open, setOpen] = useState(false);
  const [answer, setAnswer] = useState<string>("");
  const [loading, setLoading] = useState(false);
  const [err, setErr] = useState<string>("");

  const generate = async (e: React.MouseEvent) => {
    e.stopPropagation();
    setLoading(true);
    setErr("");
    setOpen(true);
    try {
      const a = await generateInterviewAnswer(sessionId, q.q);
      setAnswer(a);
    } catch (e: any) {
      setErr(e?.response?.data?.error ?? e?.message ?? "Failed to generate");
    } finally {
      setLoading(false);
    }
  };

  return (
    <li className="rounded-md border border-zinc-200 bg-white">
      <div className="flex items-start gap-2 px-3 py-2">
        <button
          onClick={() => setOpen((s) => !s)}
          className="flex flex-1 items-start gap-2 text-left text-sm hover:bg-zinc-50"
        >
          <ChevronRight className={cn("mt-0.5 h-4 w-4 text-zinc-400 transition-transform", open && "rotate-90")} />
          <span>{q.q}</span>
        </button>
        <Button
          variant="outline"
          size="sm"
          onClick={generate}
          disabled={!ready || loading}
          data-testid="gen-answer"
          className="shrink-0"
        >
          {loading ? <Loader2 className="h-3 w-3 animate-spin" /> : <Sparkles className="h-3 w-3" />}
          {loading ? "Generating…" : answer ? "Regenerate" : "Generate answer"}
        </Button>
      </div>
      {open && (
        <div className="space-y-2 border-t border-zinc-100 bg-zinc-50 px-3 py-2 text-xs text-zinc-700">
          {q.hint && (
            <div>
              <span className="font-medium">Hint:</span> {q.hint}
            </div>
          )}
          {err && <div className="text-red-700">{err}</div>}
          {answer && (
            <div className="rounded-md border border-zinc-200 bg-white p-3" data-testid="answer-body">
              <div className="mb-1 text-[11px] font-semibold uppercase tracking-wide text-zinc-500">Suggested answer</div>
              <div className="prose prose-sm max-w-none text-sm text-zinc-800">
                <Markdown>{answer}</Markdown>
              </div>
            </div>
          )}
        </div>
      )}
    </li>
  );
}

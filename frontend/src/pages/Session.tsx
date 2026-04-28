import { useParams, useNavigate } from "react-router-dom";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { getSession, regenerateSession, deleteSession, pdfUrl, texUrl, coverUrl } from "@/api/sessions";
import { Tabs } from "@/components/ui/Tabs";
import { Markdown } from "@/components/ui/Markdown";
import { Button } from "@/components/ui/Button";
import { StatusDot } from "@/components/ui/StatusDot";
import { ChatPanel } from "@/components/ChatPanel";
import { InterviewPanel } from "@/components/InterviewPanel";
import { OverviewPanel } from "@/components/OverviewPanel";
import { Download, RefreshCcw, FileText, Code2, Loader2, Eye, Trash2 } from "lucide-react";
import { useState } from "react";
import type { Session as SessionT } from "@/api/types";

export default function Session() {
  const { id = "" } = useParams<{ id: string }>();
  const nav = useNavigate();
  const qc = useQueryClient();
  const [tab, setTab] = useState("overview");

  const session = useQuery({
    queryKey: ["session", id],
    queryFn: () => getSession(id),
    refetchInterval: (q) => {
      const s = q.state.data;
      if (s && (s.status === "pending" || s.status === "generating")) return 2000;
      return false;
    },
    enabled: Boolean(id),
  });

  const regenerate = useMutation({
    mutationFn: () => regenerateSession(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["session", id] });
      qc.invalidateQueries({ queryKey: ["sessions"] });
    },
  });

  const remove = useMutation({
    mutationFn: () => deleteSession(id),
    onSuccess: () => {
      qc.removeQueries({ queryKey: ["session", id] });
      qc.invalidateQueries({ queryKey: ["sessions"] });
      nav("/", { replace: true });
    },
  });

  if (!session.data) {
    return <div className="flex h-full items-center justify-center text-sm text-zinc-500">Loading session…</div>;
  }
  const s = session.data;
  const isWorking = s.status === "pending" || s.status === "generating";

  return (
    <div className="flex h-full flex-col">
      <header className="flex items-center justify-between border-b border-zinc-200 bg-white px-6 py-3">
        <div>
          <div className="flex items-center gap-2">
            <StatusDot status={s.status} />
            <h1 className="text-base font-semibold" data-testid="session-title">{s.title}</h1>
            {s.status === "ready" && typeof s.match_score === "number" && s.match_score > 0 && (
              <ScoreBadge score={s.match_score} />
            )}
          </div>
          {s.jd_url && (
            <a className="text-xs text-zinc-500 hover:underline" href={s.jd_url} target="_blank" rel="noreferrer">
              {s.jd_url}
            </a>
          )}
        </div>
        <div className="flex items-center gap-2">
          {s.status === "ready" && (
            <Button variant="outline" size="sm" onClick={() => regenerate.mutate()}>
              <RefreshCcw className="h-4 w-4" /> Regenerate
            </Button>
          )}
          <Button
            variant="outline"
            size="sm"
            className="text-red-600 hover:bg-red-50 hover:text-red-700"
            onClick={() => {
              if (confirm("Delete this session? This cannot be undone.")) remove.mutate();
            }}
            data-testid="delete-session"
          >
            <Trash2 className="h-4 w-4" /> Delete
          </Button>
        </div>
      </header>

      {s.status === "failed" && (
        <div className="border-b border-red-200 bg-red-50 px-6 py-3 text-sm text-red-700">
          <strong>Generation failed:</strong> {s.error}
          <Button className="ml-3" size="sm" variant="outline" onClick={() => regenerate.mutate()}>
            Retry
          </Button>
        </div>
      )}

      {isWorking && (
        <div className="flex items-center gap-2 border-b border-amber-200 bg-amber-50 px-6 py-3 text-sm text-amber-800">
          <Loader2 className="h-4 w-4 animate-spin" />
          Generating CV, cover letter, and interview questions… (~30 s)
        </div>
      )}

      <div className="flex-1 overflow-hidden">
        <Tabs
          value={tab}
          onValueChange={setTab}
          tabs={[
            { id: "overview", label: "Overview", content: <OverviewPanel session={s} /> },
            { id: "jd", label: "JD", content: <JDTab summary={s.jd_summary_md} raw={s.jd_raw_text} /> },
            { id: "cv", label: "CV", content: <CVTab id={id} ready={s.status === "ready"} latex={s.cv_latex} /> },
            { id: "cover", label: "Cover Letter", content: <CoverTab md={s.cover_letter_md} id={id} ready={s.status === "ready"} /> },
            { id: "interview", label: "Interview", content: <InterviewPanel sessionId={id} data={s.interview_questions} ready={s.status === "ready"} /> },
            { id: "chat", label: "Chat", content: <ChatPanel sessionId={id} /> },
          ]}
        />
      </div>
    </div>
  );
}

function ScoreBadge({ score }: { score: number }) {
  const tone =
    score >= 80 ? "bg-emerald-100 text-emerald-700"
      : score >= 60 ? "bg-amber-100 text-amber-700"
        : "bg-red-100 text-red-700";
  return (
    <span
      className={`ml-2 inline-flex items-center rounded-full px-2 py-0.5 text-xs font-semibold ${tone}`}
      data-testid="match-score-badge"
      title="Match score"
    >
      {score}/100
    </span>
  );
}

function JDTab({ summary, raw }: { summary: string; raw: string }) {
  return (
    <div className="mx-auto max-w-3xl p-6">
      {summary ? (
        <Markdown>{summary}</Markdown>
      ) : (
        <div className="text-sm text-zinc-500">Summary will appear once generation finishes.</div>
      )}
      {raw && (
        <details className="mt-8">
          <summary className="cursor-pointer text-xs text-zinc-500">Show raw JD</summary>
          <pre className="mt-2 whitespace-pre-wrap rounded-md bg-zinc-100 p-3 text-xs text-zinc-700">{raw}</pre>
        </details>
      )}
    </div>
  );
}

function CVTab({ id, ready, latex }: { id: string; ready: boolean; latex: string }) {
  const [view, setView] = useState<"pdf" | "tex">("pdf");
  if (!ready) {
    return <div className="p-8 text-sm text-zinc-500">CV PDF will appear once generation finishes.</div>;
  }
  const pdf = pdfUrl(id);
  const pdfDl = pdfUrl(id, { download: true });
  const texDl = texUrl(id, { download: true });
  return (
    <div className="flex h-full flex-col">
      <div className="flex items-center justify-between gap-2 border-b border-zinc-200 bg-white px-4 py-2">
        <div className="flex rounded-md border border-zinc-200 bg-zinc-50 p-0.5" data-testid="cv-view-toggle">
          <button
            onClick={() => setView("pdf")}
            className={`flex items-center gap-1 rounded px-3 py-1 text-xs font-medium transition ${view === "pdf" ? "bg-white shadow-sm" : "text-zinc-500"}`}
            data-testid="cv-view-pdf"
          >
            <Eye className="h-3 w-3" /> PDF
          </button>
          <button
            onClick={() => setView("tex")}
            className={`flex items-center gap-1 rounded px-3 py-1 text-xs font-medium transition ${view === "tex" ? "bg-white shadow-sm" : "text-zinc-500"}`}
            data-testid="cv-view-tex"
          >
            <Code2 className="h-3 w-3" /> LaTeX
          </button>
        </div>
        <div className="flex items-center gap-2">
          <Button variant="outline" size="sm" onClick={() => download(pdfDl, "cv.pdf")} data-testid="download-pdf">
            <Download className="h-4 w-4" /> .pdf
          </Button>
          <Button variant="outline" size="sm" onClick={() => download(texDl, "cv.tex")} data-testid="download-tex">
            <Code2 className="h-4 w-4" /> .tex
          </Button>
          {view === "tex" && (
            <Button variant="outline" size="sm" onClick={() => navigator.clipboard.writeText(latex)} data-testid="copy-tex">
              <FileText className="h-4 w-4" /> Copy
            </Button>
          )}
        </div>
      </div>
      {view === "pdf" ? (
        <iframe title="CV preview" className="flex-1 w-full" src={pdf} data-testid="cv-iframe" />
      ) : (
        <pre
          className="flex-1 overflow-auto bg-zinc-900 px-4 py-3 font-mono text-xs leading-relaxed text-zinc-100"
          data-testid="cv-tex-source"
        >{latex}</pre>
      )}
    </div>
  );
}

function CoverTab({ md, id, ready }: { md: string; id: string; ready: boolean }) {
  if (!ready) return <div className="p-8 text-sm text-zinc-500">Cover letter will appear once generation finishes.</div>;
  return (
    <div className="mx-auto max-w-3xl p-6">
      <div className="mb-4 flex items-center justify-end gap-2">
        <Button
          variant="outline"
          size="sm"
          onClick={() => navigator.clipboard.writeText(md)}
        >
          <FileText className="h-4 w-4" /> Copy
        </Button>
        <Button variant="outline" size="sm" onClick={() => download(coverUrl(id, { download: true }), "cover-letter.md")} data-testid="download-cover">
          <Download className="h-4 w-4" /> .md
        </Button>
      </div>
      <Markdown>{md}</Markdown>
    </div>
  );
}

async function download(url: string, filename: string) {
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  a.remove();
}

// Keep type referenced.
export type { SessionT };

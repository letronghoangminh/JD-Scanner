import { useState } from "react";
import { useNavigate, Outlet, useLocation } from "react-router-dom";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Sidebar } from "@/components/Sidebar";
import { Card, CardBody, CardHeader, CardTitle } from "@/components/ui/Card";
import { Button } from "@/components/ui/Button";
import { Textarea, Input, Label } from "@/components/ui/Input";
import { createSession } from "@/api/sessions";

export default function Dashboard() {
  return (
    <div className="flex h-screen w-screen overflow-hidden">
      <Sidebar />
      <main className="flex-1 overflow-auto bg-zinc-50">
        <Outlet />
      </main>
    </div>
  );
}

export function NewSessionPanel() {
  const nav = useNavigate();
  const qc = useQueryClient();
  const loc = useLocation();
  const [mode, setMode] = useState<"url" | "text">("url");
  const [url, setUrl] = useState("");
  const [text, setText] = useState("");

  const create = useMutation({
    mutationFn: () => createSession(mode, mode === "url" ? url.trim() : text.trim()),
    onSuccess: (s) => {
      qc.invalidateQueries({ queryKey: ["sessions"] });
      nav(`/sessions/${s.id}`);
    },
  });

  return (
    <div className="mx-auto max-w-3xl p-8">
      <header className="mb-6">
        <h1 className="text-xl font-semibold tracking-tight">New session</h1>
        <p className="text-sm text-zinc-500">Paste a job description (text or URL) and we'll generate a tailored CV, cover letter, and interview prep.</p>
      </header>
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle>Job description</CardTitle>
            <div className="flex rounded-md border border-zinc-200 bg-zinc-50 p-0.5">
              <button
                onClick={() => setMode("url")}
                className={`rounded px-3 py-1 text-xs font-medium transition ${mode === "url" ? "bg-white shadow-sm" : "text-zinc-500"}`}
                data-testid="mode-url"
              >URL</button>
              <button
                onClick={() => setMode("text")}
                className={`rounded px-3 py-1 text-xs font-medium transition ${mode === "text" ? "bg-white shadow-sm" : "text-zinc-500"}`}
                data-testid="mode-text"
              >Text</button>
            </div>
          </div>
        </CardHeader>
        <CardBody className="space-y-4">
          {mode === "url" ? (
            <div>
              <Label>Job URL</Label>
              <Input
                value={url}
                onChange={(e) => setUrl(e.target.value)}
                placeholder="https://www.linkedin.com/jobs/view/4404972083"
                data-testid="jd-url"
              />
              <p className="mt-1 text-xs text-zinc-500">If the URL is auth-walled or the result looks empty, paste the JD text instead.</p>
            </div>
          ) : (
            <div>
              <Label>JD text</Label>
              <Textarea
                rows={14}
                value={text}
                onChange={(e) => setText(e.target.value)}
                placeholder="Paste the full job description…"
                data-testid="jd-text"
              />
            </div>
          )}
          <div className="flex items-center justify-end">
            <Button
              onClick={() => create.mutate()}
              disabled={create.isPending || (mode === "url" ? !url.trim() : !text.trim())}
              data-testid="submit-jd"
            >
              {create.isPending ? "Submitting…" : "Generate"}
            </Button>
          </div>
          {create.isError && (
            <div className="rounded-md border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-700">
              {(create.error as any)?.response?.data?.error ?? (create.error as Error).message}
            </div>
          )}
        </CardBody>
      </Card>
      <div className="hidden">{loc.pathname}</div>
    </div>
  );
}

import type { Session, MatchAnalysis, MissingCriterion } from "@/api/types";
import { Card, CardBody, CardHeader, CardTitle } from "@/components/ui/Card";
import { CheckCircle2, AlertTriangle, Info } from "lucide-react";

export function OverviewPanel({ session }: { session: Session }) {
  if (session.status !== "ready") {
    return (
      <div className="p-8 text-sm text-zinc-500" data-testid="overview-empty">
        The match analysis will appear once generation finishes.
      </div>
    );
  }
  const ma = session.match_analysis;
  const score = session.match_score ?? ma?.score ?? 0;
  if (!ma) {
    return (
      <div className="p-8 text-sm text-zinc-500" data-testid="overview-missing">
        Match analysis isn't available for this session. Click <strong>Regenerate</strong> in the header to retry.
      </div>
    );
  }
  return (
    <div className="mx-auto max-w-4xl space-y-6 p-6" data-testid="overview-panel">
      <div className="flex flex-col items-stretch gap-4 sm:flex-row sm:items-center">
        <ScoreRing score={score} />
        <div className="flex-1">
          <h2 className="text-sm font-semibold uppercase tracking-wide text-zinc-700">Match summary</h2>
          <p className="mt-1 text-sm text-zinc-700">{ma.summary || "No summary."}</p>
          {ma.keyword_tags?.length > 0 && (
            <div className="mt-3 flex flex-wrap gap-1.5" data-testid="overview-tags">
              {ma.keyword_tags.map((t) => (
                <span key={t} className="rounded-full bg-zinc-100 px-2 py-0.5 text-xs text-zinc-700">{t}</span>
              ))}
            </div>
          )}
        </div>
      </div>

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <BreakdownCard label="Years of experience" value={ma.breakdown?.yoe_score ?? 0} hint={yoeHint(ma)} />
        <BreakdownCard label="Requirements match" value={ma.breakdown?.requirements_score ?? 0} hint={`${ma.matched_criteria?.length ?? 0} matched · ${ma.missing_criteria?.length ?? 0} missing`} />
        <BreakdownCard label="Keywords match" value={ma.breakdown?.keywords_score ?? 0} hint={`${ma.keyword_tags?.length ?? 0} tags`} />
      </div>

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-sm">
              <CheckCircle2 className="h-4 w-4 text-emerald-600" /> Matched criteria
            </CardTitle>
          </CardHeader>
          <CardBody>
            {ma.matched_criteria?.length ? (
              <ul className="space-y-2 text-sm" data-testid="matched-list">
                {ma.matched_criteria.map((m, i) => (
                  <li key={i} className="rounded-md border border-emerald-200 bg-emerald-50 p-2">
                    <div className="font-medium text-emerald-800">{m.criterion}</div>
                    {m.evidence && <div className="text-xs text-emerald-900/80">{m.evidence}</div>}
                  </li>
                ))}
              </ul>
            ) : (
              <div className="text-xs text-zinc-500">None identified.</div>
            )}
          </CardBody>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-sm">
              <AlertTriangle className="h-4 w-4 text-amber-600" /> Missing / weak criteria
            </CardTitle>
          </CardHeader>
          <CardBody>
            {ma.missing_criteria?.length ? (
              <ul className="space-y-2 text-sm" data-testid="missing-list">
                {ma.missing_criteria.map((m, i) => (
                  <li key={i} className="flex items-start gap-2 rounded-md border border-zinc-200 bg-white p-2">
                    <SeverityChip s={m.severity} />
                    <span>{m.criterion}</span>
                  </li>
                ))}
              </ul>
            ) : (
              <div className="text-xs text-zinc-500">No major gaps detected.</div>
            )}
          </CardBody>
        </Card>
      </div>
    </div>
  );
}

function yoeHint(ma: MatchAnalysis): string {
  const req = ma.yoe?.required ?? "—";
  const cand = ma.yoe?.candidate ?? "—";
  const met = ma.yoe?.met ? "met" : "not met";
  return `Required: ${req} · Candidate: ${cand} · ${met}`;
}

function ScoreRing({ score }: { score: number }) {
  const pct = Math.max(0, Math.min(100, score));
  const tone =
    pct >= 80 ? "ring-emerald-500 text-emerald-700"
      : pct >= 60 ? "ring-amber-500 text-amber-700"
        : "ring-red-500 text-red-700";
  return (
    <div
      className={`mx-auto flex h-28 w-28 flex-col items-center justify-center rounded-full bg-white ring-4 ${tone} sm:mx-0`}
      data-testid="overview-score"
    >
      <span className="text-3xl font-bold tabular-nums">{pct}</span>
      <span className="text-[10px] uppercase tracking-wide text-zinc-500">match score</span>
    </div>
  );
}

function BreakdownCard({ label, value, hint }: { label: string; value: number; hint: string }) {
  const pct = Math.max(0, Math.min(100, value));
  const bar =
    pct >= 80 ? "bg-emerald-500"
      : pct >= 60 ? "bg-amber-500"
        : "bg-red-500";
  return (
    <Card>
      <CardBody>
        <div className="flex items-baseline justify-between">
          <span className="text-xs font-medium uppercase tracking-wide text-zinc-500">{label}</span>
          <span className="text-lg font-semibold tabular-nums">{pct}</span>
        </div>
        <div className="mt-2 h-2 overflow-hidden rounded-full bg-zinc-100">
          <div className={`h-full ${bar}`} style={{ width: `${pct}%` }} />
        </div>
        <div className="mt-2 flex items-start gap-1 text-[11px] text-zinc-500">
          <Info className="mt-0.5 h-3 w-3" />
          <span>{hint}</span>
        </div>
      </CardBody>
    </Card>
  );
}

function SeverityChip({ s }: { s: MissingCriterion["severity"] }) {
  const tone =
    s === "high" ? "bg-red-100 text-red-700"
      : s === "medium" ? "bg-amber-100 text-amber-700"
        : "bg-zinc-100 text-zinc-600";
  return (
    <span className={`mt-0.5 inline-block rounded px-1.5 py-0.5 text-[10px] font-semibold uppercase ${tone}`}>
      {s}
    </span>
  );
}

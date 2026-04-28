import { useState, useEffect } from "react";
import { useNavigate } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Button } from "@/components/ui/Button";
import { Input, Label, Textarea } from "@/components/ui/Input";
import { Card, CardBody, CardHeader, CardTitle } from "@/components/ui/Card";
import { upsertProfile, getProfile } from "@/api/profile";
import type { ProfileInput } from "@/api/types";
import { FileText, X } from "lucide-react";

const BEHAVIORAL_PLACEHOLDER = `## Tell me about yourself
I'm a DevOps engineer with N years of experience…

## Greatest strength
…

## Greatest weakness
…

## A time you handled a conflict with a teammate
…

## Why are you looking for a new role
…

## Where do you see yourself in 5 years
…
`;

export default function Setup() {
  const nav = useNavigate();
  const qc = useQueryClient();
  const existing = useQuery({ queryKey: ["profile"], queryFn: getProfile });
  const isEditing = Boolean(existing.data);

  const [step, setStep] = useState(0);
  const [data, setData] = useState<ProfileInput>({
    full_name: "",
    email: "",
    phone: "",
    location: "",
    linkedin_url: "",
    github_url: "",
    blog_url: "",
    linkedin_text: "",
    behavioral_qa: [],
    behavioral_md: "",
  });
  const [cvFile, setCvFile] = useState<File | null>(null);
  const [linkedinFile, setLinkedinFile] = useState<File | null>(null);

  // Hydrate from existing profile when editing.
  useEffect(() => {
    const p = existing.data;
    if (!p) return;
    let md = p.behavioral_md ?? "";
    if (!md && p.behavioral_qa?.length) {
      md = p.behavioral_qa
        .filter((qa) => qa.question || qa.answer)
        .map((qa) => `## ${qa.question}\n${qa.answer}`)
        .join("\n\n");
    }
    setData({
      full_name: p.full_name ?? "",
      email: p.email ?? "",
      phone: p.phone ?? "",
      location: p.location ?? "",
      linkedin_url: p.linkedin_url ?? "",
      github_url: p.github_url ?? "",
      blog_url: p.blog_url ?? "",
      linkedin_text: p.linkedin_text ?? "",
      behavioral_qa: p.behavioral_qa ?? [],
      behavioral_md: md,
    });
  }, [existing.data]);

  const save = useMutation({
    mutationFn: () => upsertProfile(data, cvFile ?? undefined, linkedinFile ?? undefined),
    onSuccess: (p) => {
      qc.setQueryData(["profile"], p);
      nav("/", { replace: true });
    },
  });

  const cancel = () => {
    if (isEditing) {
      nav("/", { replace: true });
    }
  };

  return (
    <div className="mx-auto flex min-h-screen max-w-2xl flex-col gap-6 px-4 py-8">
      <header className="flex items-start justify-between gap-4">
        <div className="space-y-1">
          <h1 className="text-2xl font-semibold tracking-tight">
            {isEditing ? "Edit profile" : "Set up your profile"}
          </h1>
          <p className="text-sm text-zinc-500">
            {isEditing
              ? "Update any section. Embeddings rebuild on save."
              : "One-time setup. Used to tailor every CV and cover letter you generate."}
          </p>
          <div className="flex flex-wrap items-center gap-2 pt-2 text-xs text-zinc-500">
            {["Basics", "CV", "LinkedIn", "Behavioral"].map((s, i) => (
              <span key={s} className={i === step ? "font-semibold text-zinc-900" : ""}>
                {i + 1}. {s}
                {i < 3 && <span className="mx-2 text-zinc-300">/</span>}
              </span>
            ))}
          </div>
        </div>
        {isEditing && (
          <Button
            variant="ghost"
            size="sm"
            onClick={cancel}
            data-testid="cancel-edit"
            aria-label="Cancel"
          >
            <X className="h-4 w-4" /> Cancel
          </Button>
        )}
      </header>

      {step === 0 && (
        <Card>
          <CardHeader><CardTitle>Basic information</CardTitle></CardHeader>
          <CardBody className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <Field label="Full name" value={data.full_name} onChange={(v) => setData({ ...data, full_name: v })} testid="full-name" />
            <Field label="Email" value={data.email} onChange={(v) => setData({ ...data, email: v })} testid="email" />
            <Field label="Phone" value={data.phone} onChange={(v) => setData({ ...data, phone: v })} testid="phone" />
            <Field label="Location" value={data.location} onChange={(v) => setData({ ...data, location: v })} testid="location" />
            <Field label="LinkedIn URL" value={data.linkedin_url} onChange={(v) => setData({ ...data, linkedin_url: v })} testid="linkedin-url" />
            <Field label="GitHub URL" value={data.github_url} onChange={(v) => setData({ ...data, github_url: v })} testid="github-url" />
            <Field label="Blog / portfolio URL" value={data.blog_url} onChange={(v) => setData({ ...data, blog_url: v })} className="sm:col-span-2" testid="blog-url" />
          </CardBody>
        </Card>
      )}

      {step === 1 && (
        <Card>
          <CardHeader><CardTitle>Upload CV</CardTitle></CardHeader>
          <CardBody>
            <Label>PDF (preferred) or .tex file</Label>
            <div className="rounded-md border border-dashed border-zinc-300 bg-zinc-50 p-6 text-center">
              <FileText className="mx-auto mb-2 h-8 w-8 text-zinc-400" />
              <input
                type="file"
                accept=".pdf,application/pdf,.tex"
                onChange={(e) => setCvFile(e.target.files?.[0] ?? null)}
                className="text-sm"
                data-testid="cv-input"
              />
              {cvFile && <div className="mt-3 text-xs text-zinc-600">Selected: {cvFile.name} ({Math.round(cvFile.size / 1024)} KB)</div>}
              {!cvFile && isEditing && existing.data?.cv_text && (
                <div className="mt-3 text-xs text-zinc-500">Existing CV on file. Upload a new one to replace.</div>
              )}
            </div>
            <p className="mt-3 text-xs text-zinc-500">
              The CV text is extracted, chunked, and embedded so generated CVs stay grounded in your real experience.
            </p>
          </CardBody>
        </Card>
      )}

      {step === 2 && (
        <Card>
          <CardHeader><CardTitle>LinkedIn profile</CardTitle></CardHeader>
          <CardBody className="space-y-4">
            <div>
              <Label>Upload LinkedIn PDF export</Label>
              <div className="rounded-md border border-dashed border-zinc-300 bg-zinc-50 p-6 text-center">
                <FileText className="mx-auto mb-2 h-8 w-8 text-zinc-400" />
                <input
                  type="file"
                  accept=".pdf,application/pdf"
                  onChange={(e) => setLinkedinFile(e.target.files?.[0] ?? null)}
                  className="text-sm"
                  data-testid="linkedin-pdf-input"
                />
                {linkedinFile && (
                  <div className="mt-3 text-xs text-zinc-600">
                    Selected: {linkedinFile.name} ({Math.round(linkedinFile.size / 1024)} KB)
                  </div>
                )}
                {!linkedinFile && isEditing && existing.data?.linkedin_text && (
                  <div className="mt-3 text-xs text-zinc-500">Existing LinkedIn content on file. Upload a new PDF to replace.</div>
                )}
              </div>
              <p className="mt-2 text-xs text-zinc-500">
                Save your LinkedIn profile to PDF (Profile → More → Save to PDF) and upload it here. The text is extracted and embedded.
              </p>
            </div>
            <div>
              <Label>…or paste text directly</Label>
              <Textarea
                rows={8}
                placeholder="Paste your LinkedIn profile content here…"
                value={data.linkedin_text}
                onChange={(e) => setData({ ...data, linkedin_text: e.target.value })}
                data-testid="linkedin-text"
              />
              <p className="mt-1 text-xs text-zinc-500">
                Optional — used only if no PDF is uploaded.
              </p>
            </div>
          </CardBody>
        </Card>
      )}

      {step === 3 && (
        <Card>
          <CardHeader><CardTitle>Behavioral Q&amp;A</CardTitle></CardHeader>
          <CardBody className="space-y-3">
            <p className="text-xs text-zinc-500">
              Paste your prepared answers as markdown. Use <code className="rounded bg-zinc-100 px-1">## Question</code> headings followed by your answer paragraphs. The chat and interview-answer generator both pull from this.
            </p>
            <Textarea
              rows={18}
              placeholder={BEHAVIORAL_PLACEHOLDER}
              value={data.behavioral_md}
              onChange={(e) => setData({ ...data, behavioral_md: e.target.value })}
              data-testid="behavioral-md"
              className="font-mono text-xs"
            />
          </CardBody>
        </Card>
      )}

      <div className="flex items-center justify-between">
        <Button variant="ghost" onClick={() => setStep((s) => Math.max(0, s - 1))} disabled={step === 0}>
          Back
        </Button>
        <div className="flex items-center gap-2">
          {isEditing && (
            <Button variant="outline" onClick={cancel} data-testid="cancel-bottom">
              Cancel
            </Button>
          )}
          {step < 3 ? (
            <Button onClick={() => setStep((s) => s + 1)} data-testid="next">Next</Button>
          ) : (
            <Button onClick={() => save.mutate()} disabled={save.isPending} data-testid="save-profile">
              {save.isPending ? "Saving…" : isEditing ? "Save changes" : "Save profile"}
            </Button>
          )}
        </div>
      </div>
      {save.isError && (
        <div className="rounded-md border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-700">
          {(save.error as any)?.response?.data?.error ?? (save.error as Error).message}
        </div>
      )}
    </div>
  );
}

function Field({ label, value, onChange, className, testid }: { label: string; value: string; onChange: (v: string) => void; className?: string; testid?: string }) {
  return (
    <div className={className}>
      <Label>{label}</Label>
      <Input value={value} onChange={(e) => onChange(e.target.value)} data-testid={testid} />
    </div>
  );
}

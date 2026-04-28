# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

Single-user web app that takes a career profile (CV PDF, LinkedIn paste, behavioral Q&A) plus a job description (text or URL) and produces a tailored Harvard-style CV (LaTeX + compiled PDF), a matching cover letter, an interview-question list, and a per-session chat for follow-up questions. One JD = one persistent session you can reopen later.

## Stack

- **Backend**: Go 1.22 / Gin / GORM. PDF text extraction (`ledongthuc/pdf`), `pdflatex` shelled out from `os/exec`, `chromedp` for JS-heavy pages, `sashabaranov/go-openai`.
- **DB**: PostgreSQL 16 + pgvector. Embedding column is `vector(1536)` with an ivfflat cosine index.
- **Cache**: Redis 7 is started by compose but currently unused — keep it; intended for URL-fetch cache.
- **LLM**: OpenAI Chat Completions + Embeddings. Default `OPENAI_MODEL=gpt-5.4` with fallback `gpt-5 → gpt-4.1 → gpt-4o`. Embeddings: `text-embedding-3-small`.
- **Frontend**: Vite + React 18 + TS + Tailwind + hand-rolled shadcn-style primitives in `frontend/src/components/ui/`. Data fetching: TanStack Query.
- **E2E**: Playwright, 6 specs run sequentially against the live stack (real OpenAI calls, real `pdflatex`).

## Ports

The compose file publishes non-default ports to coexist with the sibling `jd_scanner_codex` stack on a Mac:

| Service  | Container | Host  |
|----------|-----------|-------|
| frontend | 80        | 5174  |
| backend  | 8080      | 8090  |
| postgres | 5432      | 5433  |
| redis    | 6379      | 6380  |

`VITE_API_BASE_URL` in `.env` must match the **host** backend URL, since it gets baked into the SPA bundle at build time.

## Common commands

```bash
docker compose up -d --build              # start everything (first build ~5-10 min: TeX Live + Chromium)
docker compose logs -f backend            # look for "model probe ok: <model>"
docker compose down -v                    # nuke DB + LaTeX cache volumes (use after schema changes)

# Iterate on backend without rebuilding the runtime image
docker compose stop backend && docker compose build backend && docker compose up -d backend

# Iterate on frontend (rebuild needed because VITE_API_BASE_URL is baked in)
docker compose build frontend && docker compose up -d frontend

# E2E (against the running stack from the host)
cd e2e
npm install && npx playwright install chromium
BASE_URL=http://localhost:5174 API_BASE_URL=http://localhost:8090 \
  APP_AUTH_TOKEN=local-dev-token-please-change npx playwright test
# single spec:
... npx playwright test tests/02_session_from_url.spec.ts

# Backend dev outside docker (still needs postgres/redis from compose)
cd backend && go build ./... && go run ./cmd/server

# Frontend dev outside docker
cd frontend && npm install && npm run dev   # binds 0.0.0.0:5173 (different host port from compose)
```

## Architecture

### Generation pipeline (per session)
`POST /api/sessions` writes a row with `status=pending` and spawns a goroutine; the request returns immediately. The goroutine in `services/session.go::generate`:

1. Patch status → `generating`. (Failure here strands the session — see "zombie sessions" below.)
2. JD ingestion: if `source=url`, `scraper.Fetch` does a browser-headers HTTP GET; only if that returns <500 chars does it fall back to chromedp.
3. LLM JD parse → JSON (`jd_parsed`).
4. LLM JD summary → markdown with **bolded metrics** matching the candidate's CV writing style (`jd_summary_md`).
5. Embed the JD, cosine-search top-12 `profile_chunks`, build a "profile blob" string for the next prompts.
6. LLM CV tailor → JSON conforming to `pdf.CV` shape → Go `text/template` → `.tex` → two `pdflatex -interaction=nonstopmode` passes → PDF bytes.
7. LLM cover letter (markdown), LLM interview questions (`{theory, handson, scenario}` JSON).
8. One final `Patch` flips `status=ready` and writes all artifacts in a single UPDATE.

If any step errors, `failSession` writes `status=failed` + `error`. The frontend polls `/api/sessions/:id` every 2 s while status is pending/generating.

### Chat
`POST /api/sessions/:id/chat` is SSE-streamed. The system prompt is rebuilt every turn from: profile summary + JD summary + freshly retrieved profile chunks ranked by cosine similarity to the **user's question** (not the JD). Both turns persist in `chat_messages`.

### Profile ingestion
PDF text extraction → ~1800-char sliding-window chunks (≈450 tokens) → `text-embedding-3-small` → pgvector. Behavioral Q&A items are stored as their own one-chunk-per-pair entries with `source=behavioral`. Re-embedding wipes and re-creates all chunks for the profile.

### LaTeX template
`backend/internal/pdf/templates/cv_harvard.tex.tmpl` is embedded via `//go:embed` and rendered with helpers `tex` (escape), `joinComma`, `joinContact`, `hasSkills`, `hasAdditional`. The template loops over `Experience[]` / `Education[]` / `Certifications[]` / `Honors[]` / `Skills{...}` / `Additional{...}`. **Every** user-controlled string interpolation goes through `tex` to avoid breaking pdflatex on `& % $ # _ { } ~ ^ \\`.

### Where things live (highlights)
```
backend/internal/
  api/handlers/         # profile, session, chat, health (+ middleware/auth.go bearer-token check)
  api/router.go         # all routes; bearer-token group + open /health and /auth/verify
  db/models/            # Profile, ProfileChunk, Session, ChatMessage — explicit gorm:"column:..." tags
  db/postgres.go        # AutoMigrate + ivfflat index + zombie-session reset on boot
  llm/client.go         # OpenAI wrapper, model probe with fallback chain
  llm/prompts.go        # //go:embed templates/*.tmpl, Render(name, data)
  llm/templates/        # 8 LLM prompt templates (.tmpl) — biggest lever on output quality
  pdf/{extractor,latex}.go + pdf/templates/cv_harvard.tex.tmpl
  scraper/scraper.go    # plain-HTTP first, chromedp fallback
  services/             # profile, jd, session, cv_cover_iv (combined helpers), chat
  repository/           # CRUD wrappers per model
frontend/src/
  api/                  # axios client + typed endpoints + SSE chat reader
  pages/                # Login, Setup (4-step wizard), Dashboard (+ NewSessionPanel), Session
  components/Sidebar.tsx, ChatPanel.tsx, InterviewPanel.tsx
  components/ui/        # Button, Card, Tabs, Input/Textarea/Label, StatusDot, Markdown
e2e/tests/              # 01_setup → 02_url → 03_text → 04_artifacts → 05_chat → 06_persistence
e2e/fixtures/           # cv.pdf + cover_letter.pdf + linkedin_profile.txt + behavioral.json + sample_jd.txt
```

## Critical gotchas (each was a real bug)

1. **GORM column names**: `CVPDF` (consecutive caps) maps to `cvpdf`, not `cv_pdf`, in the default naming strategy. **Always use explicit `gorm:"column:cv_pdf;..."` tags** on every model field — `Patch`/`Updates` calls reference column names as map keys, and a mismatch silently fails the UPDATE (rows: 0) so sessions stay stuck in "generating".

2. **Model probe must not send `max_tokens`**: gpt-5.x reject `max_tokens` (they want `max_completion_tokens`). The probe sends a plain "ping" with no token cap. Don't add `MaxTokens` back, or the fallback chain will trigger spuriously and silently drop you to gpt-4o.

3. **Zombie sessions on backend restart**: Generation runs in a plain goroutine (not asynq). When the backend restarts, in-flight goroutines die but their session rows stay in `generating` forever. `db.Open` runs an UPDATE on boot to flip them to `failed` with a "server restarted" error. Don't remove that.

4. **Profile cache after setup**: `Setup.tsx` MUST call `qc.setQueryData(["profile"], p)` on save success. Otherwise React Query keeps the prior 404 cached and `RequireProfile` bounces straight back to `/setup`, leaving you on an empty form.

5. **`VITE_API_BASE_URL` is build-time**: change `.env` → must `docker compose build frontend`, not just restart.

6. **LinkedIn profile pages return HTTP 999** unauthenticated. There is no scraping path; the setup wizard takes a paste. **LinkedIn job pages are best-effort**: plain HTTP with a real browser UA + Accept-Language usually works for the public job-view URLs we tested; if scraping returns <500 chars, chromedp is tried; if that also fails, the session is marked `failed` with a "paste the JD text instead" hint.

7. **Embedding dim is 1536, not 3072**: pgvector's ivfflat/hnsw indexes are capped at 2000 dims, so the project uses `text-embedding-3-small`. Switching to `text-embedding-3-large` (3072) requires either dropping the index or moving to `halfvec`.

8. **CV tailor prompt is the no-fabrication anchor**: it explicitly instructs "NEVER invent employers, roles, dates, schools, certifications, or technologies that are not present in the candidate facts." Loosening this will cause the CV to hallucinate jobs to match JD requirements. The same constraint is in the cover-letter prompt.

9. **JSON mode requires the word "json"** in the prompt for OpenAI's `response_format: {type: "json_object"}`. Every prompt that uses `llm.JSON` says "Return ONLY the JSON object" — don't paraphrase that out.

10. **API auth**: every `/api/*` route except `/health` and `/auth/verify` (also POST, also requires the token; just exists so the frontend can validate-then-store the token) requires `Authorization: Bearer ${APP_AUTH_TOKEN}`. PDF/.tex/cover-letter download URLs accept the token via `?token=` query param too, because `<iframe src=…>` and `<a download>` can't set headers.

## E2E expectations

The 6 specs run **sequentially** with shared backend state (no DB reset between specs) — order matters. Test 01 resets the profile (`DELETE /api/profile` cascades sessions); tests 02-06 assume that profile exists. Asserts intentionally use soft signals (e.g. "summary contains `nab` or `national australia bank` or `innovation centre`") to survive LLM phrasing variation. Total runtime ≈ 2–3 min, dominated by the two real generation flows in 02 and 03.

# JD Scanner

Single-user web app that turns your career profile + a job description into a tailored Harvard-style CV (LaTeX + PDF), a matching cover letter, a list of likely interview questions, and a per-session chat for follow-up questions.

## Stack

- **Backend**: Go 1.22, Gin, GORM
- **DB**: PostgreSQL 16 + pgvector
- **Cache / queue**: Redis 7 (asynq)
- **LLM**: OpenAI Chat Completions + Embeddings
- **PDF**: `pdflatex` (TeX Live) bundled in the backend image
- **Scraping**: chromedp + headless Chromium for JS-heavy job pages
- **Frontend**: Vite + React + TypeScript + Tailwind + shadcn/ui
- **E2E**: Playwright

All services run via one `docker compose`.

## Quick start

```bash
cp .env.example .env
# fill OPENAI_API_KEY and APP_AUTH_TOKEN

docker compose up -d --build
docker compose logs -f backend   # wait for "model probe ok: <model>"

open http://localhost:5174    # backend is on http://localhost:8090
```

The first time you load the app:
1. Enter your `APP_AUTH_TOKEN` on the login screen.
2. Walk through the **Setup** wizard: upload your CV PDF, paste your LinkedIn profile content (LinkedIn blocks scraping), and add behavioral Q&A.
3. From the dashboard, click **+ New session** and either paste a JD or paste a job URL.

## E2E tests

```bash
# place fixtures
cp ~/Downloads/"DevOps Engineer - Le Trong Hoang Minh.pdf"  e2e/fixtures/cv.pdf
cp ~/Downloads/"DevOps Engineer - Cover Letter.pdf"          e2e/fixtures/cover_letter.pdf
# write your LinkedIn profile content into e2e/fixtures/linkedin_profile.txt

docker compose --profile test run --rm e2e
# or, locally:
cd e2e && npm install && npx playwright install chromium && npx playwright test
```

## Notes

- **OpenAI model**: default is `gpt-5.4`. The backend probes the model at startup and falls back through `gpt-5` → `gpt-4.1` → `gpt-4o` if the API rejects it; the chosen model appears in the startup logs.
- **LinkedIn profile pages** are blocked by LinkedIn (HTTP 999) — the wizard asks you to paste profile content directly.
- **LinkedIn job URLs** are best-effort; if scraping is blocked, paste the JD text instead.
- **API key safety**: `.env` is gitignored. Rotate any key that has been shared in chat or screenshots.

import { test, expect } from "@playwright/test";
import { ensureLoggedIn, waitForSessionReady } from "./_helpers";

test("02 — create session from JD URL", async ({ page }) => {
  await ensureLoggedIn(page);
  await page.goto("/");

  await page.click('[data-testid="mode-url"]');
  await page.fill('[data-testid="jd-url"]', "https://www.linkedin.com/jobs/view/4404972083");
  await page.click('[data-testid="submit-jd"]');

  await page.waitForURL(/\/sessions\/[0-9a-f-]+/);
  const sessionId = page.url().split("/").pop()!;

  const data = await waitForSessionReady(page, sessionId);
  expect(data.status).toBe("ready");
  expect(data.cv_latex).toContain("\\documentclass");
  expect(data.cover_letter_md.length).toBeGreaterThan(80);
  // The JD summary should mention the company. NAB is the company in the example URL.
  // We don't hard-fail on exact wording — fall back to checking that *some* recognizable
  // signal from the JD survived through the LLM pipeline.
  const summary = (data.jd_summary_md as string).toLowerCase();
  const hasCompanyMention = summary.includes("nab") || summary.includes("national australia bank") || summary.includes("innovation centre");
  expect(hasCompanyMention).toBeTruthy();
});

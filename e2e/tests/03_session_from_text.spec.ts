import { test, expect } from "@playwright/test";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { readFileSync } from "node:fs";
import { ensureLoggedIn, waitForSessionReady } from "./_helpers";

const __dirname = path.dirname(fileURLToPath(import.meta.url));

test("03 — create session from pasted JD text", async ({ page }) => {
  await ensureLoggedIn(page);
  await page.goto("/");

  await page.click('[data-testid="mode-text"]');
  const text = readFileSync(path.resolve(__dirname, "../fixtures/sample_jd.txt"), "utf8");
  await page.fill('[data-testid="jd-text"]', text);
  await page.click('[data-testid="submit-jd"]');

  await page.waitForURL(/\/sessions\/[0-9a-f-]+/);
  const sessionId = page.url().split("/").pop()!;

  const data = await waitForSessionReady(page, sessionId);
  expect(data.status).toBe("ready");
  expect((data.jd_summary_md as string).toLowerCase()).toContain("acme");
});

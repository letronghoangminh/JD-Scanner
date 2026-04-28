import { test, expect } from "@playwright/test";
import { ensureLoggedIn, authToken, apiBaseURL } from "./_helpers";

test("05 — chat returns grounded follow-up answer", async ({ page, request }) => {
  await ensureLoggedIn(page);

  const sessions = await (await request.get(`${apiBaseURL()}/api/sessions`, {
    headers: { Authorization: `Bearer ${authToken()}` },
  })).json();
  const ready = sessions.find((s: any) => s.status === "ready");
  expect(ready).toBeTruthy();

  await page.goto(`/sessions/${ready.id}`);
  await page.click('[data-testid="tab-chat"]');
  await page.fill('[data-testid="chat-input"]', "Why are you a good fit for this role? Mention a specific outcome.");
  await page.click('[data-testid="chat-send"]');

  // Wait for an assistant bubble to render with non-trivial content.
  await expect(async () => {
    const text = await page.locator('[data-testid="chat-history"]').innerText();
    expect(text.length).toBeGreaterThan(160);
    const lower = text.toLowerCase();
    const grounded =
      lower.includes("kubernetes") ||
      lower.includes("shopee") ||
      lower.includes("spartan") ||
      lower.includes("nfq") ||
      lower.includes("cost reduction") ||
      lower.includes("network polic");
    expect(grounded).toBeTruthy();
  }).toPass({ timeout: 90_000 });
});

import type { Page } from "@playwright/test";

export const authToken = () => process.env.APP_AUTH_TOKEN ?? "local-dev-token-please-change";
export const apiBaseURL = () => process.env.API_BASE_URL ?? "http://localhost:8080";

export async function login(page: Page) {
  await page.goto("/login");
  await page.fill('[data-testid="login-token"]', authToken());
  await page.click('[data-testid="login-submit"]');
}

export async function ensureLoggedIn(page: Page) {
  // Each Playwright test gets a fresh context (empty localStorage) — always log in.
  await page.goto("/login");
  await page.locator('[data-testid="login-token"]').fill(authToken());
  await page.click('[data-testid="login-submit"]');
  await page.waitForURL((u) => !u.toString().includes("/login"), { timeout: 30_000 });
}

export async function waitForSessionReady(page: Page, sessionId: string, timeoutMs = 4 * 60 * 1000) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    const res = await page.request.get(`${apiBaseURL()}/api/sessions/${sessionId}`, {
      headers: { Authorization: `Bearer ${authToken()}` },
    });
    if (res.ok()) {
      const body = await res.json();
      if (body.status === "ready") return body;
      if (body.status === "failed") throw new Error(`session failed: ${body.error}`);
    }
    await page.waitForTimeout(2000);
  }
  throw new Error(`session ${sessionId} did not become ready within ${timeoutMs}ms`);
}

import { test, expect } from "@playwright/test";
import { ensureLoggedIn } from "./_helpers";

test("06 — sessions persist across reloads", async ({ page }) => {
  await ensureLoggedIn(page);
  await page.goto("/");

  const list = page.locator('[data-testid="sessions-list"] a');

  // Wait for the sessions list to populate after login.
  await expect(list).toHaveCount(2, { timeout: 30_000 });

  await page.reload();
  await expect(list).toHaveCount(2, { timeout: 30_000 });

  // Switching between two sessions yields distinct titles.
  await list.nth(0).click();
  await expect(page.locator('[data-testid="session-title"]')).toBeVisible();
  const title0 = await page.locator('[data-testid="session-title"]').innerText();
  await list.nth(1).click();
  await expect(page.locator('[data-testid="session-title"]')).not.toContainText(title0, { timeout: 10_000 });
});

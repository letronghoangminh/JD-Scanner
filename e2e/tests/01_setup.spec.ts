import { test, expect } from "@playwright/test";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { readFileSync } from "node:fs";
import { authToken, apiBaseURL, login } from "./_helpers";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const fixturesDir = path.resolve(__dirname, "../fixtures");

test.describe.configure({ mode: "serial" });

test("01 — login + reset + profile setup wizard", async ({ page, request }) => {
  // Reset any prior profile so we exercise the full wizard.
  await request
    .delete(`${apiBaseURL()}/api/profile`, {
      headers: { Authorization: `Bearer ${authToken()}` },
    })
    .catch(() => {});

  await login(page);
  await page.waitForURL(/\/setup/, { timeout: 30_000 });

  // Step 1
  await page.fill('[data-testid="full-name"]', "Le Trong Hoang Minh");
  await page.fill('[data-testid="email"]', "letronghoangminh@gmail.com");
  await page.fill('[data-testid="phone"]', "+84 943 707 317");
  await page.fill('[data-testid="location"]', "Ho Chi Minh City, Vietnam");
  await page.fill('[data-testid="linkedin-url"]', "https://www.linkedin.com/in/psycholog1st");
  await page.fill('[data-testid="github-url"]', "https://github.com/letronghoangminh");
  await page.fill('[data-testid="blog-url"]', "https://hackmd.io/@psycholog1st");
  await page.click('[data-testid="next"]');

  // Step 2: CV upload
  await page.setInputFiles('[data-testid="cv-input"]', path.join(fixturesDir, "cv.pdf"));
  await page.click('[data-testid="next"]');

  // Step 3: LinkedIn paste
  const linkedin = readFileSync(path.join(fixturesDir, "linkedin_profile.txt"), "utf8");
  await page.fill('[data-testid="linkedin-text"]', linkedin);
  await page.click('[data-testid="next"]');

  // Step 4: Behavioral Q&A — paste as markdown.
  const behavioral = JSON.parse(
    readFileSync(path.join(fixturesDir, "behavioral.json"), "utf8"),
  ) as Array<{ question: string; answer: string }>;
  const md = behavioral.map((qa) => `## ${qa.question}\n${qa.answer}`).join("\n\n");
  await page.fill('[data-testid="behavioral-md"]', md);

  await page.click('[data-testid="save-profile"]');

  // After save → land on dashboard. Profile chip shows the user name.
  await expect(page.locator('[data-testid="profile-chip"]')).toContainText("Le Trong Hoang Minh", {
    timeout: 90_000,
  });

  const r = await request.get(`${apiBaseURL()}/api/profile`, {
    headers: { Authorization: `Bearer ${authToken()}` },
  });
  expect(r.status()).toBe(200);
});

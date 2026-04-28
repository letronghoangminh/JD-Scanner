import { test, expect } from "@playwright/test";
import { authToken, apiBaseURL, ensureLoggedIn } from "./_helpers";

test("04 — downloaded artifacts are valid", async ({ page, request }) => {
  await ensureLoggedIn(page);

  const sessionsRes = await request.get(`${apiBaseURL()}/api/sessions`, {
    headers: { Authorization: `Bearer ${authToken()}` },
  });
  expect(sessionsRes.ok()).toBeTruthy();
  const sessions = await sessionsRes.json();
  const ready = sessions.find((s: any) => s.status === "ready");
  expect(ready, "expected at least one ready session").toBeTruthy();

  // PDF
  const pdfRes = await request.get(`${apiBaseURL()}/api/sessions/${ready.id}/cv.pdf`, {
    headers: { Authorization: `Bearer ${authToken()}` },
  });
  expect(pdfRes.ok()).toBeTruthy();
  const pdfBytes = await pdfRes.body();
  expect(pdfBytes.length).toBeGreaterThan(20_000);
  expect(pdfBytes.subarray(0, 5).toString()).toBe("%PDF-");

  // .tex
  const texRes = await request.get(`${apiBaseURL()}/api/sessions/${ready.id}/cv.tex`, {
    headers: { Authorization: `Bearer ${authToken()}` },
  });
  expect(texRes.ok()).toBeTruthy();
  const tex = await texRes.text();
  expect(tex).toContain("\\documentclass");
  expect(tex).toContain("Le Trong Hoang Minh");

  // Cover letter
  const coverRes = await request.get(`${apiBaseURL()}/api/sessions/${ready.id}/cover-letter.md`, {
    headers: { Authorization: `Bearer ${authToken()}` },
  });
  expect(coverRes.ok()).toBeTruthy();
  const cover = await coverRes.text();
  expect(cover.length).toBeGreaterThan(120);

  // Interview questions: check the categories exist in the session payload.
  const sess = await (await request.get(`${apiBaseURL()}/api/sessions/${ready.id}`, {
    headers: { Authorization: `Bearer ${authToken()}` },
  })).json();
  expect(sess.interview_questions).toBeTruthy();
  expect(Array.isArray(sess.interview_questions.theory)).toBe(true);
  expect(Array.isArray(sess.interview_questions.handson)).toBe(true);
  expect(Array.isArray(sess.interview_questions.scenario)).toBe(true);
});

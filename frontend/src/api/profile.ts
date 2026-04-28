import { client } from "./client";
import type { Profile, ProfileInput } from "./types";

export async function getProfile(): Promise<Profile | null> {
  try {
    const r = await client.get<Profile>("/profile");
    return r.data;
  } catch (err: any) {
    if (err.response?.status === 404) return null;
    throw err;
  }
}

export async function upsertProfile(input: ProfileInput, cv?: File, linkedinPDF?: File): Promise<Profile> {
  const fd = new FormData();
  fd.append("profile", JSON.stringify(input));
  if (cv) fd.append("cv", cv);
  if (linkedinPDF) fd.append("linkedin_pdf", linkedinPDF);
  const r = await client.post<Profile>("/profile", fd, {
    headers: { "Content-Type": "multipart/form-data" },
  });
  return r.data;
}

export async function resetProfile(): Promise<void> {
  await client.delete("/profile");
}

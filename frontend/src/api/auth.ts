import axios from "axios";
import { API_BASE } from "./client";

export async function verifyToken(token: string): Promise<boolean> {
  try {
    const r = await axios.post(
      `${API_BASE}/api/auth/verify`,
      {},
      { headers: { Authorization: `Bearer ${token}` } },
    );
    return r.status === 200;
  } catch {
    return false;
  }
}

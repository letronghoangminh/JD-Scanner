import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { Button } from "@/components/ui/Button";
import { Input, Label } from "@/components/ui/Input";
import { setToken } from "@/api/client";
import { verifyToken } from "@/api/auth";

export default function Login() {
  const nav = useNavigate();
  const [token, setT] = useState("");
  const [err, setErr] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setErr(null);
    const ok = await verifyToken(token);
    setBusy(false);
    if (!ok) {
      setErr("Token rejected. Check APP_AUTH_TOKEN in your backend .env.");
      return;
    }
    setToken(token);
    nav("/", { replace: true });
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-zinc-50 px-4">
      <form onSubmit={submit} className="w-full max-w-sm space-y-4 rounded-lg border border-zinc-200 bg-white p-6 shadow-sm">
        <div>
          <h1 className="text-lg font-semibold">JD Scanner</h1>
          <p className="text-sm text-zinc-500">Enter your APP_AUTH_TOKEN to continue.</p>
        </div>
        <div>
          <Label>Token</Label>
          <Input
            type="password"
            autoFocus
            value={token}
            onChange={(e) => setT(e.target.value)}
            placeholder="local-dev-token-..."
            data-testid="login-token"
          />
        </div>
        {err && <div className="rounded-md border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-700">{err}</div>}
        <Button type="submit" className="w-full" disabled={busy} data-testid="login-submit">
          {busy ? "Verifying…" : "Continue"}
        </Button>
      </form>
    </div>
  );
}

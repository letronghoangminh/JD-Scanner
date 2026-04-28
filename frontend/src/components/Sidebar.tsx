import { useNavigate, useParams, NavLink } from "react-router-dom";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { listSessions } from "@/api/sessions";
import { getProfile, resetProfile } from "@/api/profile";
import { Button } from "@/components/ui/Button";
import { StatusDot } from "@/components/ui/StatusDot";
import { formatDistanceToNow } from "date-fns";
import { Plus, Settings, LogOut, RotateCcw } from "lucide-react";
import { clearToken } from "@/api/client";
import { useState } from "react";

export function Sidebar() {
  const nav = useNavigate();
  const params = useParams<{ id: string }>();
  const qc = useQueryClient();
  const [showMenu, setShowMenu] = useState(false);

  const sessions = useQuery({
    queryKey: ["sessions"],
    queryFn: listSessions,
    refetchInterval: (q) => {
      const data = q.state.data ?? [];
      const hasActive = data.some((s) => s.status === "pending" || s.status === "generating");
      return hasActive ? 2000 : false;
    },
  });

  const profile = useQuery({ queryKey: ["profile"], queryFn: getProfile });
  const reset = useMutation({
    mutationFn: resetProfile,
    onSuccess: () => {
      qc.clear();
      nav("/setup", { replace: true });
    },
  });

  return (
    <aside className="flex h-screen w-72 flex-col border-r border-zinc-200 bg-white">
      <div className="border-b border-zinc-200 px-4 py-3">
        <button
          onClick={() => setShowMenu((s) => !s)}
          className="flex w-full items-center justify-between rounded-md px-2 py-1.5 text-left hover:bg-zinc-50"
          data-testid="profile-chip"
        >
          <div>
            <div className="text-sm font-semibold">{profile.data?.full_name || "—"}</div>
            <div className="truncate text-xs text-zinc-500">{profile.data?.email}</div>
          </div>
          <Settings className="h-4 w-4 text-zinc-400" />
        </button>
        {showMenu && (
          <div className="mt-2 space-y-1 rounded-md border border-zinc-200 bg-white p-1 text-sm shadow-sm">
            <button
              onClick={() => nav("/setup")}
              className="flex w-full items-center gap-2 rounded px-2 py-1.5 hover:bg-zinc-50"
            >
              <Settings className="h-4 w-4" /> Edit profile
            </button>
            <button
              onClick={() => {
                if (confirm("Reset the profile? This deletes all sessions.")) reset.mutate();
              }}
              className="flex w-full items-center gap-2 rounded px-2 py-1.5 text-red-600 hover:bg-red-50"
            >
              <RotateCcw className="h-4 w-4" /> Reset profile
            </button>
            <button
              onClick={() => {
                clearToken();
                nav("/login");
              }}
              className="flex w-full items-center gap-2 rounded px-2 py-1.5 hover:bg-zinc-50"
            >
              <LogOut className="h-4 w-4" /> Log out
            </button>
          </div>
        )}
      </div>

      <div className="px-3 py-3">
        <Button onClick={() => nav("/")} className="w-full" size="sm" data-testid="new-session">
          <Plus className="h-4 w-4" /> New session
        </Button>
      </div>

      <nav className="flex-1 overflow-auto px-2 pb-3" data-testid="sessions-list">
        {sessions.data?.length ? (
          sessions.data.map((s) => (
            <NavLink
              key={s.id}
              to={`/sessions/${s.id}`}
              className={({ isActive }) =>
                `mb-1 block rounded-md px-3 py-2 text-sm transition ${
                  isActive ? "bg-zinc-100" : "hover:bg-zinc-50"
                }`
              }
              data-testid={`session-${s.id}`}
            >
              <div className="flex items-center gap-2">
                <StatusDot status={s.status} />
                <span className="truncate font-medium" title={s.title}>
                  {s.title || "Untitled"}
                </span>
              </div>
              <div className="mt-0.5 pl-4 text-[11px] text-zinc-500">
                {formatDistanceToNow(new Date(s.created_at), { addSuffix: true })}
              </div>
            </NavLink>
          ))
        ) : (
          <div className="px-3 py-6 text-center text-xs text-zinc-400">
            {sessions.isLoading ? "Loading…" : "No sessions yet"}
          </div>
        )}
        <span className="hidden">{params.id}</span>
      </nav>
    </aside>
  );
}

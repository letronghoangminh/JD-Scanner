import { ReactNode } from "react";
import { BrowserRouter, Routes, Route, Navigate } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { getToken } from "@/api/client";
import { getProfile } from "@/api/profile";
import Login from "@/pages/Login";
import Setup from "@/pages/Setup";
import Dashboard, { NewSessionPanel } from "@/pages/Dashboard";
import Session from "@/pages/Session";

function RequireAuth({ children }: { children: ReactNode }) {
  if (!getToken()) return <Navigate to="/login" replace />;
  return <>{children}</>;
}

function RequireProfile({ children }: { children: ReactNode }) {
  const profile = useQuery({ queryKey: ["profile"], queryFn: getProfile, enabled: Boolean(getToken()) });
  if (profile.isLoading) {
    return <div className="flex h-screen items-center justify-center text-sm text-zinc-500">Loading…</div>;
  }
  if (!profile.data) return <Navigate to="/setup" replace />;
  return <>{children}</>;
}

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/login" element={<Login />} />
        <Route
          path="/setup"
          element={
            <RequireAuth>
              <Setup />
            </RequireAuth>
          }
        />
        <Route
          element={
            <RequireAuth>
              <RequireProfile>
                <Dashboard />
              </RequireProfile>
            </RequireAuth>
          }
        >
          <Route path="/" element={<NewSessionPanel />} />
          <Route path="/sessions/:id" element={<Session />} />
        </Route>
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </BrowserRouter>
  );
}

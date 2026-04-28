import { cn } from "@/lib/cn";
import type { SessionStatus } from "@/api/types";

export function StatusDot({ status, className }: { status: SessionStatus; className?: string }) {
  const c =
    status === "ready"
      ? "bg-emerald-500"
      : status === "failed"
      ? "bg-red-500"
      : "bg-amber-400 animate-pulse";
  return <span className={cn("inline-block h-2 w-2 rounded-full", c, className)} />;
}

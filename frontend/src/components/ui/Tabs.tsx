import { ReactNode, useState } from "react";
import { cn } from "@/lib/cn";

export interface Tab {
  id: string;
  label: ReactNode;
  content: ReactNode;
}

export function Tabs({ tabs, defaultTab, value, onValueChange }: { tabs: Tab[]; defaultTab?: string; value?: string; onValueChange?: (id: string) => void }) {
  const [internal, setInternal] = useState(defaultTab ?? tabs[0]?.id ?? "");
  const active = value ?? internal;
  const setActive = (id: string) => {
    if (onValueChange) onValueChange(id);
    else setInternal(id);
  };
  const activeTab = tabs.find((t) => t.id === active) ?? tabs[0];
  return (
    <div className="flex h-full flex-col">
      <div className="flex gap-1 border-b border-zinc-200 px-2">
        {tabs.map((t) => (
          <button
            key={t.id}
            data-testid={`tab-${t.id}`}
            onClick={() => setActive(t.id)}
            className={cn(
              "border-b-2 px-3 py-2 text-sm font-medium transition-colors",
              active === t.id
                ? "border-zinc-900 text-zinc-900"
                : "border-transparent text-zinc-500 hover:text-zinc-900",
            )}
          >
            {t.label}
          </button>
        ))}
      </div>
      <div className="flex-1 overflow-auto">{activeTab?.content}</div>
    </div>
  );
}

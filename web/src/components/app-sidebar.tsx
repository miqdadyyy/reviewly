import { Sparkles } from "lucide-react"
import { NavLink } from "react-router-dom"

import { cn } from "@/lib/utils"
import { navGroups } from "@/data/constants"

export function AppSidebar() {
  return (
    <aside className="flex items-center gap-1 overflow-x-auto border-b border-sidebar-border bg-sidebar px-3 py-2 text-sidebar-foreground lg:block lg:overflow-visible lg:border-r lg:border-b-0 lg:px-4 lg:py-5">
      <div className="flex shrink-0 items-center gap-3 pr-2 lg:px-2 lg:pb-6">
        <div className="flex size-9 items-center justify-center rounded-lg bg-sidebar-primary text-sidebar-primary-foreground lg:size-10">
          <Sparkles className="size-5" />
        </div>
        <div className="hidden lg:block">
          <p className="font-display text-xl leading-none font-semibold tracking-tight">
            Reviewly
          </p>
          <p className="mt-1 text-xs text-sidebar-foreground/60">
            AI pull request review
          </p>
        </div>
      </div>

      {navGroups.map((group) => (
        <div key={group.title} className="lg:mb-6">
          <p className="mb-2 hidden px-3 text-[11px] font-medium tracking-[0.16em] text-sidebar-foreground/45 uppercase lg:block">
            {group.title}
          </p>
          <div className="flex gap-1 lg:block lg:space-y-0.5">
            {group.items
              .filter((item) => !item.hidden)
              .map((item) => (
                <NavLink
                  key={item.screen}
                  to={item.path}
                  end={item.path === "/"}
                  className={({ isActive }) =>
                    cn(
                      "relative flex h-9 shrink-0 items-center gap-3 rounded-md px-3 text-sm whitespace-nowrap transition-colors lg:w-full",
                      isActive
                        ? "bg-sidebar-accent font-medium text-sidebar-accent-foreground before:absolute before:inset-y-2 before:left-0 before:w-0.5 before:rounded-full before:bg-sidebar-primary"
                        : "text-sidebar-foreground/70 hover:bg-sidebar-accent/60 hover:text-sidebar-foreground"
                    )
                  }
                >
                  <item.icon className="size-4" />
                  <span>{item.label}</span>
                </NavLink>
              ))}
          </div>
        </div>
      ))}
    </aside>
  )
}

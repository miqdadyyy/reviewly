import { ArrowLeft, Moon, Sun } from "lucide-react"
import { Link } from "react-router-dom"

import { Button } from "@/components/ui/button"
import { useTheme } from "@/components/theme-provider"
import type { HeaderMeta } from "@/data/types"

export function AppHeader({ header }: { header: HeaderMeta }) {
  const { theme, setTheme } = useTheme()

  const isDark =
    theme === "dark" ||
    (theme === "system" && document.documentElement.classList.contains("dark"))

  return (
    <header className="sticky top-0 z-30 flex min-h-16 shrink-0 items-center gap-3 border-b bg-background px-4 py-2 md:px-8">
      {header.backTo ? (
        <Button asChild variant="ghost" size="icon-sm" aria-label="Back">
          <Link to={header.backTo}>
            <ArrowLeft className="size-4" />
          </Link>
        </Button>
      ) : null}
      <div className="min-w-0 flex-1">
        <h1 className="truncate font-display text-xl leading-tight font-semibold tracking-tight">
          {header.title}
        </h1>
        <p className="truncate text-xs text-muted-foreground">
          {header.subtitle}
        </p>
      </div>

      {header.actions?.map((action) => (
        <Button
          key={action.label}
          size="sm"
          variant={action.variant ?? "default"}
          onClick={action.onClick}
        >
          {action.label}
        </Button>
      ))}

      <Button
        variant="outline"
        size="icon-sm"
        aria-label={isDark ? "Switch to light mode" : "Switch to dark mode"}
        onClick={() => setTheme(isDark ? "light" : "dark")}
      >
        {isDark ? <Sun className="size-3.5" /> : <Moon className="size-3.5" />}
      </Button>
    </header>
  )
}

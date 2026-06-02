import { useCallback, useEffect, useState } from "react"
import { Activity, Moon, Search, Sun, type LucideIcon } from "lucide-react"

import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogTitle,
} from "@/components/ui/dialog"
import { useTheme } from "@/components/theme-provider"
import { Input } from "@/components/ui/input"
import type { HeaderMeta } from "@/data/types"

type AppHeaderProps = {
  header: HeaderMeta
  icon?: LucideIcon
}

export function AppHeader({ header, icon }: AppHeaderProps) {
  const Icon = icon ?? Activity
  const { theme, setTheme } = useTheme()
  const [searchOpen, setSearchOpen] = useState(false)

  const isDark =
    theme === "dark" ||
    (theme === "system" && document.documentElement.classList.contains("dark"))

  const handleKeyDown = useCallback((e: KeyboardEvent) => {
    if ((e.metaKey || e.ctrlKey) && e.key === "k") {
      e.preventDefault()
      setSearchOpen((prev) => !prev)
    }
  }, [])

  useEffect(() => {
    window.addEventListener("keydown", handleKeyDown)
    return () => window.removeEventListener("keydown", handleKeyDown)
  }, [handleKeyDown])

  return (
    <>
      <header className="sticky top-0 z-30 flex h-14 shrink-0 items-center gap-3 border-b bg-background px-4">
        <div className="flex min-w-0 flex-1 items-center gap-3">
          <div className="flex size-8 items-center justify-center rounded-md border bg-card text-muted-foreground shadow-xs ring-1 ring-foreground/10">
            <Icon className="size-4" />
          </div>
          <div className="min-w-0">
            <Breadcrumb>
              <BreadcrumbList className="text-xs">
                <BreadcrumbItem>
                  <BreadcrumbLink href="#">{header.crumb[0]}</BreadcrumbLink>
                </BreadcrumbItem>
                <BreadcrumbSeparator />
                <BreadcrumbItem>
                  <BreadcrumbPage>{header.crumb[1]}</BreadcrumbPage>
                </BreadcrumbItem>
              </BreadcrumbList>
            </Breadcrumb>
          </div>
        </div>

        <div className="hidden min-w-0 flex-1 text-sm text-muted-foreground xl:block">
          {header.subtitle}
        </div>

        <Button
          variant="outline"
          size="sm"
          className="hidden w-72 justify-between gap-2 text-muted-foreground md:inline-flex xl:w-96"
          onClick={() => setSearchOpen(true)}
        >
          <span className="inline-flex items-center gap-2">
            <Search className="size-3.5" />
            <span>Search…</span>
          </span>
          <kbd className="pointer-events-none inline-flex h-5 items-center gap-0.5 rounded border bg-muted px-1.5 font-mono text-[10px] font-medium text-muted-foreground">
            ⌘K
          </kbd>
        </Button>

        <Button
          variant="outline"
          size="icon-sm"
          aria-label={isDark ? "Switch to light mode" : "Switch to dark mode"}
          onClick={() => setTheme(isDark ? "light" : "dark")}
        >
          {isDark ? <Sun className="size-3.5" /> : <Moon className="size-3.5" />}
        </Button>

        <div className="flex flex-wrap gap-2">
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
        </div>
      </header>

      <Dialog open={searchOpen} onOpenChange={setSearchOpen}>
        <DialogContent
          className="top-[20%] translate-y-0 gap-0 p-0 sm:max-w-lg"
          showCloseButton={false}
        >
          <DialogTitle className="sr-only">Search</DialogTitle>
          <DialogDescription className="sr-only">
            Search across PRs, repos, rules, and connectors
          </DialogDescription>
          <div className="flex items-center gap-2 border-b px-3">
            <Search className="size-4 shrink-0 text-muted-foreground" />
            <Input
              placeholder="Search PRs, repos, rules…"
              className="h-11 border-0 bg-transparent px-0 shadow-none focus-visible:ring-0"
              autoFocus
            />
          </div>
          <div className="px-3 py-4 text-center text-sm text-muted-foreground">
            Start typing to search across your workspace.
          </div>
        </DialogContent>
      </Dialog>
    </>
  )
}

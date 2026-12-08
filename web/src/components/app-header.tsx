import { Activity, Moon, Sun, type LucideIcon } from "lucide-react"

import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb"
import { Button } from "@/components/ui/button"
import { useTheme } from "@/components/theme-provider"
import type { HeaderMeta } from "@/data/types"

type AppHeaderProps = {
  header: HeaderMeta
  icon?: LucideIcon
}

export function AppHeader({ header, icon }: AppHeaderProps) {
  const Icon = icon ?? Activity
  const { theme, setTheme } = useTheme()

  const isDark =
    theme === "dark" ||
    (theme === "system" && document.documentElement.classList.contains("dark"))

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
                <BreadcrumbItem>{header.crumb[0]}</BreadcrumbItem>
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

    </>
  )
}

import { useEffect, useMemo, useState } from "react"
import {
  Navigate,
  Route,
  Routes,
  useLocation,
  useNavigate,
} from "react-router-dom"

import { AppHeader } from "@/components/app-header"
import { AppSidebar } from "@/components/app-sidebar"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { navGroups } from "@/data/constants"
import type { HeaderMeta, Screen } from "@/data/types"
import { AiConnectorsScreen } from "@/screens/ai-connectors-screen"
import { DetailScreen } from "@/screens/detail-screen"
import { OverviewScreen } from "@/screens/overview-screen"
import { ProjectManagementScreen } from "@/screens/project-management-screen"
import { ReviewScreen } from "@/screens/review-screen"
import { RepositoriesScreen } from "@/screens/repositories-screen"
import { ReviewMethodsScreen } from "@/screens/review-methods-screen"
import { RulesScreen } from "@/screens/rules-screen"

function pathToScreen(pathname: string): Screen {
  if (pathname.startsWith("/queue/")) {
    return "detail"
  }
  const item = navGroups
    .flatMap((group) => group.items)
    .find((navItem) => navItem.path === pathname)
  return item?.screen ?? "overview"
}

function App() {
  const location = useLocation()
  const navigate = useNavigate()
  const screen = pathToScreen(location.pathname)

  const [pmModal, setPmModal] = useState<null | "connect" | "manage">(null)
  const [ruleModal, setRuleModal] = useState<null | "new" | "edit">(null)
  const [customHeader, setCustomHeader] = useState<HeaderMeta | null>(null)

  useEffect(() => {
    setCustomHeader(null)
  }, [location.pathname])

  const header = useMemo<HeaderMeta>(() => {
    if (screen === "detail" && customHeader) {
      return customHeader
    }
    switch (screen) {
      case "overview":
        return {
          crumb: ["Workspace", "Home"],
          title: "Overview",
          subtitle: "Review activity across all connected repos",
          actions: [
            { label: "+ Connect git", onClick: () => navigate("/git") },
          ],
        }
      case "review":
        return {
          crumb: ["Workspace", "Reviews"],
          title: "Reviews",
          subtitle: "Pull request reviews and AI findings",
          actions: [{ label: "Run all reviews", variant: "outline" }],
        }
      case "detail":
        return {
          crumb: ["Reviews", "Detail"],
          title: "Review detail",
          subtitle: "Loading pull request review...",
          actions: [{ label: "Open on GitHub ↗", variant: "ghost" }],
        }
      case "repos":
        return {
          crumb: ["Connections", "Repositories"],
          title: "Repositories",
          subtitle: "Link GitHub, GitLab & Bitbucket",
        }
      case "ai":
        return {
          crumb: ["Connections", "AI Connectors"],
          title: "AI Connectors",
          subtitle: "Keys, custom endpoints, local proxy & routing",
        }
      case "pm":
        return {
          crumb: ["Connections", "Project Mgmt"],
          title: "Project Management",
          subtitle: "Validate PRs against ticket requirements",
        }
      case "rules":
        return {
          crumb: ["Config", "Review Rules"],
          title: "Review Rules",
          subtitle: "What the AI reviewer checks",
        }
      case "methods":
        return {
          crumb: ["Config", "Review Methods"],
          title: "Review Methods",
          subtitle:
            "Choose the AI review strategy and tune its runtime settings",
        }
    }
  }, [customHeader, screen, navigate])

  const activeNavItem = useMemo(
    () =>
      navGroups
        .flatMap((group) => group.items)
        .find((item) => item.screen === screen),
    [screen]
  )

  return (
    <div className="h-svh overflow-hidden bg-background text-sm text-foreground">
      <div className="grid h-svh min-h-0 lg:grid-cols-[280px_minmax(0,1fr)]">
        <AppSidebar />

        <main className="flex min-h-0 flex-1 flex-col overflow-hidden bg-muted/30">
          <AppHeader header={header} icon={activeNavItem?.icon} />

          <div className="flex min-h-0 flex-1 flex-col gap-6 overflow-y-auto px-4 py-6 md:px-6">
            <Routes>
              <Route path="/" element={<OverviewScreen />} />
              <Route
                path="/review"
                element={
                  <ReviewScreen
                    onOpenDetail={(id) => navigate(`/queue/${id}`)}
                  />
                }
              />
              <Route
                path="/queue/:review_id"
                element={<DetailScreen onHeaderUpdate={setCustomHeader} />}
              />
              <Route path="/git" element={<RepositoriesScreen />} />
              <Route path="/ai" element={<AiConnectorsScreen />} />
              <Route
                path="/pm"
                element={<ProjectManagementScreen onOpenFlow={setPmModal} />}
              />
              <Route
                path="/rules"
                element={<RulesScreen onOpenFlow={setRuleModal} />}
              />
              <Route path="/methods" element={<ReviewMethodsScreen />} />
              <Route path="*" element={<Navigate to="/" replace />} />
            </Routes>
          </div>
        </main>
      </div>

      <Dialog
        open={pmModal !== null}
        onOpenChange={(open) => !open && setPmModal(null)}
      >
        <DialogContent className="sm:max-w-2xl">
          <DialogHeader>
            <DialogTitle>
              {pmModal === "connect"
                ? "ConnectWizard · 5 steps"
                : "ManagePanel · Connection / Projects / Field mapping"}
            </DialogTitle>
            <DialogDescription>
              Low-fi flow represented as a shadcn-styled overlay.
            </DialogDescription>
          </DialogHeader>
          <OverlayBody
            lines={
              pmModal === "connect"
                ? [
                    "1. Method",
                    "2. Authorize",
                    "3. Projects",
                    "4. Map reqs",
                    "5. Done",
                  ]
                : [
                    "Jira + Linear connected",
                    "Synced projects toggles",
                    "Acceptance-criteria field mapping",
                  ]
            }
          />
        </DialogContent>
      </Dialog>

      <Dialog
        open={ruleModal !== null}
        onOpenChange={(open) => !open && setRuleModal(null)}
      >
        <DialogContent className="sm:max-w-2xl">
          <DialogHeader>
            <DialogTitle>
              {ruleModal === "new" ? "Create custom rule" : "EditRulePanel"}
            </DialogTitle>
            <DialogDescription>
              Low-fi flow represented as a shadcn-styled overlay.
            </DialogDescription>
          </DialogHeader>
          <OverlayBody
            lines={[
              "Rule name + plain-language description",
              "Severity: blocking / warning / nit",
              "Scope: all repos or specific repos",
            ]}
          />
        </DialogContent>
      </Dialog>
    </div>
  )
}

function OverlayBody({ lines }: { lines: string[] }) {
  return (
    <div className="space-y-3">
      {lines.map((line) => (
        <div
          key={line}
          className="rounded-lg border border-border/80 bg-muted/20 p-4 text-sm text-muted-foreground"
        >
          {line}
        </div>
      ))}
    </div>
  )
}

export default App

import { useMemo, useState } from "react"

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
import { QueueScreen } from "@/screens/queue-screen"
import { RepositoriesScreen } from "@/screens/repositories-screen"
import { RulesScreen } from "@/screens/rules-screen"

function App() {
  const [screen, setScreen] = useState<Screen>("overview")
  const [repoModal, setRepoModal] = useState<
    null | "connect" | "manage" | "add" | "edit"
  >(null)
  const [pmModal, setPmModal] = useState<null | "connect" | "manage">(null)
  const [ruleModal, setRuleModal] = useState<null | "new" | "edit">(null)

  const header = useMemo<HeaderMeta>(() => {
    switch (screen) {
      case "overview":
        return {
          crumb: ["Workspace", "Home"],
          title: "Overview",
          subtitle: "Review activity across all connected repos",
          actions: [
            { label: "+ Connect repo", onClick: () => setScreen("repos") },
          ],
        }
      case "queue":
        return {
          crumb: ["Workspace", "Review Queue"],
          title: "Review Queue",
          subtitle: "12 open PRs · AI + ticket checks",
          actions: [{ label: "Run all reviews", variant: "outline" }],
        }
      case "detail":
        return {
          crumb: ["Review Queue", "#478"],
          title: "refactor: auth session store",
          subtitle: "GH · api-core · branch feature/JIRA-2208-auth",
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
          actions: [{ label: "+ Add connector" }],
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
    }
  }, [screen])

  const activeNavItem = useMemo(
    () =>
      navGroups
        .flatMap((group) => group.items)
        .find((item) => item.screen === screen),
    [screen],
  )

  return (
    <div className="h-svh overflow-hidden bg-background text-sm text-foreground">
      <div className="grid h-svh min-h-0 lg:grid-cols-[280px_minmax(0,1fr)]">
        <AppSidebar screen={screen} onChangeScreen={setScreen} />

        <main className="flex min-h-0 flex-1 flex-col overflow-hidden bg-muted/30">
          <AppHeader header={header} icon={activeNavItem?.icon} />

          <div className="flex min-h-0 flex-1 flex-col gap-6 overflow-y-auto px-4 py-6 md:px-6">
            {screen === "overview" && <OverviewScreen />}
            {screen === "queue" && (
              <QueueScreen onOpenDetail={() => setScreen("detail")} />
            )}
            {screen === "detail" && <DetailScreen />}
            {screen === "repos" && (
              <RepositoriesScreen onOpenFlow={setRepoModal} />
            )}
            {screen === "ai" && <AiConnectorsScreen />}
            {screen === "pm" && (
              <ProjectManagementScreen onOpenFlow={setPmModal} />
            )}
            {screen === "rules" && <RulesScreen onOpenFlow={setRuleModal} />}
          </div>
        </main>
      </div>

      <Dialog
        open={repoModal !== null}
        onOpenChange={(open) => !open && setRepoModal(null)}
      >
        <DialogContent className="sm:max-w-2xl">
          <DialogHeader>
            <DialogTitle>
              {repoModal === "connect"
                ? "GitConnectWizard · 4 steps"
                : repoModal === "manage"
                  ? "GitManagePanel · Connection / Repositories / Webhooks"
                  : repoModal === "add"
                    ? "AddRepoWizard · Source / Configure / Done"
                    : "EditRepoPanel"}
            </DialogTitle>
            <DialogDescription>
              Low-fi flow represented as a shadcn-styled overlay.
            </DialogDescription>
          </DialogHeader>
          <OverlayBody
            lines={
              repoModal === "connect"
                ? [
                    "1. Method → OAuth or token",
                    "2. Authorize provider",
                    "3. Import repositories",
                    "4. Done",
                  ]
                : repoModal === "manage"
                  ? [
                      "Connected org: acme-platform",
                      "Synced repos: api-core, web-app",
                      "Webhook delivery: healthy",
                    ]
                  : repoModal === "add"
                    ? [
                        "Select provider + repository",
                        "Choose trigger/model/rules",
                        "Confirm repo import",
                      ]
                    : [
                        "Auto-review: enabled",
                        "Trigger: PR open + each push",
                        "Default model: Anthropic",
                        "Require linked ticket: enabled",
                      ]
            }
          />
        </DialogContent>
      </Dialog>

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

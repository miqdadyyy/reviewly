import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Checkbox } from "@/components/ui/checkbox"
import { Label } from "@/components/ui/label"
import { Switch } from "@/components/ui/switch"

type ProjectManagementScreenProps = {
  onOpenFlow: (flow: "connect" | "manage") => void
}

export function ProjectManagementScreen({
  onOpenFlow,
}: ProjectManagementScreenProps) {
  return (
    <div className="space-y-6">
      <div className="grid gap-4 md:grid-cols-3">
        {(
          [
            { name: "Jira", status: "Connected", action: "manage" as const },
            { name: "Linear", status: "Connected", action: "manage" as const },
            {
              name: "ClickUp",
              status: "Not connected",
              action: "connect" as const,
            },
          ] as const
        ).map((provider) => (
          <Card key={provider.name} size="sm">
            <CardHeader>
              <CardTitle>{provider.name}</CardTitle>
              <CardDescription>{provider.status}</CardDescription>
            </CardHeader>
            <CardContent>
              <Button
                variant="outline"
                size="sm"
                onClick={() => onOpenFlow(provider.action)}
              >
                {provider.status === "Not connected" ? "Connect" : "Manage"}
              </Button>
            </CardContent>
          </Card>
        ))}
      </div>

      <div className="grid gap-6 xl:grid-cols-[1fr_1fr]">
        <Card>
          <CardHeader>
            <CardTitle>Link PR ↔ Ticket</CardTitle>
            <CardDescription>
              Matching heuristics for branch name, PR title, and commit trailer
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-3">
              <ToggleRow label="Branch name pattern" enabled />
              <ToggleRow label="PR title key" enabled />
              <ToggleRow label="Commit trailer" enabled={false} />
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Requirement validation</CardTitle>
            <CardDescription>
              Acceptance-criteria checks before approval
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-3">
              <ToggleRow label="Pull acceptance criteria" enabled />
              <ToggleRow label="Verify AC" enabled />
              <ToggleRow label="Flag scope creep" enabled />
              <ToggleRow label="Require linked ticket" enabled />
            </div>
            <div className="mt-4 rounded-lg border border-border/80 bg-muted/20 p-4">
              <p className="text-sm font-medium">Live preview</p>
              <ul className="mt-3 space-y-2 text-sm">
                <ChecklistItem
                  label="Session persists across restart"
                  ok
                />
                <ChecklistItem
                  label="Logout clears all devices"
                  ok={false}
                />
              </ul>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}

function ToggleRow({ label, enabled }: { label: string; enabled: boolean }) {
  return (
    <div className="flex items-center justify-between rounded-lg border border-border/80 bg-muted/20 px-4 py-3">
      <Label>{label}</Label>
      <Switch checked={enabled} />
    </div>
  )
}

function ChecklistItem({ label, ok }: { label: string; ok: boolean }) {
  return (
    <li className="flex items-center justify-between gap-3 rounded-md bg-muted/40 px-3 py-2">
      <Label className="cursor-default">{label}</Label>
      <Checkbox checked={ok} disabled />
    </li>
  )
}

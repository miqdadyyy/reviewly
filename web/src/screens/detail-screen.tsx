import { DiffLine } from "@/components/diff-line"
import { ToneBadge } from "@/components/tone-badge"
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
import { fileTree } from "@/data/constants"

export function DetailScreen() {
  return (
    <div className="grid gap-6 xl:grid-cols-[240px_minmax(0,1fr)_320px]">
      <Card>
        <CardHeader>
          <CardTitle>Changed files</CardTitle>
          <CardDescription>Issue count per file</CardDescription>
        </CardHeader>
        <CardContent>
          <div className="space-y-2">
            {fileTree.map((file) => (
              <div
                key={file.name}
                className={`flex items-center justify-between rounded-lg px-3 py-2 text-sm ${
                  file.active
                    ? "bg-primary text-primary-foreground"
                    : "bg-muted/60"
                }`}
              >
                <span className="truncate">{file.name}</span>
                <span className="rounded-full bg-background/20 px-2 py-0.5 text-xs">
                  {file.issues}
                </span>
              </div>
            ))}
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Diff viewer</CardTitle>
          <CardDescription>Inline AI review comments</CardDescription>
        </CardHeader>
        <CardContent>
          <div className="space-y-2 rounded-lg border border-border/80 bg-muted/20 p-4 font-mono text-sm">
            <DiffLine
              tone="neutral"
              code="const store = createSessionStore();"
            />
            <DiffLine
              tone="add"
              code="persistSession(store, { multiDevice: false });"
            />
            <DiffLine tone="remove" code="clearAllSessions(user.id)" />
          </div>
          <div className="mt-4 rounded-lg border border-amber-500/20 bg-amber-500/10 p-4">
            <div className="flex flex-wrap items-center gap-2">
              <ToneBadge tone="blocking">security · blocking</ToneBadge>
              <p className="font-medium">
                Logout currently clears only the current device.
              </p>
            </div>
            <p className="mt-2 text-sm text-muted-foreground">
              Acceptance criteria says logout must invalidate every active
              session before merge.
            </p>
            <div className="mt-4 flex flex-wrap gap-2">
              <Button size="sm">Apply fix</Button>
              <Button size="sm" variant="outline">
                Reply
              </Button>
              <Button size="sm" variant="ghost">
                Dismiss
              </Button>
            </div>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>AI summary + ticket validation</CardTitle>
          <CardDescription>
            PR-level checks before approval
          </CardDescription>
        </CardHeader>
        <CardContent>
          <div className="space-y-4">
            <div className="rounded-lg border border-border/80 bg-muted/20 p-4">
              <p className="font-medium">AI Summary</p>
              <ul className="mt-3 space-y-2 text-sm text-muted-foreground">
                <li>• 1 blocking security issue</li>
                <li>• 1 test warning</li>
                <li>• 2 files need follow-up changes</li>
              </ul>
            </div>
            <div className="rounded-lg border border-border/80 bg-muted/20 p-4">
              <div className="flex items-center justify-between gap-3">
                <p className="font-medium">JIRA-2208</p>
                <ToneBadge tone="blocking">not ready</ToneBadge>
              </div>
              <ul className="mt-3 space-y-2 text-sm">
                <ChecklistItem label="Session persists across restart" ok />
                <ChecklistItem
                  label="Logout clears all devices"
                  ok={false}
                />
                <ChecklistItem label="Regression test added" ok={false} />
              </ul>
            </div>
            <div className="flex gap-3">
              <Button>Approve</Button>
              <Button variant="outline">Request changes</Button>
            </div>
          </div>
        </CardContent>
      </Card>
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

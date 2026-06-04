import { BarChart } from "@/components/bar-chart"
import { MetricRow } from "@/components/metric-row"
import { ToneBadge } from "@/components/tone-badge"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { activityFeed, overviewStatsA } from "@/data/constants"

const overviewRepoRows = [
  { repo: "api-core", provider: "GitHub", autoReview: "On", trigger: "PR open", model: "Anthropic" },
  { repo: "web-app", provider: "GitHub", autoReview: "On", trigger: "+ each push", model: "Custom endpoint" },
  { repo: "mobile", provider: "GitLab", autoReview: "Off", trigger: "Manual", model: "Local proxy" },
]

const overviewAiConnectors = [
  { name: "Anthropic", detail: "BYO key · claude-3.7-sonnet", status: "active" },
  { name: "Custom endpoint", detail: "review-proxy.internal/v1", status: "fallback" },
  { name: "Local proxy", detail: "Ollama · codellama", status: "idle" },
]

export function OverviewScreen() {
  return (
    <div className="space-y-6">
      <MetricRow items={overviewStatsA} />

      <div className="grid gap-6 xl:grid-cols-[1.35fr_0.9fr]">
        <Card>
          <CardHeader>
            <CardTitle>Recent review activity</CardTitle>
            <CardDescription>
              Provider, repository, AI status, and ticket health
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-3">
              {activityFeed.map((item) => (
                <div
                  key={item.pr}
                  className="flex flex-col gap-3 rounded-lg border border-border/80 bg-muted/20 p-4 md:flex-row md:items-center md:justify-between"
                >
                  <div>
                    <p className="font-medium">
                      {item.pr} · {item.repo}
                    </p>
                    <p className="text-sm text-muted-foreground">
                      {item.provider} provider run
                    </p>
                  </div>
                  <div className="flex flex-wrap gap-2">
                    <ToneBadge tone={item.ai}>{item.ai}</ToneBadge>
                    <ToneBadge
                      tone={
                        item.ticket === "Ready to merge"
                          ? "passed"
                          : item.ticket === "AC mismatch"
                            ? "warning"
                            : "blocking"
                      }
                    >
                      {item.ticket}
                    </ToneBadge>
                  </div>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>

        <div className="grid gap-6">
          <Card>
            <CardHeader>
              <CardTitle>AI connector health</CardTitle>
              <CardDescription>Active model endpoints</CardDescription>
            </CardHeader>
            <CardContent>
              <div className="space-y-3">
                {overviewAiConnectors.map((connector) => (
                  <div
                    key={connector.name}
                    className="flex items-center justify-between rounded-lg border border-border/80 bg-muted/20 p-4"
                  >
                    <div>
                      <p className="font-medium">{connector.name}</p>
                      <p className="text-sm text-muted-foreground">
                        {connector.detail}
                      </p>
                    </div>
                    <ToneBadge tone={connector.status}>
                      {connector.status}
                    </ToneBadge>
                  </div>
                ))}
              </div>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>Ticket compliance</CardTitle>
              <CardDescription>Open PRs meeting mapped AC</CardDescription>
            </CardHeader>
            <CardContent>
              <div className="flex items-center gap-5 rounded-lg border border-border/80 bg-muted/20 p-4">
                <div className="grid size-24 place-items-center rounded-full border-8 border-primary/20 text-2xl font-semibold">
                  82%
                </div>
                <div className="space-y-2 text-sm text-muted-foreground">
                  <p>22 PRs linked this week</p>
                  <p>18 meet all acceptance criteria</p>
                  <p>4 need follow-up before approval</p>
                </div>
              </div>
            </CardContent>
          </Card>
        </div>
      </div>

      <div className="grid gap-6 xl:grid-cols-[1fr_1fr_0.9fr]">
        <Card>
          <CardHeader>
            <CardTitle>Reviews / week</CardTitle>
            <CardDescription>Throughput trend</CardDescription>
          </CardHeader>
          <CardContent>
            <BarChart values={[4, 7, 5, 9, 8, 10, 6]} />
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Issues by severity</CardTitle>
            <CardDescription>
              Current backlog across all repos
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-3">
              <SeverityRow label="Blocking" value="9" tone="blocking" />
              <SeverityRow label="Warning" value="21" tone="warning" />
              <SeverityRow label="Nit" value="34" tone="default" />
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>AI spend (mo)</CardTitle>
            <CardDescription>Current month budget burn</CardDescription>
          </CardHeader>
          <CardContent>
            <p className="text-3xl font-semibold tracking-tight">$41.20</p>
            <p className="mt-2 text-sm text-muted-foreground">
              Anthropic remains primary, local proxy used for overflow.
            </p>
          </CardContent>
        </Card>

        <Card className="xl:col-span-2">
          <CardHeader>
            <CardTitle>By repository</CardTitle>
            <CardDescription>
              Open PRs, issues, compliance, active model
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-3 text-sm">
              {overviewRepoRows.map((row) => (
                <div
                  key={row.repo}
                  className="grid grid-cols-4 gap-3 rounded-lg border border-border/80 bg-muted/20 p-4"
                >
                  <span className="font-medium">{row.repo}</span>
                  <span>{row.provider}</span>
                  <span>{row.autoReview}</span>
                  <span className="text-muted-foreground">{row.model}</span>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Live comment stream</CardTitle>
            <CardDescription>Recent AI comments</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-3 text-sm text-muted-foreground">
              <p>
                security · blocking — logout currently invalidates one device
                only
              </p>
              <p>
                tests · warning — add regression test for persisted session
                restore
              </p>
              <p>
                ticket scope · warning — PR adds webhook retry UI not covered
                by AC
              </p>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}

function SeverityRow({
  label,
  value,
  tone,
}: {
  label: string
  value: string
  tone: string
}) {
  return (
    <div className="flex items-center justify-between rounded-lg border border-border/80 bg-muted/20 p-4">
      <span>{label}</span>
      <ToneBadge tone={tone}>{value}</ToneBadge>
    </div>
  )
}

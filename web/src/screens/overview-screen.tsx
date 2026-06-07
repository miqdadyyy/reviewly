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
import { useOverview } from "@/lib/queries/overview"
import type {
  OverviewAIConnector,
  OverviewRecentReview,
  OverviewRepositoryStat,
  OverviewSeverityCount,
} from "@/lib/types"

const severityToneMap: Record<string, string> = {
  critical: "blocking",
  high: "blocking",
  medium: "warning",
  low: "default",
}

function formatDuration(seconds: number): string {
  if (seconds <= 0) return "—"
  if (seconds < 60) return `${seconds}s`
  const minutes = Math.floor(seconds / 60)
  const remaining = seconds % 60
  return remaining > 0 ? `${minutes}m ${remaining}s` : `${minutes}m`
}

function formatTokens(tokens: number): string {
  if (tokens >= 1_000_000) return `${(tokens / 1_000_000).toFixed(1)}M`
  if (tokens >= 1_000) return `${(tokens / 1_000).toFixed(1)}k`
  return `${tokens}`
}

function reviewTone(review: OverviewRecentReview): string {
  if (["queued", "analyzing", "posting"].includes(review.status)) {
    return "queued"
  }
  if (review.status === "failed") return "blocking"
  if (review.issue_count > 0) return "warning"
  return "passed"
}

function connectorTone(connector: OverviewAIConnector): string {
  return connector.is_default ? "active" : "idle"
}

export function OverviewScreen() {
  const { data, isLoading, error } = useOverview()

  if (isLoading) {
    return (
      <div className="grid place-items-center py-24 text-muted-foreground">
        Loading overview…
      </div>
    )
  }

  if (error || !data) {
    return (
      <div className="grid place-items-center py-24 text-destructive">
        Failed to load overview data.
      </div>
    )
  }

  const metrics = [
    { label: "Open reviews", value: `${data.metrics.open_reviews}` },
    {
      label: "Avg AI review",
      value: formatDuration(data.metrics.avg_review_seconds),
    },
    {
      label: "Issues found / wk",
      value: `${data.metrics.issues_found_this_week}`,
    },
    {
      label: "Tokens / mo",
      value: formatTokens(data.metrics.tokens_used_this_month),
    },
  ]

  return (
    <div className="space-y-6">
      <MetricRow items={metrics} />

      <div className="grid gap-6 xl:grid-cols-[1.35fr_0.9fr]">
        <Card>
          <CardHeader>
            <CardTitle>Recent review activity</CardTitle>
            <CardDescription>
              Provider, repository, and AI review status
            </CardDescription>
          </CardHeader>
          <CardContent>
            {data.recent_reviews.length === 0 ? (
              <p className="text-sm text-muted-foreground">No reviews yet.</p>
            ) : (
              <div className="space-y-3">
                {data.recent_reviews.map((review) => (
                  <div
                    key={review.id}
                    className="flex flex-col gap-3 rounded-lg border border-border/80 bg-muted/20 p-4 md:flex-row md:items-center md:justify-between"
                  >
                    <div>
                      <p className="font-medium">
                        #{review.pull_request_number} · {review.repository_name}
                      </p>
                      <p className="text-sm text-muted-foreground">
                        {review.provider_type || "—"} provider run
                      </p>
                    </div>
                    <div className="flex flex-wrap gap-2">
                      <ToneBadge tone={reviewTone(review)}>
                        {review.status}
                      </ToneBadge>
                      <ToneBadge tone="default">
                        {review.issue_count} issue
                        {review.issue_count === 1 ? "" : "s"}
                      </ToneBadge>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>AI connector health</CardTitle>
            <CardDescription>Active model endpoints</CardDescription>
          </CardHeader>
          <CardContent>
            {data.ai_connectors.length === 0 ? (
              <p className="text-sm text-muted-foreground">
                No AI connectors configured.
              </p>
            ) : (
              <div className="space-y-3">
                {data.ai_connectors.map((connector) => (
                  <div
                    key={connector.id}
                    className="flex items-center justify-between rounded-lg border border-border/80 bg-muted/20 p-4"
                  >
                    <div>
                      <p className="font-medium">{connector.name}</p>
                      <p className="text-sm text-muted-foreground">
                        {connector.provider_type}
                        {connector.model ? ` · ${connector.model}` : ""}
                      </p>
                    </div>
                    <ToneBadge tone={connectorTone(connector)}>
                      {connector.is_default ? "default" : connector.provider_type}
                    </ToneBadge>
                  </div>
                ))}
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      <div className="grid gap-6 xl:grid-cols-[1fr_1fr_0.9fr]">
        <Card>
          <CardHeader>
            <CardTitle>Reviews / week</CardTitle>
            <CardDescription>Throughput, last 7 days</CardDescription>
          </CardHeader>
          <CardContent>
            <BarChart values={data.reviews_per_day} />
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Issues by severity</CardTitle>
            <CardDescription>Current backlog across all repos</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-3">
              {data.issue_severity.map((item) => (
                <SeverityRow key={item.level} item={item} />
              ))}
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>AI tokens (mo)</CardTitle>
            <CardDescription>Current month usage</CardDescription>
          </CardHeader>
          <CardContent>
            <p className="text-3xl font-semibold tracking-tight">
              {formatTokens(data.metrics.tokens_used_this_month)}
            </p>
            <p className="mt-2 text-sm text-muted-foreground">
              Total LLM tokens consumed by reviews this month.
            </p>
          </CardContent>
        </Card>

        <Card className="xl:col-span-2">
          <CardHeader>
            <CardTitle>By repository</CardTitle>
            <CardDescription>
              Reviews, issues, provider, and active model
            </CardDescription>
          </CardHeader>
          <CardContent>
            {data.repositories.length === 0 ? (
              <p className="text-sm text-muted-foreground">
                No repositories connected.
              </p>
            ) : (
              <div className="space-y-3 text-sm">
                {data.repositories.map((repository) => (
                  <RepositoryRow key={repository.id} repository={repository} />
                ))}
              </div>
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  )
}

function SeverityRow({ item }: { item: OverviewSeverityCount }) {
  const tone = severityToneMap[item.level.toLowerCase()] ?? "default"
  return (
    <div className="flex items-center justify-between rounded-lg border border-border/80 bg-muted/20 p-4">
      <span className="capitalize">{item.level}</span>
      <ToneBadge tone={tone}>{item.count}</ToneBadge>
    </div>
  )
}

function RepositoryRow({ repository }: { repository: OverviewRepositoryStat }) {
  return (
    <div className="grid grid-cols-4 gap-3 rounded-lg border border-border/80 bg-muted/20 p-4">
      <span className="font-medium">{repository.name}</span>
      <span>{repository.provider_type || "—"}</span>
      <span className="text-muted-foreground">
        {repository.review_count} review
        {repository.review_count === 1 ? "" : "s"} · {repository.issue_count}{" "}
        issue{repository.issue_count === 1 ? "" : "s"}
      </span>
      <span className="text-muted-foreground">
        {repository.ai_connector_name || "Default"}
      </span>
    </div>
  )
}

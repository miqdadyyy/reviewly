import type { ReactNode } from "react"
import { Check } from "lucide-react"
import { Link } from "react-router-dom"

import { BarChart } from "@/components/bar-chart"
import { MetricRow } from "@/components/metric-row"
import { ToneBadge } from "@/components/tone-badge"
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { useOverview } from "@/lib/queries/overview"
import type {
  OverviewRecentReview,
  OverviewRepositoryStat,
  OverviewSeverityCount,
} from "@/lib/types"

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
    {
      label: "Open reviews",
      value: `${data.metrics.open_reviews}`,
      hint: "Queued or running right now",
    },
    {
      label: "Avg review time",
      value: formatDuration(data.metrics.avg_review_seconds),
      hint: "From webhook to posted comments",
    },
    {
      label: "Issues found",
      value: `${data.metrics.issues_found_this_week}`,
      hint: "In the last 7 days",
    },
    {
      label: "Tokens used",
      value: formatTokens(data.metrics.tokens_used_this_month),
      hint: "LLM tokens this month",
    },
  ]

  const setupSteps = [
    {
      label: "Add an AI connector",
      hint: "The model that reviews your pull requests.",
      to: "/ai",
      done: data.ai_connectors.length > 0,
    },
    {
      label: "Connect a Git provider and enable repositories",
      hint: "Synced repositories start disabled; switch on the ones to review.",
      to: "/git",
      done: data.repositories.length > 0,
    },
    {
      label: "Open or update a pull request",
      hint: "Reviewly reviews it and posts comments and a check.",
      to: "/review",
      done: data.recent_reviews.length > 0,
    },
  ]
  const stepsDone = setupSteps.filter((step) => step.done).length
  const nextStep = setupSteps.findIndex((step) => !step.done)
  const totalIssues = data.issue_severity.reduce(
    (sum, item) => sum + item.count,
    0
  )

  return (
    <div className="stagger space-y-6">
      {nextStep === -1 ? null : (
        <section className="relative overflow-hidden rounded-xl bg-sidebar text-sidebar-foreground shadow-md">
          <div className="relative p-6">
            <p className="text-xs font-medium tracking-[0.16em] text-sidebar-primary uppercase">
              Setup · {stepsDone} of {setupSteps.length} done
            </p>
            <h2 className="mt-2 font-display text-3xl font-semibold tracking-tight">
              {stepsDone === 0
                ? "Three steps to your first automated review"
                : "Almost there. Finish setting up your reviewer"}
            </h2>
            <ol className="mt-5 grid gap-2 lg:grid-cols-3">
              {setupSteps.map((step, index) => (
                <li key={step.label}>
                  <Link
                    to={step.to}
                    className={`flex h-full gap-3 rounded-lg border p-4 transition-colors ${
                      index === nextStep
                        ? "border-sidebar-primary bg-sidebar-accent"
                        : "border-sidebar-border hover:bg-sidebar-accent/60"
                    }`}
                  >
                    <span
                      className={`flex size-6 shrink-0 items-center justify-center rounded-full text-xs font-semibold ${
                        step.done
                          ? "bg-sidebar-primary text-sidebar-primary-foreground"
                          : "border border-sidebar-foreground/40"
                      }`}
                    >
                      {step.done ? <Check className="size-3.5" /> : index + 1}
                    </span>
                    <span>
                      <span
                        className={`block font-medium ${step.done ? "line-through opacity-60" : ""}`}
                      >
                        {step.label}
                      </span>
                      <span className="mt-0.5 block text-sm text-sidebar-foreground/65">
                        {step.hint}
                      </span>
                    </span>
                  </Link>
                </li>
              ))}
            </ol>
          </div>
        </section>
      )}

      <MetricRow items={metrics} />

      <div className="grid gap-6 xl:grid-cols-[1.4fr_1fr]">
        <Card>
          <CardHeader>
            <CardTitle>Recent reviews</CardTitle>
            <CardDescription>
              The latest pull requests Reviewly looked at
            </CardDescription>
            <CardAction>
              <Link
                to="/review"
                className="text-sm font-medium text-primary hover:underline"
              >
                View all
              </Link>
            </CardAction>
          </CardHeader>
          <CardContent>
            {data.recent_reviews.length === 0 ? (
              <EmptyNote>
                Nothing reviewed yet. Reviews appear here as soon as a pull
                request is opened or updated in an enabled repository.
              </EmptyNote>
            ) : (
              <ul className="divide-y divide-border/70">
                {data.recent_reviews.map((review) => (
                  <li key={review.id}>
                    <Link
                      to={`/queue/${review.id}`}
                      className="-mx-2 flex items-center gap-3 rounded-md px-2 py-3 hover:bg-accent/60"
                    >
                      <div className="min-w-0 flex-1">
                        <p className="truncate font-medium">
                          {review.title ||
                            `Pull request #${review.pull_request_number}`}
                        </p>
                        <p className="truncate text-xs text-muted-foreground">
                          {review.repository_name} #{review.pull_request_number}
                          {review.provider_type
                            ? ` · ${review.provider_type}`
                            : ""}
                        </p>
                      </div>
                      {review.status === "succeeded" ? (
                        <ToneBadge tone={reviewTone(review)}>
                          {review.issue_count === 0
                            ? "clean"
                            : `${review.issue_count} issue${review.issue_count === 1 ? "" : "s"}`}
                        </ToneBadge>
                      ) : (
                        <ToneBadge tone={reviewTone(review)}>
                          {review.status}
                        </ToneBadge>
                      )}
                    </Link>
                  </li>
                ))}
              </ul>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Reviews per day</CardTitle>
            <CardDescription>Throughput over the last 7 days</CardDescription>
          </CardHeader>
          <CardContent>
            <BarChart values={data.reviews_per_day} />
          </CardContent>
        </Card>
      </div>

      <div className="grid gap-6 xl:grid-cols-3">
        <Card>
          <CardHeader>
            <CardTitle>Issues by severity</CardTitle>
            <CardDescription>
              {totalIssues === 0
                ? "No findings recorded yet"
                : `${totalIssues} finding${totalIssues === 1 ? "" : "s"} across all repositories`}
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            {data.issue_severity.map((item) => (
              <SeverityRow key={item.level} item={item} total={totalIssues} />
            ))}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Repositories</CardTitle>
            <CardDescription>Reviews and findings per repository</CardDescription>
          </CardHeader>
          <CardContent>
            {data.repositories.length === 0 ? (
              <EmptyNote>
                No repositories enabled.{" "}
                <Link to="/git" className="font-medium text-primary hover:underline">
                  Connect one
                </Link>
              </EmptyNote>
            ) : (
              <ul className="divide-y divide-border/70">
                {data.repositories.map((repository) => (
                  <RepositoryRow key={repository.id} repository={repository} />
                ))}
              </ul>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>AI connectors</CardTitle>
            <CardDescription>Models available to the reviewer</CardDescription>
          </CardHeader>
          <CardContent>
            {data.ai_connectors.length === 0 ? (
              <EmptyNote>
                No AI connector yet.{" "}
                <Link to="/ai" className="font-medium text-primary hover:underline">
                  Add one
                </Link>
              </EmptyNote>
            ) : (
              <ul className="divide-y divide-border/70">
                {data.ai_connectors.map((connector) => (
                  <li
                    key={connector.id}
                    className="flex items-center justify-between gap-3 py-3"
                  >
                    <div className="min-w-0">
                      <p className="truncate font-medium">{connector.name}</p>
                      <p className="truncate text-xs text-muted-foreground">
                        {connector.provider_type}
                        {connector.model ? ` · ${connector.model}` : ""}
                      </p>
                    </div>
                    {connector.is_default ? (
                      <ToneBadge tone="active">default</ToneBadge>
                    ) : null}
                  </li>
                ))}
              </ul>
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  )
}

function EmptyNote({ children }: { children: ReactNode }) {
  return (
    <p className="rounded-lg border border-dashed px-4 py-6 text-center text-sm text-muted-foreground">
      {children}
    </p>
  )
}

const severityBarMap: Record<string, string> = {
  critical: "bg-destructive",
  high: "bg-chart-1",
  medium: "bg-chart-3",
  low: "bg-chart-2",
}

function SeverityRow({
  item,
  total,
}: {
  item: OverviewSeverityCount
  total: number
}) {
  const share = total > 0 ? (item.count / total) * 100 : 0
  return (
    <div>
      <div className="flex items-baseline justify-between text-sm">
        <span className="capitalize">{item.level}</span>
        <span className="font-medium tabular-nums">{item.count}</span>
      </div>
      <div className="mt-1.5 h-1.5 overflow-hidden rounded-full bg-muted">
        <div
          className={`h-full rounded-full ${severityBarMap[item.level.toLowerCase()] ?? "bg-chart-2"}`}
          style={{ width: `${share}%` }}
        />
      </div>
    </div>
  )
}

function RepositoryRow({ repository }: { repository: OverviewRepositoryStat }) {
  return (
    <li className="flex items-center justify-between gap-3 py-3">
      <div className="min-w-0">
        <p className="truncate font-medium">{repository.name}</p>
        <p className="truncate text-xs text-muted-foreground">
          {repository.provider_type || "git"} ·{" "}
          {repository.ai_connector_name || "default connector"}
        </p>
      </div>
      <p className="shrink-0 text-xs text-muted-foreground tabular-nums">
        {repository.review_count} review
        {repository.review_count === 1 ? "" : "s"} · {repository.issue_count}{" "}
        issue{repository.issue_count === 1 ? "" : "s"}
      </p>
    </li>
  )
}

import { Fragment, type ReactNode, useEffect, useMemo, useState } from "react"
import { useParams } from "react-router-dom"

import { ToneBadge } from "@/components/tone-badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { useReviewDetail } from "@/lib/queries/reviews"
import type { HeaderMeta } from "@/data/types"
import type { ReviewResultItem } from "@/lib/types"

type DetailScreenProps = {
  onHeaderUpdate: (header: HeaderMeta) => void
}

function statusLabel(status: number) {
  switch (status) {
    case 1:
      return "pending"
    case 2:
      return "posted"
    case 3:
      return "failed"
    default:
      return "unknown"
  }
}

function issueTone(level: string) {
  switch (level) {
    case "critical":
    case "high":
      return "blocking"
    case "medium":
      return "warning"
    default:
      return "queued"
  }
}

function severityBorder(level: string) {
  switch (level) {
    case "critical":
      return "border-l-destructive"
    case "high":
      return "border-l-chart-1"
    case "medium":
      return "border-l-chart-3"
    default:
      return "border-l-chart-2"
  }
}

function providerLabel(providerType: string) {
  switch (providerType.toLowerCase()) {
    case "github":
      return "GH"
    case "gitlab":
      return "GL"
    case "bitbucket":
      return "BB"
    default:
      return providerType || "Git"
  }
}

function renderInlineMarkdown(text: string): ReactNode[] {
  const parts = text.split(/(\*\*[^*]+\*\*|`[^`]+`)/g)
  return parts.map((part, index) => {
    if (part.length > 2 && part.startsWith("`") && part.endsWith("`")) {
      return (
        <code
          key={`${part}-${index}`}
          className="rounded bg-muted px-1 py-0.5 font-mono text-[0.85em] text-foreground"
        >
          {part.slice(1, -1)}
        </code>
      )
    }
    if (part.startsWith("**") && part.endsWith("**")) {
      return (
        <strong
          key={`${part}-${index}`}
          className="font-semibold text-foreground"
        >
          {part.slice(2, -2)}
        </strong>
      )
    }
    return <Fragment key={`${part}-${index}`}>{part}</Fragment>
  })
}

function MarkdownBlock({ value }: { value: string }) {
  const blocks = useMemo(() => parseMarkdownBlocks(value), [value])
  if (blocks.length === 0) {
    return null
  }

  return (
    <div className="space-y-3 text-sm leading-6 text-muted-foreground">
      {blocks.map((block, index) => {
        switch (block.type) {
          case "heading":
            return (
              <h3
                key={index}
                className="text-base font-semibold text-foreground"
              >
                {renderInlineMarkdown(block.content)}
              </h3>
            )
          case "bullet":
            return (
              <ul key={index} className="list-disc space-y-1 pl-5">
                {block.items.map((item, itemIndex) => (
                  <li key={itemIndex}>{renderInlineMarkdown(item)}</li>
                ))}
              </ul>
            )
          case "code":
            return (
              <div
                key={index}
                className="overflow-hidden rounded-lg border border-border/80 bg-background"
              >
                {block.language ? (
                  <div className="border-b border-border/80 bg-muted/50 px-3 py-1 text-xs font-medium tracking-wide text-muted-foreground uppercase">
                    {block.language}
                  </div>
                ) : null}
                <pre className="overflow-x-auto p-3 text-xs leading-5 text-foreground">
                  <code>{block.content}</code>
                </pre>
              </div>
            )
          default:
            return <p key={index}>{renderInlineMarkdown(block.content)}</p>
        }
      })}
    </div>
  )
}

type MarkdownBlockModel =
  | { type: "paragraph"; content: string }
  | { type: "heading"; content: string }
  | { type: "bullet"; items: string[] }
  | { type: "code"; content: string; language: string }

function parseMarkdownBlocks(value: string): MarkdownBlockModel[] {
  const lines = value.replace(/\r\n/g, "\n").split("\n")
  const blocks: MarkdownBlockModel[] = []
  let paragraph: string[] = []
  let bullets: string[] = []
  let codeLines: string[] = []
  let codeLanguage = ""

  const flushParagraph = () => {
    if (paragraph.length > 0) {
      blocks.push({ type: "paragraph", content: paragraph.join(" ") })
      paragraph = []
    }
  }
  const flushBullets = () => {
    if (bullets.length > 0) {
      blocks.push({ type: "bullet", items: bullets })
      bullets = []
    }
  }

  for (const line of lines) {
    const trimmed = line.trim()
    if (codeLanguage !== "" || trimmed.startsWith("```")) {
      if (trimmed.startsWith("```")) {
        if (codeLanguage === "") {
          flushParagraph()
          flushBullets()
          codeLanguage = trimmed.slice(3).trim() || "code"
          codeLines = []
        } else {
          blocks.push({
            type: "code",
            language: codeLanguage,
            content: codeLines.join("\n"),
          })
          codeLanguage = ""
          codeLines = []
        }
        continue
      }
      codeLines.push(line)
      continue
    }

    if (trimmed === "") {
      flushParagraph()
      flushBullets()
      continue
    }

    if (trimmed.startsWith("#")) {
      flushParagraph()
      flushBullets()
      blocks.push({ type: "heading", content: trimmed.replace(/^#+\s*/, "") })
      continue
    }

    if (
      trimmed.startsWith("- ") ||
      trimmed.startsWith("* ") ||
      trimmed.startsWith("• ")
    ) {
      flushParagraph()
      bullets.push(trimmed.slice(2).trim())
      continue
    }

    flushBullets()
    paragraph.push(trimmed)
  }

  if (codeLanguage !== "") {
    blocks.push({
      type: "code",
      language: codeLanguage,
      content: codeLines.join("\n"),
    })
  }
  flushParagraph()
  flushBullets()
  return blocks
}

export function DetailScreen({ onHeaderUpdate }: DetailScreenProps) {
  const { review_id: rawReviewID } = useParams()
  const reviewID = rawReviewID ? Number(rawReviewID) : null
  const validReviewID = Number.isFinite(reviewID) ? reviewID : null
  const { data: review, isLoading, error } = useReviewDetail(validReviewID)
  const [selectedFile, setSelectedFile] = useState<string | null>(null)

  const groupedItems = useMemo(() => {
    const groups = new Map<string, ReviewResultItem[]>()
    for (const item of review?.items ?? []) {
      const existing = groups.get(item.file_path) ?? []
      existing.push(item)
      groups.set(item.file_path, existing)
    }
    return Array.from(groups.entries()).map(([filePath, items]) => ({
      filePath,
      items,
    }))
  }, [review?.items])

  // null means "all files".
  const activeFile = groupedItems.some(
    (group) => group.filePath === selectedFile
  )
    ? selectedFile
    : null

  useEffect(() => {
    if (!review) return
    const provider = providerLabel(review.repository.provider_type)
    const repo = review.repository.full_name || review.repository.name
    onHeaderUpdate({
      crumb: ["Reviews", `#${review.pull_request.number}`],
      backTo: "/review",
      title: review.pull_request.title || "Pull request review",
      subtitle: `${provider} · ${repo} · branch ${review.pull_request.source_branch || "unknown"}`,
      actions: review.pull_request.url
        ? [
            {
              label: "Open on Git host ↗",
              variant: "ghost",
              onClick: () => window.open(review.pull_request.url, "_blank"),
            },
          ]
        : undefined,
    })
  }, [onHeaderUpdate, review])

  const activeItems = useMemo(
    () =>
      activeFile === null
        ? (review?.items ?? [])
        : (groupedItems.find((group) => group.filePath === activeFile)
            ?.items ?? []),
    [activeFile, groupedItems, review?.items]
  )

  if (isLoading) {
    return <p className="text-muted-foreground">Loading review detail...</p>
  }

  if (error || !review) {
    return (
      <p className="text-muted-foreground">Unable to load review detail.</p>
    )
  }

  const running = ["queued", "analyzing", "posting"].includes(review.status)
  const fileButton = (active: boolean) =>
    `flex w-full items-center justify-between gap-2 rounded-md px-3 py-2 text-left text-sm transition-colors ${
      active
        ? "bg-secondary font-medium text-secondary-foreground"
        : "hover:bg-accent"
    }`

  return (
    <div className="stagger grid items-start gap-6 xl:grid-cols-[280px_minmax(0,1fr)_320px]">
      <Card>
        <CardHeader>
          <CardTitle>Files</CardTitle>
          <CardDescription>Files with findings</CardDescription>
        </CardHeader>
        <CardContent>
          {groupedItems.length === 0 ? (
            <p className="text-sm text-muted-foreground">
              No file has findings.
            </p>
          ) : (
            <div className="space-y-1">
              <button
                type="button"
                onClick={() => setSelectedFile(null)}
                className={fileButton(activeFile === null)}
              >
                <span>All files</span>
                <span className="text-xs tabular-nums opacity-70">
                  {review.items.length}
                </span>
              </button>
              {groupedItems.map((file) => (
                <button
                  key={file.filePath}
                  type="button"
                  title={file.filePath}
                  onClick={() => setSelectedFile(file.filePath)}
                  className={fileButton(file.filePath === activeFile)}
                >
                  {/* rtl keeps the file name visible when the path is long */}
                  <span className="truncate font-mono text-xs [direction:rtl]">
                    <bdi>{file.filePath}</bdi>
                  </span>
                  <span className="text-xs tabular-nums opacity-70">
                    {file.items.length}
                  </span>
                </button>
              ))}
            </div>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Findings</CardTitle>
          <CardDescription>
            {activeFile ?? "Everything the reviewer flagged on this pull request"}
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          {activeItems.map((item) => (
            <div
              key={item.id}
              className={`rounded-lg border border-l-4 border-border/80 p-4 ${severityBorder(item.level)}`}
            >
              <p className="mb-3 truncate font-mono text-xs text-muted-foreground">
                {item.file_path}:{item.line_start || item.line_end}
              </p>
              <div className="flex flex-wrap items-center gap-2">
                <ToneBadge tone={issueTone(item.level)}>{item.level}</ToneBadge>
                <ToneBadge
                  tone={
                    item.status === 2
                      ? "passed"
                      : item.status === 3
                        ? "blocking"
                        : "queued"
                  }
                >
                  {statusLabel(item.status)}
                </ToneBadge>
              </div>
              <div className="mt-3">
                <MarkdownBlock value={item.content} />
              </div>
              {item.provider_comment_url ? (
                <Button
                  className="mt-4"
                  size="sm"
                  variant="outline"
                  onClick={() =>
                    window.open(item.provider_comment_url, "_blank")
                  }
                >
                  Open comment ↗
                </Button>
              ) : null}
            </div>
          ))}
          {activeItems.length === 0 ? (
            <p className="rounded-lg border border-dashed px-4 py-8 text-center text-sm text-muted-foreground">
              {running
                ? "The review is still running. Findings appear here when it finishes."
                : review.status === "failed"
                  ? "This review failed before it produced findings."
                  : "No issues found. The reviewer had nothing to flag."}
            </p>
          ) : null}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Summary</CardTitle>
          <CardDescription>Outcome for the whole pull request</CardDescription>
        </CardHeader>
        <CardContent>
          <div className="space-y-4">
            <div className="rounded-lg border border-border/80 bg-muted/20 p-4">
              <p className="font-medium">Review status</p>
              <div className="mt-3 flex flex-wrap gap-2">
                <ToneBadge
                  tone={
                    review.status === "succeeded"
                      ? "passed"
                      : review.status === "failed"
                        ? "blocking"
                        : "queued"
                  }
                >
                  {review.status}
                </ToneBadge>
                <ToneBadge tone={review.issue_count > 0 ? "warning" : "passed"}>
                  {review.issue_count} findings
                </ToneBadge>
              </div>
              <dl className="mt-4 space-y-1.5 text-sm">
                {[
                  ["Method", review.review_method.replaceAll("_", " ")],
                  [
                    "Model",
                    review.llm_provider.model || review.llm_provider.name || "—",
                  ],
                  ["Tokens", review.llm_total_tokens.toLocaleString()],
                ].map(([label, value]) => (
                  <div key={label} className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">{label}</dt>
                    <dd className="truncate font-medium">{value}</dd>
                  </div>
                ))}
              </dl>
            </div>
            <div className="rounded-lg border border-border/80 bg-muted/20 p-4">
              <p className="font-medium">Reviewer notes</p>
              <div className="mt-3">
                <MarkdownBlock
                  value={review.summary || "No summary stored for this review."}
                />
              </div>
            </div>
          </div>
        </CardContent>
      </Card>
    </div>
  )
}

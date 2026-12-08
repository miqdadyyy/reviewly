import { Fragment, type ReactNode, useEffect, useMemo, useState } from "react"
import { useParams } from "react-router-dom"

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
  const parts = text.split(/(\*\*[^*]+\*\*)/g)
  return parts.map((part, index) => {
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

  const activeFile = groupedItems.some(
    (group) => group.filePath === selectedFile
  )
    ? selectedFile
    : (groupedItems[0]?.filePath ?? null)

  useEffect(() => {
    if (!review) return
    const provider = providerLabel(review.repository.provider_type)
    const repo = review.repository.full_name || review.repository.name
    onHeaderUpdate({
      crumb: ["Reviews", `#${review.pull_request.number}`],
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
      groupedItems.find((group) => group.filePath === activeFile)?.items ?? [],
    [activeFile, groupedItems]
  )

  if (isLoading) {
    return <p className="text-muted-foreground">Loading review detail...</p>
  }

  if (error || !review) {
    return (
      <p className="text-muted-foreground">Unable to load review detail.</p>
    )
  }

  return (
    <div className="grid gap-6 xl:grid-cols-[260px_minmax(0,1fr)_320px]">
      <Card>
        <CardHeader>
          <CardTitle>Changed files</CardTitle>
          <CardDescription>Issue count per file</CardDescription>
        </CardHeader>
        <CardContent>
          <div className="space-y-2">
            {groupedItems.map((file) => (
              <button
                key={file.filePath}
                type="button"
                onClick={() => setSelectedFile(file.filePath)}
                className={`flex w-full items-center justify-between rounded-lg px-3 py-2 text-left text-sm ${
                  file.filePath === activeFile
                    ? "bg-primary text-primary-foreground"
                    : "bg-muted/60"
                }`}
              >
                <span className="truncate">{file.filePath}</span>
                <span className="rounded-full bg-background/20 px-2 py-0.5 text-xs">
                  {file.items.length}
                </span>
              </button>
            ))}
            {groupedItems.length === 0 ? (
              <p className="text-sm text-muted-foreground">
                No findings stored.
              </p>
            ) : null}
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>AI findings</CardTitle>
          <CardDescription>{activeFile ?? "No file selected"}</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          {activeItems.map((item) => (
            <div
              key={item.id}
              className="rounded-lg border border-border/80 bg-muted/20 p-4"
            >
              <div className="mb-3 rounded-lg border border-border/80 bg-background/80 p-3 font-mono text-sm">
                <DiffLine
                  tone="neutral"
                  code={`${item.file_path}:${item.line_start || item.line_end}`}
                />
              </div>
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
            <p className="text-sm text-muted-foreground">
              Select a file with findings to inspect comments.
            </p>
          ) : null}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>AI summary</CardTitle>
          <CardDescription>PR-level review outcome</CardDescription>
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
              <p className="mt-3 text-sm text-muted-foreground">
                LLM tokens: {review.llm_total_tokens.toLocaleString()}
              </p>
            </div>
            <div className="rounded-lg border border-border/80 bg-muted/20 p-4">
              <p className="font-medium">Summary</p>
              <div className="mt-3">
                <MarkdownBlock
                  value={review.summary || "No summary stored for this review."}
                />
              </div>
            </div>
            <div className="flex gap-3">
              <Button disabled>Approve</Button>
              <Button variant="outline" disabled>
                Request changes
              </Button>
            </div>
          </div>
        </CardContent>
      </Card>
    </div>
  )
}

import { useMemo, useState } from "react"

import { ToneBadge } from "@/components/tone-badge"
import { Avatar, AvatarFallback } from "@/components/ui/avatar"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import { useReviews } from "@/lib/queries/reviews"
import type { ReviewListItem } from "@/lib/types"

type ReviewScreenProps = {
  onOpenDetail: (reviewId: number) => void
}

function initials(value: string) {
  const normalized = value.trim()
  if (!normalized) return "AI"
  return normalized
    .split(/\s+/)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase())
    .join("")
}

function formatProvider(providerType: string) {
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

function formatUpdatedAt(review: ReviewListItem) {
  const value = review.pull_request.updated_at ?? review.updated_at
  if (!value) return "—"
  return new Intl.DateTimeFormat(undefined, {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(value))
}

function reviewTone(review: ReviewListItem) {
  if (["queued", "analyzing", "posting"].includes(review.status)) {
    return "queued"
  }
  if (review.status === "failed") return "blocking"
  if (review.issue_count > 0) return "warning"
  return "passed"
}

export function ReviewScreen({ onOpenDetail }: ReviewScreenProps) {
  const [search, setSearch] = useState("")
  const [provider, setProvider] = useState("all")
  const [status, setStatus] = useState("all")
  const [repository, setRepository] = useState("all")
  const { data: reviews = [], isLoading, error } = useReviews()

  const repositories = useMemo(() => {
    const names = new Map<string, number>()
    for (const review of reviews) {
      const repoName = review.repository.full_name || review.repository.name
      names.set(repoName, (names.get(repoName) ?? 0) + 1)
    }
    return Array.from(names.entries())
  }, [reviews])

  const filteredReviews = useMemo(() => {
    const normalizedSearch = search.trim().toLowerCase()
    return reviews.filter((review) => {
      const repoName = review.repository.full_name || review.repository.name
      const matchesSearch =
        normalizedSearch === "" ||
        review.pull_request.title.toLowerCase().includes(normalizedSearch) ||
        repoName.toLowerCase().includes(normalizedSearch) ||
        String(review.pull_request.number).includes(normalizedSearch)
      const matchesProvider =
        provider === "all" || review.repository.provider_type === provider
      const matchesStatus = status === "all" || review.status === status
      const matchesRepository = repository === "all" || repoName === repository
      return (
        matchesSearch && matchesProvider && matchesStatus && matchesRepository
      )
    })
  }, [provider, repository, reviews, search, status])

  return (
    <Card>
      <CardHeader>
        <CardTitle>Pull request reviews</CardTitle>
        <CardDescription>
          Search, filter, and open AI review results
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="flex flex-wrap gap-3">
          <Input
            placeholder="Search reviews..."
            className="w-48"
            value={search}
            onChange={(event) => setSearch(event.target.value)}
          />
          <Select value={provider} onValueChange={setProvider}>
            <SelectTrigger className="w-32">
              <SelectValue placeholder="Provider" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">All</SelectItem>
              <SelectItem value="github">GitHub</SelectItem>
              <SelectItem value="gitlab">GitLab</SelectItem>
              <SelectItem value="bitbucket">Bitbucket</SelectItem>
            </SelectContent>
          </Select>
          <Select value={status} onValueChange={setStatus}>
            <SelectTrigger className="w-36">
              <SelectValue placeholder="Status" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">All status</SelectItem>
              <SelectItem value="queued">Queued</SelectItem>
              <SelectItem value="analyzing">Analyzing</SelectItem>
              <SelectItem value="posting">Posting</SelectItem>
              <SelectItem value="succeeded">Succeeded</SelectItem>
              <SelectItem value="failed">Failed</SelectItem>
              <SelectItem value="cancelled">Cancelled</SelectItem>
            </SelectContent>
          </Select>
        </div>

        <ToggleGroup
          type="single"
          value={repository}
          onValueChange={(value) => value && setRepository(value)}
          variant="outline"
        >
          <ToggleGroupItem value="all">
            all repos · {reviews.length}
          </ToggleGroupItem>
          {repositories.map(([repoName, count]) => (
            <ToggleGroupItem key={repoName} value={repoName}>
              {repoName} · {count}
            </ToggleGroupItem>
          ))}
        </ToggleGroup>

        <div className="overflow-hidden rounded-xl border border-border/80">
          <Table>
            <TableHeader>
              <TableRow className="bg-muted/40">
                <TableHead>PR</TableHead>
                <TableHead>Repo</TableHead>
                <TableHead>Author</TableHead>
                <TableHead>AI</TableHead>
                <TableHead>Issues</TableHead>
                <TableHead>Updated</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {filteredReviews.map((review) => {
                const repoName =
                  review.repository.full_name || review.repository.name
                const tone = reviewTone(review)
                return (
                  <TableRow
                    key={review.id}
                    className="cursor-pointer"
                    tabIndex={0}
                    onClick={() => onOpenDetail(review.id)}
                    onKeyDown={(event) => {
                      if (event.key === "Enter") onOpenDetail(review.id)
                    }}
                  >
                    <TableCell>
                      <p className="font-medium">
                        #{review.pull_request.number} ·{" "}
                        {review.pull_request.title}
                      </p>
                      <p className="mt-1 text-muted-foreground">
                        {review.pull_request.state || review.status}
                      </p>
                    </TableCell>
                    <TableCell>
                      <p>{repoName}</p>
                      <p className="text-muted-foreground">
                        {formatProvider(review.repository.provider_type)} ·{" "}
                        {review.review_method}
                      </p>
                    </TableCell>
                    <TableCell>
                      <Avatar size="sm">
                        <AvatarFallback>
                          {initials(review.pull_request.author)}
                        </AvatarFallback>
                      </Avatar>
                    </TableCell>
                    <TableCell>
                      <ToneBadge tone={tone}>{review.status}</ToneBadge>
                    </TableCell>
                    <TableCell>
                      <ToneBadge
                        tone={review.issue_count > 0 ? "warning" : "passed"}
                      >
                        {review.issue_count} found
                      </ToneBadge>
                    </TableCell>
                    <TableCell>
                      <div className="flex items-center justify-between gap-2">
                        <span className="text-muted-foreground">
                          {formatUpdatedAt(review)}
                        </span>
                        <Button size="sm" variant="outline">
                          Open
                        </Button>
                      </div>
                    </TableCell>
                  </TableRow>
                )
              })}
              {!isLoading && filteredReviews.length === 0 ? (
                <TableRow>
                  <TableCell
                    colSpan={6}
                    className="py-8 text-center text-muted-foreground"
                  >
                    {error
                      ? "Unable to load reviews."
                      : reviews.length === 0
                        ? "No reviews yet. Open or update a pull request in an active repository to trigger one."
                        : "No reviews match these filters."}
                  </TableCell>
                </TableRow>
              ) : null}
              {isLoading ? (
                <TableRow>
                  <TableCell
                    colSpan={6}
                    className="py-8 text-center text-muted-foreground"
                  >
                    Loading reviews...
                  </TableCell>
                </TableRow>
              ) : null}
            </TableBody>
          </Table>
        </div>
      </CardContent>
    </Card>
  )
}

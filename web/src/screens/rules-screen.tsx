import { type KeyboardEvent, useMemo, useState } from "react"

import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Checkbox } from "@/components/ui/checkbox"
import { Combobox } from "@/components/ui/combobox"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
import { Textarea } from "@/components/ui/textarea"
import type { ApiError } from "@/lib/api"
import { useRepos } from "@/lib/queries/repos"
import {
  useRepositoryRule,
  useUpsertRepositoryRule,
} from "@/lib/queries/rules"
import type { ReviewBlockThreshold, ReviewIssueLevel } from "@/lib/types"

const ALL_SEVERITIES: ReviewIssueLevel[] = ["low", "medium", "high", "critical"]

const SEVERITY_OPTIONS: Array<{ value: ReviewIssueLevel; label: string }> = [
  { value: "low", label: "Low" },
  { value: "medium", label: "Medium" },
  { value: "high", label: "High" },
  { value: "critical", label: "Critical" },
]

const BLOCK_THRESHOLD_OPTIONS: Array<{
  value: ReviewBlockThreshold
  label: string
}> = [
  { value: "critical", label: "Block on Critical only" },
  { value: "high", label: "Block on High and above" },
  { value: "medium", label: "Block on Medium and above" },
  { value: "low", label: "Block on Low and above" },
  { value: "none", label: "Never block" },
]

function getApiErrorMessage(error: unknown, fallback: string): string {
  if (error && typeof error === "object" && "message" in error) {
    const message = (error as ApiError).message
    if (typeof message === "string" && message.length > 0) return message
  }
  return fallback
}

export function RulesScreen() {
  const reposQuery = useRepos()
  const repositories = useMemo(
    () => reposQuery.data?.repositories ?? [],
    [reposQuery.data?.repositories]
  )
  const repoOptions = useMemo(
    () =>
      repositories.map((repo) => ({
        value: String(repo.id),
        label: repo.full_name || repo.name,
      })),
    [repositories]
  )

  const [pickedRepoId, setSelectedRepoId] = useState<number | null>(null)
  // Default to the first repository until the user picks one.
  const selectedRepoId = pickedRepoId ?? repositories[0]?.id ?? null
  const [content, setContent] = useState<string>("")
  const [isEnabled, setIsEnabled] = useState<boolean>(true)
  const [severities, setSeverities] =
    useState<ReviewIssueLevel[]>(ALL_SEVERITIES)
  const [blockThreshold, setBlockThreshold] =
    useState<ReviewBlockThreshold>("high")
  const [ignoredFileTypes, setIgnoredFileTypes] = useState<string[]>([])
  const [ignoredFileTypeInput, setIgnoredFileTypeInput] = useState<string>("")
  const [summarizePRDescription, setSummarizePRDescription] =
    useState<boolean>(false)
  const [savedAt, setSavedAt] = useState<number | null>(null)

  const ruleQuery = useRepositoryRule(selectedRepoId)
  const upsertMutation = useUpsertRepositoryRule()

  // Reset the form when a different rule loads (render-time state adjustment, not an effect).
  const [loadedData, setLoadedData] = useState<typeof ruleQuery.data>()
  if (ruleQuery.isSuccess && ruleQuery.data !== loadedData) {
    setLoadedData(ruleQuery.data)
    const rule = ruleQuery.data?.rule ?? null
    if (rule) {
      setContent(rule.content)
      setIsEnabled(rule.is_enabled)
      setSeverities(rule.severities?.length ? rule.severities : ALL_SEVERITIES)
      setBlockThreshold(rule.block_threshold ?? "high")
      setIgnoredFileTypes(rule.ignored_file_types ?? [])
      setSummarizePRDescription(rule.summarize_pr_description ?? false)
    } else {
      setContent("")
      setIsEnabled(true)
      setSeverities(ALL_SEVERITIES)
      setBlockThreshold("high")
      setIgnoredFileTypes([])
      setSummarizePRDescription(false)
    }
    setIgnoredFileTypeInput("")
    setSavedAt(null)
  }

  const selectedRepo = useMemo(
    () => repositories.find((repo) => repo.id === selectedRepoId) ?? null,
    [repositories, selectedRepoId]
  )

  const canSave =
    selectedRepoId !== null &&
    severities.length > 0 &&
    !upsertMutation.isPending

  const markDirty = () => {
    if (savedAt !== null) setSavedAt(null)
  }

  const toggleSeverity = (level: ReviewIssueLevel, checked: boolean) => {
    if (checked && severities.includes(level)) return
    if (!checked && (!severities.includes(level) || severities.length <= 1)) return
    setSeverities((current) => {
      if (checked) {
        return Array.from(new Set([...current, level]))
      }
      return current.filter((item) => item !== level)
    })
    markDirty()
  }

  const commitIgnoredFileTypeInput = () => {
    const nextItems = ignoredFileTypeInput
      .split(",")
      .map((item) => item.trim())
      .filter((item) => item.length > 0)
    if (nextItems.length === 0) return
    setIgnoredFileTypes((current) => Array.from(new Set([...current, ...nextItems])))
    setIgnoredFileTypeInput("")
    markDirty()
  }

  const handleIgnoredFileTypeKeyDown = (
    event: KeyboardEvent<HTMLInputElement>
  ) => {
    if (event.key !== "Enter" && event.key !== ",") return
    event.preventDefault()
    commitIgnoredFileTypeInput()
  }

  const handleSave = async () => {
    if (selectedRepoId === null) return
    await upsertMutation.mutateAsync({
      repository_id: selectedRepoId,
      content,
      is_enabled: isEnabled,
      severities,
      block_threshold: blockThreshold,
      ignored_file_types: ignoredFileTypes,
      summarize_pr_description: summarizePRDescription,
    })
    setSavedAt(Date.now())
  }

  if (reposQuery.isLoading) {
    return (
      <Card>
        <CardContent className="p-6 text-sm text-muted-foreground">
          Loading repositories…
        </CardContent>
      </Card>
    )
  }

  if (reposQuery.isError) {
    return (
      <Card>
        <CardContent className="p-6 text-sm text-destructive">
          {getApiErrorMessage(reposQuery.error, "Failed to load repositories")}
        </CardContent>
      </Card>
    )
  }

  if (repositories.length === 0) {
    return (
      <Card>
        <CardHeader>
          <CardTitle>No connected repositories</CardTitle>
          <CardDescription>
            Connect a repository before authoring review rules.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <div className="rounded-lg border border-dashed border-border p-6 text-sm text-muted-foreground">
            Head to the Repositories screen to link a GitHub, GitLab, or
            Bitbucket account, then come back here to define review rules.
          </div>
        </CardContent>
      </Card>
    )
  }

  return (
    <div className="grid gap-6 xl:grid-cols-[0.9fr_1.1fr]">
      <Card className="overflow-hidden">
        <CardHeader>
          <CardTitle>Repository</CardTitle>
          <CardDescription>
            Pick the repository whose review rule you want to edit.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="space-y-1.5">
            <Label htmlFor="rules-repo-select">Repository</Label>
            <Combobox
              id="rules-repo-select"
              options={repoOptions}
              value={selectedRepoId !== null ? String(selectedRepoId) : ""}
              onValueChange={(value) => setSelectedRepoId(Number(value))}
              placeholder="Select a repository"
              searchPlaceholder="Search repositories…"
              emptyText="No repositories found."
            />
          </div>

          {selectedRepo && (
            <div className="rounded-lg border border-border/80 bg-muted/20 p-4 text-sm">
              <p className="font-medium">{selectedRepo.full_name}</p>
              <p className="mt-1 text-muted-foreground">
                {selectedRepo.provider_name} · {selectedRepo.default_branch}
              </p>
            </div>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Review rule</CardTitle>
          <CardDescription>
            Plain-language guidance the AI reviewer applies to pull requests in
            this repository.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-5">
          {ruleQuery.isLoading && selectedRepoId !== null ? (
            <div className="rounded-lg border border-dashed border-border p-5 text-sm text-muted-foreground">
              Loading rule…
            </div>
          ) : ruleQuery.isError ? (
            <div className="rounded-lg border border-destructive/40 bg-destructive/5 p-5 text-sm text-destructive">
              {getApiErrorMessage(ruleQuery.error, "Failed to load rule")}
            </div>
          ) : (
            <>
              <div className="space-y-1.5">
                <Label htmlFor="rule-content">Rule content</Label>
                <Textarea
                  id="rule-content"
                  value={content}
                  onChange={(event) => {
                    setContent(event.target.value)
                    if (savedAt !== null) setSavedAt(null)
                  }}
                  placeholder="e.g. Always use Fiber status constants (fiber.StatusOK), never net/http."
                  className="min-h-40"
                />
                <p className="text-xs text-muted-foreground">
                  Describe the conventions, gotchas, and review priorities for
                  this repo. Markdown is supported.
                </p>
              </div>

              <div className="flex items-center justify-between rounded-lg border border-border/80 bg-muted/20 px-4 py-3">
                <div className="space-y-0.5">
                  <Label htmlFor="rule-enabled" className="text-sm font-medium">
                    Apply this rule on every review
                  </Label>
                  <p className="text-xs text-muted-foreground">
                    Disable to keep the draft without affecting reviews.
                  </p>
                </div>
                <Switch
                  id="rule-enabled"
                  checked={isEnabled}
                  onCheckedChange={(checked) => {
                    setIsEnabled(checked)
                    if (savedAt !== null) setSavedAt(null)
                  }}
                />
              </div>

              <div className="space-y-3 rounded-lg border border-border/80 bg-muted/20 p-4">
                <div className="space-y-0.5">
                  <Label className="text-sm font-medium">
                    Severities to review
                  </Label>
                  <p className="text-xs text-muted-foreground">
                    Findings outside the selected severities are not reported.
                  </p>
                </div>
                <div className="grid gap-3 sm:grid-cols-2">
                  {SEVERITY_OPTIONS.map((option) => (
                    <label
                      key={option.value}
                      className="flex items-center gap-2 text-sm"
                    >
                      <Checkbox
                        checked={severities.includes(option.value)}
                        onCheckedChange={(checked) =>
                          toggleSeverity(option.value, checked === true)
                        }
                      />
                      {option.label}
                    </label>
                  ))}
                </div>
                <p className="text-xs text-muted-foreground">
                  At least one severity must remain selected.
                </p>
              </div>

              <div className="space-y-1.5">
                <Label htmlFor="block-threshold">Block checks</Label>
                <Select
                  value={blockThreshold}
                  onValueChange={(value) => {
                    setBlockThreshold(value as ReviewBlockThreshold)
                    markDirty()
                  }}
                >
                  <SelectTrigger id="block-threshold" className="w-full">
                    <SelectValue placeholder="Choose block threshold" />
                  </SelectTrigger>
                  <SelectContent>
                    {BLOCK_THRESHOLD_OPTIONS.map((option) => (
                      <SelectItem key={option.value} value={option.value}>
                        {option.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <p className="text-xs text-muted-foreground">
                  Choose the minimum severity that fails the merge-gate check.
                  Only reviewed severities can block.
                </p>
              </div>

              <div className="space-y-2">
                <div className="space-y-1.5">
                  <Label htmlFor="ignored-file-types">Ignore file types</Label>
                  <Input
                    id="ignored-file-types"
                    value={ignoredFileTypeInput}
                    onChange={(event) => setIgnoredFileTypeInput(event.target.value)}
                    onKeyDown={handleIgnoredFileTypeKeyDown}
                    onBlur={commitIgnoredFileTypeInput}
                    placeholder=".md, *.lock, vendor/**"
                  />
                  <p className="text-xs text-muted-foreground">
                    Press Enter or comma to add patterns. Matching files are
                    skipped during review.
                  </p>
                </div>
                {ignoredFileTypes.length > 0 && (
                  <div className="flex flex-wrap gap-2">
                    {ignoredFileTypes.map((pattern) => (
                      <span
                        key={pattern}
                        className="inline-flex items-center gap-1 rounded-full border border-border bg-background px-2.5 py-1 text-xs"
                      >
                        {pattern}
                        <button
                          type="button"
                          className="text-muted-foreground transition-colors hover:text-foreground"
                          aria-label={`Remove ${pattern}`}
                          onClick={() => {
                            setIgnoredFileTypes((current) =>
                              current.filter((item) => item !== pattern)
                            )
                            markDirty()
                          }}
                        >
                          ×
                        </button>
                      </span>
                    ))}
                  </div>
                )}
              </div>

              <div className="flex items-center justify-between rounded-lg border border-border/80 bg-muted/20 px-4 py-3">
                <div className="space-y-0.5">
                  <Label
                    htmlFor="summarize-pr-description"
                    className="text-sm font-medium"
                  >
                    Rewrite pull request description with AI summary
                  </Label>
                  <p className="text-xs text-muted-foreground">
                    When enabled, Reviewly updates the PR description on every
                    review run. Existing text is preserved below the AI summary.
                  </p>
                </div>
                <Switch
                  id="summarize-pr-description"
                  checked={summarizePRDescription}
                  onCheckedChange={(checked) => {
                    setSummarizePRDescription(checked)
                    markDirty()
                  }}
                />
              </div>

              {upsertMutation.isError && (
                <p className="text-sm text-destructive">
                  {getApiErrorMessage(
                    upsertMutation.error,
                    "Failed to save rule"
                  )}
                </p>
              )}

              <div className="flex items-center justify-end gap-3 pt-2">
                {upsertMutation.isPending ? (
                  <span className="text-sm text-muted-foreground">
                    Saving…
                  </span>
                ) : savedAt !== null && upsertMutation.isSuccess ? (
                  <span className="text-sm text-muted-foreground">
                    Saved
                  </span>
                ) : null}
                <Button onClick={handleSave} disabled={!canSave}>
                  {upsertMutation.isPending ? "Saving…" : "Save rule"}
                </Button>
              </div>
            </>
          )}
        </CardContent>
      </Card>
    </div>
  )
}

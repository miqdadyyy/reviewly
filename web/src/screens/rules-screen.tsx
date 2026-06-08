import { useEffect, useMemo, useState } from "react"

import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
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

  const [selectedRepoId, setSelectedRepoId] = useState<number | null>(null)
  const [content, setContent] = useState<string>("")
  const [isEnabled, setIsEnabled] = useState<boolean>(true)
  const [savedAt, setSavedAt] = useState<number | null>(null)

  useEffect(() => {
    if (selectedRepoId === null && repositories.length > 0) {
      setSelectedRepoId(repositories[0].id)
    }
  }, [repositories, selectedRepoId])

  const ruleQuery = useRepositoryRule(selectedRepoId)
  const upsertMutation = useUpsertRepositoryRule()

  useEffect(() => {
    if (!ruleQuery.isSuccess) return
    const rule = ruleQuery.data?.rule ?? null
    if (rule) {
      setContent(rule.content)
      setIsEnabled(rule.is_enabled)
    } else {
      setContent("")
      setIsEnabled(true)
    }
    setSavedAt(null)
  }, [ruleQuery.isSuccess, ruleQuery.data])

  const selectedRepo = useMemo(
    () => repositories.find((repo) => repo.id === selectedRepoId) ?? null,
    [repositories, selectedRepoId]
  )

  const trimmedContent = content.trim()
  const canSave =
    selectedRepoId !== null &&
    trimmedContent.length > 0 &&
    !upsertMutation.isPending

  const handleSave = async () => {
    if (selectedRepoId === null) return
    await upsertMutation.mutateAsync({
      repository_id: selectedRepoId,
      content,
      is_enabled: isEnabled,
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
            <Select
              value={selectedRepoId !== null ? String(selectedRepoId) : ""}
              onValueChange={(value) => setSelectedRepoId(Number(value))}
            >
              <SelectTrigger id="rules-repo-select" className="w-full">
                <SelectValue placeholder="Select a repository" />
              </SelectTrigger>
              <SelectContent>
                {repositories.map((repo) => (
                  <SelectItem key={repo.id} value={String(repo.id)}>
                    {repo.full_name || repo.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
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

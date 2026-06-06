import { useMemo, useState } from "react"
import { useSearchParams } from "react-router-dom"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { useConnectors } from "@/lib/queries/connectors"
import type { ApiError } from "@/lib/api"
import {
  useConnectProvider,
  useDisconnectRepo,
  useGithubAppInstallURL,
  useGithubAppManifest,
  useRegisterProvider,
  useRepos,
  useUpdateRepoAIConnector,
  useUpdateRepoStatus,
} from "@/lib/queries/repos"
import type { Repo, VcsProviderType } from "@/lib/types"

const PROVIDERS: Array<{ type: VcsProviderType; label: string }> = [
  { type: "github", label: "GitHub" },
  { type: "gitlab", label: "GitLab" },
  { type: "bitbucket", label: "Bitbucket" },
]

const DEFAULT_REDIRECT_URL = "http://localhost:8080/api/v1/git/callback"
const REPO_STATUS_ACTIVE = 200
const REPO_STATUS_INACTIVE = 0
const DEFAULT_AI_CONNECTOR_VALUE = "default"

function getApiErrorMessage(error: unknown): string {
  if (error && typeof error === "object" && "message" in error) {
    const message = (error as { message?: unknown }).message
    if (typeof message === "string") return message
  }
  return "Something went wrong"
}

function formatLastSynced(value: string | null): string {
  if (!value) return "Never"
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return "Never"
  return date.toLocaleString()
}

function submitGithubManifestForm(actionURL: string, manifest: string) {
  const form = document.createElement("form")
  form.method = "post"
  form.action = actionURL
  form.target = "_self"
  form.style.display = "none"

  const input = document.createElement("input")
  input.type = "hidden"
  input.name = "manifest"
  input.value = manifest
  form.appendChild(input)

  document.body.appendChild(form)
  form.submit()
  form.remove()
}

export function RepositoriesScreen() {
  const reposQuery = useRepos()
  const connectorsQuery = useConnectors()
  const repos = useMemo(
    () => reposQuery.data?.repositories ?? [],
    [reposQuery.data]
  )
  const connectors = useMemo(
    () => connectorsQuery.data ?? [],
    [connectorsQuery.data]
  )
  const defaultAIConnector = reposQuery.data?.defaultAIConnector ?? null
  const connectedTypes = new Set(repos.map((repo) => repo.provider_type))
  const [search, setSearch] = useState("")
  const [providerFilter, setProviderFilter] = useState("all")
  const [languageFilter, setLanguageFilter] = useState("all")
  const [visibilityFilter, setVisibilityFilter] = useState("all")

  const [oauthSetupOpen, setOauthSetupOpen] = useState(false)
  const [githubSetupOpen, setGithubSetupOpen] = useState(false)
  const [setupProviderType, setSetupProviderType] =
    useState<VcsProviderType>("github")

  const [pendingDisconnect, setPendingDisconnect] = useState<Repo | null>(null)
  const disconnectMutation = useDisconnectRepo()
  const updateStatusMutation = useUpdateRepoStatus()
  const updateAIConnectorMutation = useUpdateRepoAIConnector()
  const installURLMutation = useGithubAppInstallURL()

  const [searchParams, setSearchParams] = useSearchParams()
  const justConnected = searchParams.get("connected") === "1"
  const githubAppCreated = searchParams.get("github_app_created") === "1"
  const githubProviderID = Number(searchParams.get("provider_id") ?? "")
  const [bannerDismissed, setBannerDismissed] = useState(false)
  const [installBannerDismissed, setInstallBannerDismissed] = useState(false)
  const showBanner = justConnected && !bannerDismissed
  const showInstallBanner =
    githubAppCreated && githubProviderID > 0 && !installBannerDismissed

  const dismissBanner = () => {
    setBannerDismissed(true)
    const next = new URLSearchParams(searchParams)
    next.delete("connected")
    setSearchParams(next, { replace: true })
  }

  const dismissInstallBanner = () => {
    setInstallBannerDismissed(true)
    const next = new URLSearchParams(searchParams)
    next.delete("github_app_created")
    next.delete("provider_id")
    setSearchParams(next, { replace: true })
  }

  const openSetup = (providerType: VcsProviderType) => {
    setSetupProviderType(providerType)
    if (providerType === "github") {
      setGithubSetupOpen(true)
      return
    }
    setOauthSetupOpen(true)
  }

  const closeSetup = () => {
    setOauthSetupOpen(false)
  }

  const confirmDisconnect = () => {
    if (!pendingDisconnect) return
    disconnectMutation.mutate(pendingDisconnect.id, {
      onSuccess: () => setPendingDisconnect(null),
    })
  }

  const languages = useMemo(() => {
    return Array.from(
      new Set(repos.map((repo) => repo.language).filter(Boolean))
    ).sort((a, b) => a.localeCompare(b))
  }, [repos])

  const filteredRepos = useMemo(() => {
    const normalizedSearch = search.trim().toLowerCase()
    return repos.filter((repo) => {
      const matchesSearch =
        normalizedSearch.length === 0 ||
        repo.full_name.toLowerCase().includes(normalizedSearch) ||
        repo.name.toLowerCase().includes(normalizedSearch) ||
        repo.owner.toLowerCase().includes(normalizedSearch)
      const matchesProvider =
        providerFilter === "all" || repo.provider_type === providerFilter
      const matchesLanguage =
        languageFilter === "all" || repo.language === languageFilter
      const matchesVisibility =
        visibilityFilter === "all" ||
        (visibilityFilter === "private" ? repo.private : !repo.private)

      return (
        matchesSearch && matchesProvider && matchesLanguage && matchesVisibility
      )
    })
  }, [languageFilter, providerFilter, repos, search, visibilityFilter])

  const updateRepoStatus = (repo: Repo, checked: boolean) => {
    updateStatusMutation.mutate({
      id: repo.id,
      status: checked ? REPO_STATUS_ACTIVE : REPO_STATUS_INACTIVE,
    })
  }

  const updateRepoAIConnector = (repo: Repo, value: string) => {
    updateAIConnectorMutation.mutate({
      id: repo.id,
      body: {
        ai_connector_id:
          value === DEFAULT_AI_CONNECTOR_VALUE ? null : Number(value),
      },
    })
  }

  const installGithubApp = async () => {
    if (githubProviderID <= 0) return
    const resp = await installURLMutation.mutateAsync(githubProviderID)
    window.location.href = resp.installation_url
  }

  return (
    <div className="space-y-6">
      {showBanner && (
        <div className="flex items-start justify-between gap-3 rounded-lg border border-emerald-500/30 bg-emerald-500/10 p-4 text-sm text-emerald-700 dark:text-emerald-300">
          <div>
            <p className="font-medium">Repositories connected.</p>
            <p className="text-emerald-700/80 dark:text-emerald-300/80">
              We synced your repositories from the provider.
            </p>
          </div>
          <Button size="sm" variant="ghost" onClick={dismissBanner}>
            Dismiss
          </Button>
        </div>
      )}

      {showInstallBanner && (
        <div className="flex flex-col gap-4 rounded-lg border border-amber-500/30 bg-amber-500/10 p-4 text-sm text-amber-800 md:flex-row md:items-start md:justify-between dark:text-amber-200">
          <div>
            <p className="font-medium">GitHub App created.</p>
            <p className="mt-1 text-amber-800/80 dark:text-amber-200/80">
              Install it on your account or organization to sync repositories.
            </p>
            {installURLMutation.isError && (
              <p className="mt-2 text-destructive">
                {getApiErrorMessage(installURLMutation.error)}
              </p>
            )}
          </div>
          <div className="flex gap-2 md:shrink-0">
            <Button
              size="sm"
              onClick={installGithubApp}
              disabled={installURLMutation.isPending}
            >
              {installURLMutation.isPending
                ? "Preparing…"
                : "Install GitHub App"}
            </Button>
            <Button size="sm" variant="ghost" onClick={dismissInstallBanner}>
              Dismiss
            </Button>
          </div>
        </div>
      )}

      <div className="grid gap-4 md:grid-cols-3">
        {PROVIDERS.map((provider) => {
          const connected = connectedTypes.has(provider.type)
          return (
            <Card key={provider.type} size="sm">
              <CardHeader>
                <CardTitle>{provider.label}</CardTitle>
                <CardDescription>
                  {connected ? "Connected" : "Not connected"}
                </CardDescription>
              </CardHeader>
              <CardContent>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => openSetup(provider.type)}
                >
                  {connected ? "Reconnect" : "Set up"}
                </Button>
              </CardContent>
            </Card>
          )
        })}
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Connected repositories</CardTitle>
          <CardDescription>
            Repositories synced from your providers
          </CardDescription>
        </CardHeader>
        <CardContent>
          {repos.length > 0 && (
            <div className="mb-4 grid gap-3 rounded-lg border border-border/80 bg-muted/10 p-3 md:grid-cols-[1.2fr_0.8fr_0.8fr_0.8fr]">
              <Input
                placeholder="Search repositories..."
                value={search}
                onChange={(event) => setSearch(event.target.value)}
              />
              <Select value={providerFilter} onValueChange={setProviderFilter}>
                <SelectTrigger className="w-full">
                  <SelectValue placeholder="Provider" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">All providers</SelectItem>
                  {PROVIDERS.map((provider) => (
                    <SelectItem key={provider.type} value={provider.type}>
                      {provider.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <Select value={languageFilter} onValueChange={setLanguageFilter}>
                <SelectTrigger className="w-full">
                  <SelectValue placeholder="Language" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">All languages</SelectItem>
                  {languages.map((language) => (
                    <SelectItem key={language} value={language}>
                      {language}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <Select
                value={visibilityFilter}
                onValueChange={setVisibilityFilter}
              >
                <SelectTrigger className="w-full">
                  <SelectValue placeholder="Visibility" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">Public and private</SelectItem>
                  <SelectItem value="public">Public only</SelectItem>
                  <SelectItem value="private">Private only</SelectItem>
                </SelectContent>
              </Select>
            </div>
          )}

          {reposQuery.isLoading ? (
            <div className="space-y-3">
              {[0, 1, 2].map((i) => (
                <div
                  key={i}
                  className="grid gap-3 rounded-lg border border-border/80 bg-muted/20 p-4 md:grid-cols-[1.4fr_0.7fr_0.6fr_0.6fr_0.9fr_0.9fr_0.7fr_auto] md:items-center"
                >
                  <div className="h-4 w-3/4 animate-pulse rounded bg-muted" />
                  <div className="h-4 w-2/3 animate-pulse rounded bg-muted" />
                  <div className="h-4 w-1/2 animate-pulse rounded bg-muted" />
                  <div className="h-5 w-16 animate-pulse rounded bg-muted" />
                  <div className="h-4 w-3/4 animate-pulse rounded bg-muted" />
                  <div className="h-8 w-full animate-pulse rounded bg-muted" />
                  <div className="h-7 w-20 animate-pulse rounded bg-muted" />
                </div>
              ))}
            </div>
          ) : reposQuery.isError ? (
            <div className="rounded-lg border border-destructive/30 bg-destructive/10 p-4 text-sm text-destructive">
              <p className="font-medium">Failed to load repositories</p>
              <p className="text-destructive/80">
                {getApiErrorMessage(reposQuery.error)}
              </p>
            </div>
          ) : repos.length === 0 ? (
            <div className="rounded-lg border border-dashed border-border/80 bg-muted/10 p-8 text-center">
              <p className="font-medium">No repositories connected yet.</p>
              <p className="mt-1 text-sm text-muted-foreground">
                Set up a provider above to sync your repositories.
              </p>
            </div>
          ) : filteredRepos.length === 0 ? (
            <div className="rounded-lg border border-dashed border-border/80 bg-muted/10 p-8 text-center">
              <p className="font-medium">No repositories match your filters.</p>
              <p className="mt-1 text-sm text-muted-foreground">
                Adjust the provider, language, visibility, or search filters.
              </p>
            </div>
          ) : (
            <div className="space-y-3">
              {filteredRepos.map((repo) => (
                <div
                  key={repo.id}
                  className="grid gap-3 rounded-lg border border-border/80 bg-muted/20 p-4 md:grid-cols-[1.4fr_0.7fr_0.6fr_0.6fr_0.9fr_0.95fr_0.7fr_auto] md:items-center"
                >
                  <div>
                    <p className="font-medium">{repo.full_name}</p>
                    <p className="text-xs text-muted-foreground">
                      {repo.provider_name}
                    </p>
                  </div>
                  <span className="text-muted-foreground capitalize">
                    {repo.provider_type}
                  </span>
                  <span className="text-muted-foreground">
                    {repo.language || "—"}
                  </span>
                  <div>
                    <Badge variant={repo.private ? "secondary" : "outline"}>
                      {repo.private ? "Private" : "Public"}
                    </Badge>
                  </div>
                  <span className="text-xs text-muted-foreground">
                    {formatLastSynced(repo.last_synced_at)}
                  </span>
                  <Select
                    value={
                      repo.ai_connector_id
                        ? String(repo.ai_connector_id)
                        : DEFAULT_AI_CONNECTOR_VALUE
                    }
                    onValueChange={(value) =>
                      updateRepoAIConnector(repo, value)
                    }
                    disabled={
                      updateAIConnectorMutation.isPending &&
                      updateAIConnectorMutation.variables?.id === repo.id
                    }
                  >
                    <SelectTrigger className="h-8 w-full min-w-36 text-xs">
                      <SelectValue placeholder="AI provider" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem
                        value={DEFAULT_AI_CONNECTOR_VALUE}
                        disabled={!defaultAIConnector && connectors.length > 0}
                      >
                        {defaultAIConnector
                          ? `Default · ${defaultAIConnector.name}`
                          : "Default provider (none configured)"}
                      </SelectItem>
                      {connectors.map((connector) => (
                        <SelectItem
                          key={connector.id}
                          value={String(connector.id)}
                        >
                          {connector.name} · {connector.model}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <div className="flex items-center">
                    <button
                      type="button"
                      role="switch"
                      aria-checked={repo.status === REPO_STATUS_ACTIVE}
                      aria-label={`Set ${repo.full_name} status`}
                      disabled={
                        updateStatusMutation.isPending &&
                        updateStatusMutation.variables?.id === repo.id
                      }
                      onClick={() =>
                        updateRepoStatus(
                          repo,
                          repo.status !== REPO_STATUS_ACTIVE
                        )
                      }
                      className="relative inline-flex h-8 w-24 shrink-0 items-center rounded-full border border-border bg-muted px-1 text-[11px] font-medium transition-colors outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-60 aria-checked:border-emerald-500/50 aria-checked:bg-emerald-500/15"
                    >
                      <span
                        aria-hidden="true"
                        className="absolute left-1 size-6 rounded-full bg-background shadow-sm transition-transform aria-checked:translate-x-14"
                        aria-checked={repo.status === REPO_STATUS_ACTIVE}
                      />
                      <span className="z-10 flex w-full justify-between px-2 text-muted-foreground transition-colors">
                        <span
                          className={
                            repo.status === REPO_STATUS_ACTIVE
                              ? "text-emerald-700 dark:text-emerald-300"
                              : "text-transparent"
                          }
                        >
                          Active
                        </span>
                        <span
                          className={
                            repo.status === REPO_STATUS_ACTIVE
                              ? "text-transparent"
                              : "text-foreground"
                          }
                        >
                          Inactive
                        </span>
                      </span>
                    </button>
                  </div>
                  <div className="flex items-center gap-2 justify-self-end">
                    <a
                      href={repo.html_url}
                      target="_blank"
                      rel="noreferrer"
                      className="text-sm text-primary underline-offset-4 hover:underline"
                    >
                      Open ↗
                    </a>
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => setPendingDisconnect(repo)}
                    >
                      Disconnect
                    </Button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>

      <GithubAppSetupDialog
        open={githubSetupOpen}
        onClose={() => setGithubSetupOpen(false)}
      />

      <ProviderSetupDialog
        open={oauthSetupOpen}
        providerType={setupProviderType}
        onClose={closeSetup}
      />

      <Dialog
        open={pendingDisconnect !== null}
        onOpenChange={(open) => {
          if (!open) setPendingDisconnect(null)
        }}
      >
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>
              Disconnect {pendingDisconnect?.full_name}?
            </DialogTitle>
            <DialogDescription>
              This removes the repository from Reviewly. You can reconnect later
              by re-authorizing the provider.
            </DialogDescription>
          </DialogHeader>
          {disconnectMutation.isError && (
            <p className="text-sm text-destructive">
              {getApiErrorMessage(disconnectMutation.error)}
            </p>
          )}
          <DialogFooter>
            <Button
              variant="outline"
              onClick={() => setPendingDisconnect(null)}
              disabled={disconnectMutation.isPending}
            >
              Cancel
            </Button>
            <Button
              variant="destructive"
              onClick={confirmDisconnect}
              disabled={disconnectMutation.isPending}
            >
              {disconnectMutation.isPending ? "Disconnecting…" : "Disconnect"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}

type GithubAppSetupDialogProps = {
  open: boolean
  onClose: () => void
}

function GithubAppSetupDialog({ open, onClose }: GithubAppSetupDialogProps) {
  const [isOrganization, setIsOrganization] = useState(false)
  const [organizationName, setOrganizationName] = useState("")
  const [errorMessage, setErrorMessage] = useState<string | null>(null)
  const manifestMutation = useGithubAppManifest()

  const canSubmit =
    !manifestMutation.isPending &&
    (!isOrganization || organizationName.trim().length > 0)

  const reset = () => {
    setIsOrganization(false)
    setOrganizationName("")
    setErrorMessage(null)
  }

  const handleOpenChange = (next: boolean) => {
    if (!next) {
      onClose()
      reset()
    }
  }

  const handleSubmit = async (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (!canSubmit) return
    setErrorMessage(null)

    try {
      const resp = await manifestMutation.mutateAsync({
        organization: isOrganization,
        organization_name: isOrganization ? organizationName.trim() : undefined,
      })
      submitGithubManifestForm(resp.action_url, resp.manifest)
    } catch (err) {
      const apiErr = err as ApiError | null
      setErrorMessage(getApiErrorMessage(apiErr))
    }
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent className="sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            Github Provider <span aria-hidden="true">●</span>
          </DialogTitle>
          <DialogDescription>
            To integrate your GitHub account with our services, you'll need to
            create and install a GitHub app. This process is straightforward and
            only takes a few minutes. Click the button below to get started.
          </DialogDescription>
        </DialogHeader>

        <form className="space-y-6" onSubmit={handleSubmit}>
          <div className="flex flex-wrap items-center gap-3 sm:gap-4">
            <Label
              htmlFor="github-organization"
              className="text-base text-foreground"
            >
              Organization?
            </Label>
            <button
              type="button"
              role="switch"
              id="github-organization"
              aria-checked={isOrganization}
              onClick={() => setIsOrganization((current) => !current)}
              className="relative grid h-9 w-[184px] shrink-0 grid-cols-2 items-center overflow-hidden rounded-full border border-border bg-muted/70 p-1 text-xs font-medium shadow-inner transition-colors outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"
            >
              <span
                aria-hidden="true"
                className={`absolute inset-y-1 left-1 w-[calc(50%-4px)] rounded-full bg-background shadow-sm transition-transform duration-200 ease-out ${
                  isOrganization ? "translate-x-full" : "translate-x-0"
                }`}
              />
              <span
                className={`relative z-10 text-center transition-colors ${
                  isOrganization ? "text-muted-foreground" : "text-foreground"
                }`}
              >
                User
              </span>
              <span
                className={`relative z-10 text-center transition-colors ${
                  isOrganization
                    ? "text-emerald-700 dark:text-emerald-300"
                    : "text-muted-foreground"
                }`}
              >
                Org
              </span>
            </button>
          </div>

          {isOrganization && (
            <div className="space-y-1.5">
              <Label htmlFor="github-organization-name">
                Organization name
              </Label>
              <Input
                id="github-organization-name"
                value={organizationName}
                onChange={(e) => setOrganizationName(e.target.value)}
                placeholder="my-github-org"
                required
              />
            </div>
          )}

          {errorMessage && (
            <p className="text-sm text-destructive">{errorMessage}</p>
          )}

          <DialogFooter className="items-center justify-between gap-3 sm:justify-between">
            <p className="text-sm text-muted-foreground">
              Unsure if you already have an app?
            </p>
            <Button type="submit" disabled={!canSubmit}>
              {manifestMutation.isPending ? "Preparing…" : "Create GitHub App"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}

type ProviderSetupDialogProps = {
  open: boolean
  providerType: VcsProviderType
  onClose: () => void
}

function ProviderSetupDialog({
  open,
  providerType,
  onClose,
}: ProviderSetupDialogProps) {
  const [name, setName] = useState("")
  const [clientId, setClientId] = useState("")
  const [clientSecret, setClientSecret] = useState("")
  const [redirectUrl, setRedirectUrl] = useState(DEFAULT_REDIRECT_URL)
  const [scopes, setScopes] = useState("")
  const [baseUrl, setBaseUrl] = useState("")
  const [errorMessage, setErrorMessage] = useState<string | null>(null)

  const registerMutation = useRegisterProvider()
  const connectMutation = useConnectProvider()
  const isPending = registerMutation.isPending || connectMutation.isPending

  const canSubmit =
    clientId.trim().length > 0 &&
    clientSecret.trim().length > 0 &&
    redirectUrl.trim().length > 0 &&
    !isPending

  const resetForm = () => {
    setName("")
    setClientId("")
    setClientSecret("")
    setRedirectUrl(DEFAULT_REDIRECT_URL)
    setScopes("")
    setBaseUrl("")
    setErrorMessage(null)
  }

  const handleOpenChange = (next: boolean) => {
    if (!next) {
      onClose()
      resetForm()
    }
  }

  const handleSubmit = async (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (!canSubmit) return
    setErrorMessage(null)

    const trimmedScopes = scopes
      .split(",")
      .map((s) => s.trim())
      .filter((s) => s.length > 0)

    try {
      const registered = await registerMutation.mutateAsync({
        provider_type: providerType,
        name: name.trim() || undefined,
        client_id: clientId.trim(),
        client_secret: clientSecret,
        redirect_url: redirectUrl.trim(),
        scopes: trimmedScopes.length > 0 ? trimmedScopes : undefined,
        base_url: baseUrl.trim() || undefined,
      })
      const connect = await connectMutation.mutateAsync(registered.provider_id)
      window.location.href = connect.authorize_url
    } catch (err) {
      const apiErr = err as ApiError | null
      setErrorMessage(getApiErrorMessage(apiErr))
    }
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>Set up provider</DialogTitle>
          <DialogDescription>
            Register OAuth credentials, then authorize to sync repositories.
          </DialogDescription>
        </DialogHeader>

        <form className="space-y-4" onSubmit={handleSubmit}>
          <div className="space-y-1.5">
            <Label>Provider</Label>
            <Input value={providerType} readOnly disabled />
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="provider-name">Name</Label>
            <Input
              id="provider-name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="Optional display name"
            />
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="provider-client-id">Client ID</Label>
            <Input
              id="provider-client-id"
              value={clientId}
              onChange={(e) => setClientId(e.target.value)}
              required
            />
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="provider-client-secret">Client secret</Label>
            <Input
              id="provider-client-secret"
              type="password"
              value={clientSecret}
              onChange={(e) => setClientSecret(e.target.value)}
              required
            />
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="provider-redirect">Redirect URL</Label>
            <Input
              id="provider-redirect"
              value={redirectUrl}
              onChange={(e) => setRedirectUrl(e.target.value)}
              required
            />
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="provider-scopes">Scopes</Label>
            <Input
              id="provider-scopes"
              value={scopes}
              onChange={(e) => setScopes(e.target.value)}
              placeholder="comma,separated,scopes"
            />
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="provider-base-url">Base URL</Label>
            <Input
              id="provider-base-url"
              value={baseUrl}
              onChange={(e) => setBaseUrl(e.target.value)}
              placeholder="Optional self-hosted URL"
            />
          </div>

          {errorMessage && (
            <p className="text-sm text-destructive">{errorMessage}</p>
          )}

          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => handleOpenChange(false)}
              disabled={isPending}
            >
              Cancel
            </Button>
            <Button type="submit" disabled={!canSubmit}>
              {isPending ? "Connecting…" : "Authorize"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}

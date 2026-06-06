import { useState } from "react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Checkbox } from "@/components/ui/checkbox"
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
import type { ApiError } from "@/lib/api"
import {
  useConnectors,
  useCreateConnector,
  useDeleteConnector,
  useTestConnector,
  useUpdateConnector,
} from "@/lib/queries/connectors"
import type {
  AiProviderType,
  Connector,
  UpdateConnectorRequest,
} from "@/lib/types"

const PROVIDER_OPTIONS: Array<{ value: AiProviderType; label: string }> = [
  { value: "openai", label: "OpenAI" },
  { value: "anthropic", label: "Anthropic" },
  { value: "custom", label: "Custom" },
]

function getApiErrorMessage(error: unknown): string {
  if (error && typeof error === "object" && "message" in error) {
    const message = (error as { message?: unknown }).message
    if (typeof message === "string") return message
  }
  return "Something went wrong"
}

function providerLabel(value: string): string {
  const match = PROVIDER_OPTIONS.find((option) => option.value === value)
  return match ? match.label : value
}

export function AiConnectorsScreen() {
  const connectorsQuery = useConnectors()
  const connectors = connectorsQuery.data ?? []

  const [createOpen, setCreateOpen] = useState(false)
  const [editTarget, setEditTarget] = useState<Connector | null>(null)
  const [pendingDelete, setPendingDelete] = useState<Connector | null>(null)

  const deleteMutation = useDeleteConnector()

  const confirmDelete = () => {
    if (!pendingDelete) return
    deleteMutation.mutate(pendingDelete.id, {
      onSuccess: () => setPendingDelete(null),
    })
  }

  return (
    <div className="space-y-6">
      <Card>
        <CardHeader className="flex flex-row items-start justify-between gap-4">
          <div className="space-y-1.5">
            <CardTitle>AI connectors</CardTitle>
            <CardDescription>
              Models, BYO keys, and custom endpoints used for code review
            </CardDescription>
          </div>
          <Button size="sm" onClick={() => setCreateOpen(true)}>
            Add connector
          </Button>
        </CardHeader>
        <CardContent>
          {connectorsQuery.isLoading ? (
            <div className="space-y-3">
              {[0, 1, 2].map((i) => (
                <div
                  key={i}
                  className="grid gap-3 rounded-lg border border-border/80 bg-muted/20 p-4 md:grid-cols-[1.4fr_0.7fr_0.9fr_1fr_auto] md:items-center"
                >
                  <div className="h-4 w-3/4 animate-pulse rounded bg-muted" />
                  <div className="h-4 w-2/3 animate-pulse rounded bg-muted" />
                  <div className="h-4 w-1/2 animate-pulse rounded bg-muted" />
                  <div className="h-4 w-3/4 animate-pulse rounded bg-muted" />
                  <div className="h-7 w-32 animate-pulse rounded bg-muted" />
                </div>
              ))}
            </div>
          ) : connectorsQuery.isError ? (
            <div className="rounded-lg border border-destructive/30 bg-destructive/10 p-4 text-sm text-destructive">
              <p className="font-medium">Failed to load connectors</p>
              <p className="text-destructive/80">
                {getApiErrorMessage(connectorsQuery.error)}
              </p>
            </div>
          ) : connectors.length === 0 ? (
            <div className="rounded-lg border border-dashed border-border/80 bg-muted/10 p-8 text-center">
              <p className="font-medium">No AI connectors yet.</p>
              <p className="mt-1 text-sm text-muted-foreground">
                Add a connector to start running AI-powered reviews.
              </p>
            </div>
          ) : (
            <div className="space-y-3">
              {connectors.map((connector) => {
                const displayName = connector.name?.trim()
                  ? connector.name
                  : providerLabel(connector.provider_type)
                return (
                  <div
                    key={connector.id}
                    className="grid gap-3 rounded-lg border border-border/80 bg-muted/20 p-4 md:grid-cols-[1.4fr_0.7fr_0.9fr_1fr_auto] md:items-center"
                  >
                    <div>
                      <p className="font-medium">
                        {displayName}
                        {connector.is_default && (
                          <Badge className="ml-2 align-middle">Default</Badge>
                        )}
                      </p>
                      {connector.base_url && (
                        <p className="text-xs text-muted-foreground">
                          {connector.base_url}
                        </p>
                      )}
                    </div>
                    <div>
                      <Badge variant="outline" className="capitalize">
                        {providerLabel(connector.provider_type)}
                      </Badge>
                    </div>
                    <span className="text-sm text-muted-foreground">
                      {connector.model || "—"}
                    </span>
                    <span className="font-mono text-xs text-muted-foreground">
                      {connector.api_key || "—"}
                    </span>
                    <div className="flex items-center gap-2 justify-self-end">
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => setEditTarget(connector)}
                      >
                        Edit
                      </Button>
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => setPendingDelete(connector)}
                      >
                        Delete
                      </Button>
                    </div>
                  </div>
                )
              })}
            </div>
          )}
        </CardContent>
      </Card>

      <CreateConnectorDialog
        open={createOpen}
        onClose={() => setCreateOpen(false)}
      />

      <EditConnectorDialog
        key={editTarget?.id ?? "none"}
        connector={editTarget}
        onClose={() => setEditTarget(null)}
      />

      <Dialog
        open={pendingDelete !== null}
        onOpenChange={(open) => {
          if (!open) setPendingDelete(null)
        }}
      >
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>
              Delete connector{" "}
              {pendingDelete?.name?.trim()
                ? pendingDelete.name
                : pendingDelete
                  ? providerLabel(pendingDelete.provider_type)
                  : ""}
              ?
            </DialogTitle>
            <DialogDescription>
              This removes the connector from Reviewly. Reviews using it will
              fall back to other connectors.
            </DialogDescription>
          </DialogHeader>
          {deleteMutation.isError && (
            <p className="text-sm text-destructive">
              {getApiErrorMessage(deleteMutation.error)}
            </p>
          )}
          <DialogFooter>
            <Button
              variant="outline"
              onClick={() => setPendingDelete(null)}
              disabled={deleteMutation.isPending}
            >
              Cancel
            </Button>
            <Button
              variant="destructive"
              onClick={confirmDelete}
              disabled={deleteMutation.isPending}
            >
              {deleteMutation.isPending ? "Deleting…" : "Delete"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}

type CreateConnectorDialogProps = {
  open: boolean
  onClose: () => void
}

function CreateConnectorDialog({ open, onClose }: CreateConnectorDialogProps) {
  const [providerType, setProviderType] = useState<AiProviderType | "">("")
  const [name, setName] = useState("")
  const [apiKey, setApiKey] = useState("")
  const [model, setModel] = useState("")
  const [baseUrl, setBaseUrl] = useState("")
  const [isDefault, setIsDefault] = useState(false)
  const [availableModels, setAvailableModels] = useState<string[]>([])
  const [errorMessage, setErrorMessage] = useState<string | null>(null)

  const createMutation = useCreateConnector()
  const testMutation = useTestConnector()
  const isPending = createMutation.isPending

  const canSubmit =
    providerType !== "" &&
    apiKey.trim().length > 0 &&
    model.trim().length > 0 &&
    !isPending

  const canTest =
    providerType !== "" && apiKey.trim().length > 0 && !testMutation.isPending

  const resetForm = () => {
    setProviderType("")
    setName("")
    setApiKey("")
    setModel("")
    setBaseUrl("")
    setIsDefault(false)
    setAvailableModels([])
    setErrorMessage(null)
    testMutation.reset()
  }

  const invalidateModels = () => {
    if (availableModels.length > 0) {
      setAvailableModels([])
      setModel("")
    }
    if (testMutation.isError || testMutation.isSuccess) {
      testMutation.reset()
    }
  }

  const handleOpenChange = (next: boolean) => {
    if (!next) {
      onClose()
      resetForm()
    }
  }

  const handleTest = async () => {
    if (!canTest) return
    try {
      const result = await testMutation.mutateAsync({
        provider_type: providerType as AiProviderType,
        api_key: apiKey,
        base_url: baseUrl.trim() || undefined,
      })
      const models = result.models ?? []
      setAvailableModels(models)
      setModel(models[0] ?? "")
    } catch {
      setAvailableModels([])
      setModel("")
    }
  }

  const handleSubmit = async (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (!canSubmit) return
    setErrorMessage(null)

    try {
      await createMutation.mutateAsync({
        provider_type: providerType as AiProviderType,
        name: name.trim() || undefined,
        api_key: apiKey,
        model: model.trim(),
        base_url: baseUrl.trim() || undefined,
        is_default: isDefault || undefined,
      })
      onClose()
      resetForm()
    } catch (err) {
      const apiErr = err as ApiError | null
      setErrorMessage(getApiErrorMessage(apiErr))
    }
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>Add AI connector</DialogTitle>
          <DialogDescription>
            Connect a model provider with your API key
          </DialogDescription>
        </DialogHeader>

        <form className="space-y-4" onSubmit={handleSubmit}>
          <div className="space-y-1.5">
            <Label htmlFor="connector-base-url">Base URL</Label>
            <Input
              id="connector-base-url"
              value={baseUrl}
              onChange={(e) => {
                setBaseUrl(e.target.value)
                invalidateModels()
              }}
              placeholder="For custom endpoints"
            />
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="connector-provider">Provider</Label>
            <Select
              value={providerType}
              onValueChange={(value) => {
                setProviderType(value as AiProviderType)
                invalidateModels()
              }}
            >
              <SelectTrigger id="connector-provider" className="w-full">
                <SelectValue placeholder="Select a provider" />
              </SelectTrigger>
              <SelectContent>
                {PROVIDER_OPTIONS.map((option) => (
                  <SelectItem key={option.value} value={option.value}>
                    {option.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="connector-name">Name</Label>
            <Input
              id="connector-name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="Optional display name"
            />
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="connector-api-key">API key</Label>
            <Input
              id="connector-api-key"
              type="password"
              value={apiKey}
              onChange={(e) => {
                setApiKey(e.target.value)
                invalidateModels()
              }}
              placeholder="sk-..."
              required
            />
          </div>

          <div className="flex items-center gap-3">
            <Button
              type="button"
              variant="outline"
              onClick={handleTest}
              disabled={!canTest}
            >
              {testMutation.isPending ? "Testing…" : "Test"}
            </Button>
            {testMutation.isPending ? (
              <p className="text-sm text-muted-foreground">Testing…</p>
            ) : testMutation.isError ? (
              <p className="text-sm text-destructive">
                {getApiErrorMessage(testMutation.error)}
              </p>
            ) : availableModels.length > 0 ? (
              <p className="text-sm text-muted-foreground">
                {availableModels.length} model
                {availableModels.length === 1 ? "" : "s"} found
              </p>
            ) : null}
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="connector-model">Model</Label>
            <Select
              value={model}
              onValueChange={(value) => setModel(value)}
              disabled={availableModels.length === 0}
            >
              <SelectTrigger id="connector-model" className="w-full">
                <SelectValue
                  placeholder={
                    availableModels.length === 0
                      ? "Test connection to load models"
                      : "Select a model"
                  }
                />
              </SelectTrigger>
              <SelectContent>
                {availableModels.map((m) => (
                  <SelectItem key={m} value={m}>
                    {m}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          <div className="flex items-center gap-2">
            <Checkbox
              id="connector-default"
              checked={isDefault}
              onCheckedChange={(checked) => setIsDefault(checked === true)}
            />
            <Label htmlFor="connector-default" className="font-normal">
              Set as default AI provider
            </Label>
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
              {isPending ? "Saving…" : "Save connector"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}

type EditConnectorDialogProps = {
  connector: Connector | null
  onClose: () => void
}

function EditConnectorDialog({ connector, onClose }: EditConnectorDialogProps) {
  const [name, setName] = useState(() => connector?.name ?? "")
  const [apiKey, setApiKey] = useState("")
  const [model, setModel] = useState(() => connector?.model ?? "")
  const [baseUrl, setBaseUrl] = useState(() => connector?.base_url ?? "")
  const [isDefault, setIsDefault] = useState(
    () => connector?.is_default ?? false
  )
  const [errorMessage, setErrorMessage] = useState<string | null>(null)

  const updateMutation = useUpdateConnector()
  const isPending = updateMutation.isPending
  const open = connector !== null

  const handleOpenChange = (next: boolean) => {
    if (!next) {
      onClose()
    }
  }

  const handleSubmit = async (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (!connector || isPending) return
    setErrorMessage(null)

    const body: UpdateConnectorRequest = {}
    const trimmedName = name.trim()
    const trimmedModel = model.trim()
    const trimmedBaseUrl = baseUrl.trim()

    if (trimmedName !== (connector.name ?? "")) {
      body.name = trimmedName
    }
    if (trimmedModel !== (connector.model ?? "") && trimmedModel.length > 0) {
      body.model = trimmedModel
    }
    if (trimmedBaseUrl !== (connector.base_url ?? "")) {
      body.base_url = trimmedBaseUrl
    }
    if (apiKey.length > 0) {
      body.api_key = apiKey
    }
    if (isDefault !== (connector.is_default ?? false)) {
      body.is_default = isDefault
    }

    try {
      await updateMutation.mutateAsync({ id: connector.id, body })
      onClose()
    } catch (err) {
      const apiErr = err as ApiError | null
      setErrorMessage(getApiErrorMessage(apiErr))
    }
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>Edit AI connector</DialogTitle>
          <DialogDescription>
            Update model, key, or endpoint. Leave the API key blank to keep the
            existing one.
          </DialogDescription>
        </DialogHeader>

        <form className="space-y-4" onSubmit={handleSubmit}>
          <div className="space-y-1.5">
            <Label>Provider</Label>
            <Input
              value={connector ? providerLabel(connector.provider_type) : ""}
              readOnly
              disabled
            />
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="edit-connector-name">Name</Label>
            <Input
              id="edit-connector-name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="Optional display name"
            />
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="edit-connector-api-key">API key</Label>
            <Input
              id="edit-connector-api-key"
              type="password"
              value={apiKey}
              onChange={(e) => setApiKey(e.target.value)}
              placeholder="Leave blank to keep current"
            />
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="edit-connector-model">Model</Label>
            <Input
              id="edit-connector-model"
              value={model}
              onChange={(e) => setModel(e.target.value)}
              placeholder="e.g. gpt-4o, claude-3-7-sonnet"
            />
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="edit-connector-base-url">Base URL</Label>
            <Input
              id="edit-connector-base-url"
              value={baseUrl}
              onChange={(e) => setBaseUrl(e.target.value)}
              placeholder="For custom endpoints"
            />
          </div>

          <div className="flex items-center gap-2">
            <Checkbox
              id="edit-connector-default"
              checked={isDefault}
              onCheckedChange={(checked) => setIsDefault(checked === true)}
            />
            <Label htmlFor="edit-connector-default" className="font-normal">
              Set as default AI provider
            </Label>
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
            <Button type="submit" disabled={isPending}>
              {isPending ? "Saving…" : "Save changes"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}

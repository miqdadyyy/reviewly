import { useMemo, useState } from "react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Switch } from "@/components/ui/switch"
import {
  useReviewMethodConfig,
  useUpdateReviewMethodConfig,
} from "@/lib/queries/review-methods"
import type { ApiError } from "@/lib/api"
import type { ReviewMethod, ReviewMethodSettings } from "@/lib/types"

function formatSettingLabel(key: string): string {
  return key
    .split("_")
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join(" ")
}

type MethodGuide = {
  context: string
  calls: string
  bestFor: string
  depth: number
  cost: number
}

// What each strategy sends to the model, so the trade-off is visible before saving.
const methodGuide: Record<ReviewMethod, MethodGuide> = {
  diff_only: {
    context: "The diff of each changed file",
    calls: "One call per changed file",
    bestFor: "Fast, cheap feedback on small pull requests.",
    depth: 1,
    cost: 1,
  },
  file_by_file: {
    context: "The diff plus the full file",
    calls: "One call per changed file",
    bestFor: "Everyday reviews where the surrounding code matters.",
    depth: 2,
    cost: 2,
  },
  two_pass: {
    context: "The diff first, then the full file for flagged files",
    calls: "A cheap triage call per file, then a deep call per flagged file",
    bestFor: "Large pull requests where most files are routine.",
    depth: 2,
    cost: 2,
  },
  dependency_aware: {
    context: "The diff, the full file and related changes in the same PR",
    calls: "One call per changed file",
    bestFor: "Changes that span files, such as a new signature and its callers.",
    depth: 3,
    cost: 3,
  },
  semantic_chunk: {
    context: "Groups of nearby changes with the code around them",
    calls: "One call per group of changes",
    bestFor: "Very large files that the other methods skip.",
    depth: 2,
    cost: 2,
  },
}

const settingGuide: Record<string, { label: string; help: string }> = {
  model: {
    label: "Model",
    help: "Leave empty to use the AI connector's default model.",
  },
  triage_model: {
    label: "Triage model",
    help: "A small, cheap model is enough. Empty uses the connector default.",
  },
  advanced_model: {
    label: "Deep review model",
    help: "Used only for flagged files. Empty uses the connector default.",
  },
  max_tokens: {
    label: "Max reply tokens",
    help: "Upper bound on the model's reply for each call.",
  },
  triage_max_tokens: {
    label: "Triage reply tokens",
    help: "The triage reply is a single word, so keep this small.",
  },
  advanced_max_tokens: {
    label: "Deep review reply tokens",
    help: "Upper bound on the model's reply for each deep review call.",
  },
  temperature: {
    label: "Temperature",
    help: "Lower is more consistent between runs.",
  },
  max_parallel_files: {
    label: "Parallel calls",
    help: "How many model calls run at the same time.",
  },
  max_file_bytes: {
    label: "Max file size (bytes)",
    help: "Larger files are not sent in full.",
  },
  max_context_bytes: {
    label: "Related changes budget (bytes)",
    help: "Cap on the related diffs attached to each file.",
  },
  context_lines: {
    label: "Context lines",
    help: "Lines of code sent above and below each change.",
  },
}

function Meter({ label, value }: { label: string; value: number }) {
  return (
    <span className="flex items-center gap-1.5 text-xs text-muted-foreground">
      {label}
      <span className="flex gap-0.5" role="img" aria-label={`${value} of 3`}>
        {[1, 2, 3].map((step) => (
          <span
            key={step}
            className={`h-1.5 w-4 rounded-full ${step <= value ? "bg-primary" : "bg-muted"}`}
          />
        ))}
      </span>
    </span>
  )
}

function getApiErrorMessage(error: unknown): string {
  if (error && typeof error === "object" && "message" in error) {
    const message = (error as ApiError).message
    if (typeof message === "string") return message
  }
  return "Failed to save review method configuration"
}

export function ReviewMethodsScreen() {
  const configQuery = useReviewMethodConfig()
  const updateMutation = useUpdateReviewMethodConfig()
  const [selectedMethodOverride, setSelectedMethodOverride] =
    useState<ReviewMethod | null>(null)
  const [settingsDraft, setSettingsDraft] = useState<
    Partial<Record<ReviewMethod, ReviewMethodSettings>>
  >({})

  const baseSettings = useMemo(
    () =>
      Object.fromEntries(
        (configQuery.data?.methods ?? []).map((method) => [
          method.method,
          method.settings,
        ])
      ) as Partial<Record<ReviewMethod, ReviewMethodSettings>>,
    [configQuery.data?.methods]
  )
  const selectedMethod =
    selectedMethodOverride ?? configQuery.data?.selected_method ?? "diff_only"
  const mergedSettings = useMemo(
    () => ({ ...baseSettings, ...settingsDraft }),
    [baseSettings, settingsDraft]
  )

  const activeMethod = useMemo(() => {
    return configQuery.data?.methods.find(
      (method) => method.method === selectedMethod
    )
  }, [configQuery.data?.methods, selectedMethod])

  const activeSettings =
    mergedSettings[selectedMethod] ?? activeMethod?.settings ?? {}

  const updateSetting = (key: string, value: string | number | boolean) => {
    updateMutation.reset()
    setSettingsDraft((current) => ({
      ...current,
      [selectedMethod]: {
        ...(current[selectedMethod] ?? activeMethod?.settings ?? {}),
        [key]: value,
      },
    }))
  }

  const save = async () => {
    await updateMutation.mutateAsync({
      selected_method: selectedMethod,
      settings: mergedSettings,
    })
  }

  if (configQuery.isLoading) {
    return (
      <Card>
        <CardContent className="p-6 text-sm text-muted-foreground">
          Loading review method configuration…
        </CardContent>
      </Card>
    )
  }

  if (configQuery.isError) {
    return (
      <Card>
        <CardContent className="p-6 text-sm text-destructive">
          {getApiErrorMessage(configQuery.error)}
        </CardContent>
      </Card>
    )
  }

  const savedMethod = configQuery.data?.selected_method
  const guide = methodGuide[selectedMethod]

  return (
    <div className="stagger grid items-start gap-6 xl:grid-cols-[0.9fr_1.1fr]">
      <div className="space-y-3">
        {configQuery.data?.methods.map((method) => {
          const active = method.method === selectedMethod
          const info = methodGuide[method.method]
          return (
            <button
              key={method.method}
              type="button"
              aria-pressed={active}
              onClick={() => {
                updateMutation.reset()
                setSelectedMethodOverride(method.method)
              }}
              className={`w-full rounded-xl border bg-card p-4 text-left shadow-xs transition-all ${
                active
                  ? "border-primary ring-2 ring-primary/20"
                  : "border-border hover:border-primary/50"
              }`}
            >
              <div className="flex items-center justify-between gap-3">
                <p className="font-display text-lg font-medium tracking-tight">
                  {method.label}
                </p>
                {method.method === savedMethod ? (
                  <Badge>In use</Badge>
                ) : null}
              </div>
              <p className="mt-1 text-sm text-muted-foreground">
                {method.description}
              </p>
              {info ? (
                <div className="mt-3 flex flex-wrap gap-x-5 gap-y-1">
                  <Meter label="Depth" value={info.depth} />
                  <Meter label="Token cost" value={info.cost} />
                </div>
              ) : null}
            </button>
          )
        })}
      </div>

      <Card>
        <CardHeader>
          <CardTitle>{activeMethod?.label ?? "Method"}</CardTitle>
          <CardDescription>{guide?.bestFor}</CardDescription>
        </CardHeader>
        <CardContent className="space-y-6">
          {guide ? (
            <dl className="grid gap-4 rounded-lg bg-muted/60 p-4 sm:grid-cols-2">
              <div>
                <dt className="text-xs font-medium tracking-wide text-muted-foreground uppercase">
                  What the model sees
                </dt>
                <dd className="mt-1">{guide.context}</dd>
              </div>
              <div>
                <dt className="text-xs font-medium tracking-wide text-muted-foreground uppercase">
                  Model calls
                </dt>
                <dd className="mt-1">{guide.calls}</dd>
              </div>
            </dl>
          ) : null}

          <div className="grid gap-x-4 gap-y-5 sm:grid-cols-2">
            {Object.entries(activeSettings).map(([key, value]) => (
              <div key={key} className="space-y-1.5">
                <Label htmlFor={`setting-${key}`}>
                  {settingGuide[key]?.label ?? formatSettingLabel(key)}
                </Label>
                {typeof value === "boolean" ? (
                  <div className="flex h-10 items-center justify-between rounded-md border border-input bg-background px-3">
                    <span className="text-sm text-muted-foreground">
                      {value ? "Enabled" : "Disabled"}
                    </span>
                    <Switch
                      id={`setting-${key}`}
                      checked={value}
                      onCheckedChange={(checked) => updateSetting(key, checked)}
                    />
                  </div>
                ) : (
                  <Input
                    id={`setting-${key}`}
                    type={typeof value === "number" ? "number" : "text"}
                    step={key.includes("temperature") ? "0.1" : "1"}
                    placeholder={
                      key.includes("model") ? "Connector default" : undefined
                    }
                    value={String(value)}
                    onChange={(event) => {
                      const nextValue = event.target.value
                      updateSetting(
                        key,
                        typeof value === "number"
                          ? Number(nextValue)
                          : nextValue
                      )
                    }}
                  />
                )}
                {settingGuide[key] ? (
                  <p className="text-xs text-muted-foreground">
                    {settingGuide[key].help}
                  </p>
                ) : null}
              </div>
            ))}
          </div>

          {updateMutation.isError && (
            <p className="text-sm text-destructive">
              {getApiErrorMessage(updateMutation.error)}
            </p>
          )}

          <div className="flex items-center justify-end gap-3 border-t pt-4">
            {updateMutation.isSuccess && (
              <p className="text-sm text-muted-foreground" role="status">
                Saved
              </p>
            )}
            <Button onClick={save} disabled={updateMutation.isPending}>
              {updateMutation.isPending
                ? "Saving…"
                : selectedMethod === savedMethod
                  ? "Save settings"
                  : `Use ${activeMethod?.label ?? "this method"}`}
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>
  )
}

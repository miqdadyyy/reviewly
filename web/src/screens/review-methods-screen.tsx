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

  return (
    <div className="grid gap-6 xl:grid-cols-[0.9fr_1.1fr]">
      <Card className="overflow-hidden">
        <CardHeader>
          <CardTitle>Review method</CardTitle>
          <CardDescription>
            Choose the strategy Reviewly should use when running AI PR reviews.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="space-y-3">
            {configQuery.data?.methods.map((method) => {
              const active = method.method === selectedMethod
              return (
                <button
                  key={method.method}
                  type="button"
                  disabled={!method.implemented}
                  aria-pressed={active}
                  onClick={() => {
                    updateMutation.reset()
                    setSelectedMethodOverride(method.method)
                  }}
                  className={`w-full rounded-xl border p-4 text-left transition-all disabled:cursor-not-allowed disabled:opacity-60 ${
                    active
                      ? "border-primary bg-primary/5 shadow-sm"
                      : "border-border/80 bg-muted/20 hover:border-primary/40"
                  }`}
                >
                  <div className="flex items-center justify-between gap-3">
                    <p className="font-medium">{method.label}</p>
                    <Badge
                      variant={method.implemented ? "default" : "secondary"}
                    >
                      {method.implemented ? "Ready" : "Planned"}
                    </Badge>
                  </div>
                  <p className="mt-2 text-sm text-muted-foreground">
                    {method.description}
                  </p>
                </button>
              )
            })}
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>{activeMethod?.label ?? "Method"} settings</CardTitle>
          <CardDescription>
            Stored as review method settings and consumed directly by the review
            service implementation.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-5">
          {Object.keys(activeSettings).length === 0 ? (
            <div className="rounded-lg border border-dashed border-border p-5 text-sm text-muted-foreground">
              This method has no runtime settings yet.
            </div>
          ) : (
            Object.entries(activeSettings).map(([key, value]) => (
              <div key={key} className="space-y-1.5">
                <Label htmlFor={`setting-${key}`}>
                  {formatSettingLabel(key)}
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
              </div>
            ))
          )}

          {updateMutation.isError && (
            <p className="text-sm text-destructive">
              {getApiErrorMessage(updateMutation.error)}
            </p>
          )}

          <div className="flex items-center justify-end gap-3 pt-2">
            {updateMutation.isSuccess && (
              <p className="text-sm text-muted-foreground" role="status">
                Saved
              </p>
            )}
            <Button onClick={save} disabled={updateMutation.isPending}>
              {updateMutation.isPending ? "Saving…" : "Save review method"}
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>
  )
}

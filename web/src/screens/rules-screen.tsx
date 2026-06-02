import { ToneBadge } from "@/components/tone-badge"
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
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import { rules } from "@/data/constants"

type RulesScreenProps = {
  onOpenFlow: (flow: "new" | "edit") => void
}

export function RulesScreen({ onOpenFlow }: RulesScreenProps) {
  return (
    <div className="grid gap-6 xl:grid-cols-[1.15fr_0.95fr]">
      <Card>
        <CardHeader>
          <CardTitle>Active rules</CardTitle>
          <CardDescription>
            Repository scope, severity, and effective rule set
          </CardDescription>
        </CardHeader>
        <CardContent>
          <div className="mb-4">
            <ToggleGroup type="single" defaultValue="all" variant="outline">
              <ToggleGroupItem value="all">all repos</ToggleGroupItem>
              <ToggleGroupItem value="api-core">api-core</ToggleGroupItem>
              <ToggleGroupItem value="web-app">web-app</ToggleGroupItem>
              <ToggleGroupItem value="mobile">mobile</ToggleGroupItem>
            </ToggleGroup>
          </div>
          <div className="space-y-3">
            {rules.map((rule) => (
              <div
                key={rule.name}
                className="flex flex-col gap-3 rounded-lg border border-border/80 bg-muted/20 p-4 md:flex-row md:items-center md:justify-between"
              >
                <div>
                  <p className="font-medium">{rule.name}</p>
                  <p className="mt-1 text-sm text-muted-foreground">
                    {rule.description}
                  </p>
                  <p className="mt-1 text-sm text-muted-foreground">
                    {rule.scope}
                  </p>
                </div>
                <div className="flex items-center gap-3">
                  <ToneBadge tone={rule.severity}>{rule.severity}</ToneBadge>
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => onOpenFlow("edit")}
                  >
                    Edit
                  </Button>
                </div>
              </div>
            ))}
          </div>
        </CardContent>
      </Card>

      <div className="grid gap-6">
        <Card>
          <CardHeader>
            <CardTitle>Custom rule creator</CardTitle>
            <CardDescription>
              Plain-language rule authoring
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-3">
              <div className="space-y-1.5">
                <Label htmlFor="rule-desc">Rule description</Label>
                <Input
                  id="rule-desc"
                  defaultValue="Reject any new direct DB call outside the repository layer"
                />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="rule-severity">Severity</Label>
                <Input id="rule-severity" defaultValue="blocking" />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="rule-scope">Scope</Label>
                <Input id="rule-scope" defaultValue="all repos" />
              </div>
              <div className="pt-2">
                <Button onClick={() => onOpenFlow("new")}>Save rule</Button>
              </div>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Per-repo overrides</CardTitle>
            <CardDescription>
              Severity overrides on specific repositories
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-3 text-sm text-muted-foreground">
              <p>api-core → Performance escalated to blocking</p>
              <p>mobile → Docs downgraded to nit</p>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}

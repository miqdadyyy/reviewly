import { Grip } from "lucide-react"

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
import { aiConnectors } from "@/data/constants"

export function AiConnectorsScreen() {
  return (
    <div className="grid gap-6 xl:grid-cols-[1fr_0.95fr]">
      <Card>
        <CardHeader>
          <CardTitle>Connector cards</CardTitle>
          <CardDescription>
            Active models, custom endpoints, and local proxies
          </CardDescription>
        </CardHeader>
        <CardContent>
          <div className="space-y-3">
            {aiConnectors.map((connector) => (
              <div
                key={connector.name}
                className="rounded-lg border border-border/80 bg-muted/20 p-4"
              >
                <div className="flex items-center justify-between gap-3">
                  <div>
                    <p className="font-medium">{connector.name}</p>
                    <p className="text-sm text-muted-foreground">
                      {connector.detail}
                    </p>
                  </div>
                  <ToneBadge tone={connector.status}>
                    {connector.status}
                  </ToneBadge>
                </div>
                <div className="mt-4 flex gap-2">
                  <Button size="sm" variant="outline">
                    Test
                  </Button>
                  <Button size="sm" variant="ghost">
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
            <CardTitle>Add AI connector</CardTitle>
            <CardDescription>
              BYO key, custom base URL, or local proxy
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-3">
              <div className="space-y-1.5">
                <Label htmlFor="connector-type">Connector type</Label>
                <Input id="connector-type" placeholder="e.g. Anthropic, OpenAI, Custom" />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="base-url">Base URL</Label>
                <Input id="base-url" placeholder="https://api.example.com/v1" />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="api-key">API key</Label>
                <Input id="api-key" type="password" placeholder="sk-..." />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="model-id">Model ID</Label>
                <Input id="model-id" placeholder="e.g. claude-3.7-sonnet" />
              </div>
              <div className="flex gap-3 pt-2">
                <Button variant="outline">Test connection</Button>
                <Button>Save connector</Button>
              </div>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Routing & fallback</CardTitle>
            <CardDescription>
              Drag to reorder provider priority and set a budget cap
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-3">
              {aiConnectors.map((connector, index) => (
                <div
                  key={connector.name}
                  className="flex items-center justify-between rounded-lg border border-border/80 bg-muted/20 p-4"
                >
                  <span>
                    {index + 1}. {connector.name}
                  </span>
                  <Grip className="size-4 text-muted-foreground" />
                </div>
              ))}
            </div>
            <div className="mt-4 rounded-lg border border-border/80 bg-muted/20 p-4 text-sm text-muted-foreground">
              Monthly cost cap:{" "}
              <span className="font-medium text-foreground">$600</span>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}

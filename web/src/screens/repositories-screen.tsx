import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { repoRows } from "@/data/constants"

type RepositoriesScreenProps = {
  onOpenFlow: (flow: "connect" | "manage" | "add" | "edit") => void
}

export function RepositoriesScreen({ onOpenFlow }: RepositoriesScreenProps) {
  return (
    <div className="space-y-6">
      <div className="grid gap-4 md:grid-cols-3">
        {(
          [
            { name: "GitHub", status: "Connected", action: "manage" as const },
            { name: "GitLab", status: "Connected", action: "manage" as const },
            {
              name: "Bitbucket",
              status: "Not connected",
              action: "connect" as const,
            },
          ] as const
        ).map((provider) => (
          <Card key={provider.name} size="sm">
            <CardHeader>
              <CardTitle>{provider.name}</CardTitle>
              <CardDescription>{provider.status}</CardDescription>
            </CardHeader>
            <CardContent>
              <Button
                variant="outline"
                size="sm"
                onClick={() => onOpenFlow(provider.action)}
              >
                {provider.status === "Not connected" ? "Connect" : "Manage"}
              </Button>
            </CardContent>
          </Card>
        ))}
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Connected repositories</CardTitle>
          <CardDescription>
            Provider, auto-review, trigger, default model
          </CardDescription>
        </CardHeader>
        <CardContent>
          <div className="space-y-3">
            {repoRows.map((row) => (
              <div
                key={row.repo}
                className="grid gap-3 rounded-lg border border-border/80 bg-muted/20 p-4 md:grid-cols-[1.2fr_0.9fr_0.7fr_0.9fr_0.9fr_auto] md:items-center"
              >
                <span className="font-medium">{row.repo}</span>
                <span>{row.provider}</span>
                <span>{row.autoReview}</span>
                <span>{row.trigger}</span>
                <span className="text-muted-foreground">{row.model}</span>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => onOpenFlow("edit")}
                >
                  Edit
                </Button>
              </div>
            ))}
          </div>
          <div className="mt-4">
            <Button onClick={() => onOpenFlow("add")}>Add repository</Button>
          </div>
        </CardContent>
      </Card>
    </div>
  )
}

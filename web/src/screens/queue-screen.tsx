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
import { queueRows } from "@/data/constants"

type QueueScreenProps = {
  onOpenDetail: () => void
}

export function QueueScreen({ onOpenDetail }: QueueScreenProps) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>Open pull requests</CardTitle>
        <CardDescription>
          Search, filter, and open active reviews
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="flex flex-wrap gap-3">
          <Input placeholder="Search PRs..." className="w-48" />
          <Select>
            <SelectTrigger className="w-32">
              <SelectValue placeholder="Provider" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="github">GitHub</SelectItem>
              <SelectItem value="gitlab">GitLab</SelectItem>
              <SelectItem value="bitbucket">Bitbucket</SelectItem>
            </SelectContent>
          </Select>
          <Select>
            <SelectTrigger className="w-28">
              <SelectValue placeholder="Status" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="open">Open</SelectItem>
              <SelectItem value="merged">Merged</SelectItem>
              <SelectItem value="closed">Closed</SelectItem>
            </SelectContent>
          </Select>
          <Select>
            <SelectTrigger className="w-28">
              <SelectValue placeholder="Ticket" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="linked">Linked</SelectItem>
              <SelectItem value="unlinked">Unlinked</SelectItem>
            </SelectContent>
          </Select>
          <Select>
            <SelectTrigger className="w-36">
              <SelectValue placeholder="Sort: Updated" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="updated">Updated</SelectItem>
              <SelectItem value="created">Created</SelectItem>
              <SelectItem value="title">Title</SelectItem>
            </SelectContent>
          </Select>
        </div>

        <ToggleGroup type="single" defaultValue="all" variant="outline">
          <ToggleGroupItem value="all">all repos · 12</ToggleGroupItem>
          <ToggleGroupItem value="api-core">api-core · 4</ToggleGroupItem>
          <ToggleGroupItem value="web-app">web-app · 5</ToggleGroupItem>
          <ToggleGroupItem value="mobile">mobile · 2</ToggleGroupItem>
          <ToggleGroupItem value="infra">infra · 1</ToggleGroupItem>
        </ToggleGroup>

        <div className="overflow-hidden rounded-xl border border-border/80">
          <Table>
            <TableHeader>
              <TableRow className="bg-muted/40">
                <TableHead>PR</TableHead>
                <TableHead>Repo</TableHead>
                <TableHead>Author</TableHead>
                <TableHead>AI</TableHead>
                <TableHead>Ticket</TableHead>
                <TableHead>Reqs</TableHead>
                <TableHead>Updated</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {queueRows.map((row) => (
                <TableRow
                  key={row.number}
                  className="cursor-pointer"
                  onClick={onOpenDetail}
                >
                  <TableCell>
                    <p className="font-medium">
                      {row.number} · {row.title}
                    </p>
                    <p className="mt-1 text-muted-foreground">Open</p>
                  </TableCell>
                  <TableCell>
                    <p>{row.repo}</p>
                    <p className="text-muted-foreground">{row.provider}</p>
                  </TableCell>
                  <TableCell>
                    <Avatar size="sm">
                      <AvatarFallback>{row.author}</AvatarFallback>
                    </Avatar>
                  </TableCell>
                  <TableCell>
                    <ToneBadge tone={row.ai}>{row.ai}</ToneBadge>
                  </TableCell>
                  <TableCell>{row.ticket}</TableCell>
                  <TableCell>
                    <ToneBadge
                      tone={
                        row.reqs === "linked"
                          ? "passed"
                          : row.reqs === "2 / 3 met"
                            ? "warning"
                            : "blocking"
                      }
                    >
                      {row.reqs}
                    </ToneBadge>
                  </TableCell>
                  <TableCell>
                    <div className="flex items-center justify-between gap-2">
                      <span className="text-muted-foreground">
                        {row.updated}
                      </span>
                      <Button size="sm" variant="outline">
                        Open
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      </CardContent>
    </Card>
  )
}

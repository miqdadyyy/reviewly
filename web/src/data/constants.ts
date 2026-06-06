import {
  Activity,
  Bot,
  FolderGit2,
  GitPullRequest,
  Link2,
  ShieldCheck,
  SlidersHorizontal,
  TableProperties,
} from "lucide-react"

import type { NavItem } from "./types"

export const navGroups: Array<{ title: string; items: NavItem[] }> = [
  {
    title: "Workspace",
    items: [
      { screen: "overview", path: "/", label: "Overview", icon: Activity },
      {
        screen: "review",
        path: "/review",
        label: "Reviews",
        icon: TableProperties,
      },
      {
        screen: "detail",
        path: "/queue/:review_id",
        label: "PR Review",
        icon: GitPullRequest,
        hidden: true,
      },
    ],
  },
  {
    title: "Connections",
    items: [
      {
        screen: "repos",
        path: "/git",
        label: "Repositories",
        icon: FolderGit2,
      },
      { screen: "ai", path: "/ai", label: "AI Connectors", icon: Bot },
      { screen: "pm", path: "/pm", label: "Project Mgmt", icon: Link2 },
    ],
  },
  {
    title: "Config",
    items: [
      {
        screen: "rules",
        path: "/rules",
        label: "Review Rules",
        icon: ShieldCheck,
      },
      {
        screen: "methods",
        path: "/methods",
        label: "Review Methods",
        icon: SlidersHorizontal,
      },
    ],
  },
]

export const overviewStatsA = [
  { label: "Open reviews", value: "12" },
  { label: "Avg AI review", value: "48s" },
  { label: "Issues found / wk", value: "37" },
  { label: "Ticket match", value: "82%" },
]

export const activityFeed = [
  {
    pr: "#478",
    provider: "GH",
    repo: "api-core",
    ai: "warning",
    ticket: "AC mismatch",
  },
  {
    pr: "#482",
    provider: "GH",
    repo: "web-app",
    ai: "passed",
    ticket: "Ready to merge",
  },
  {
    pr: "#514",
    provider: "GL",
    repo: "mobile",
    ai: "blocking",
    ticket: "Missing logout coverage",
  },
]

export const queueRows = [
  {
    number: "#478",
    title: "refactor: auth session store",
    repo: "api-core",
    provider: "GH",
    author: "AB",
    ai: "warning",
    ticket: "JIRA-2208",
    reqs: "2 / 3 met",
    updated: "4m ago",
  },
  {
    number: "#482",
    title: "fix: preserve comment state on rerun",
    repo: "web-app",
    provider: "GH",
    author: "MN",
    ai: "queued",
    ticket: "REV-120",
    reqs: "linked",
    updated: "12m ago",
  },
  {
    number: "#514",
    title: "feat: clickup field mapping presets",
    repo: "mobile",
    provider: "GL",
    author: "JD",
    ai: "blocking",
    ticket: "CL-88",
    reqs: "not ready",
    updated: "18m ago",
  },
]

export const fileTree = [
  { name: "auth/store.ts", issues: 1, active: true },
  { name: "session/session-service.ts", issues: 2 },
  { name: "hooks/use-session.ts", issues: 0 },
  { name: "tests/logout.spec.ts", issues: 1 },
]

export const rules = [
  {
    name: "Security",
    description: "Block risky auth/session/data handling changes.",
    scope: "All repos",
    severity: "blocking",
  },
  {
    name: "Tests",
    description: "Warn if changed flows ship without coverage.",
    scope: "api-core, web-app",
    severity: "warning",
  },
  {
    name: "Performance",
    description: "Catch obviously expensive queries and loops.",
    scope: "api-core",
    severity: "warning",
  },
  {
    name: "Ticket scope",
    description: "Block PRs that drift from linked acceptance criteria.",
    scope: "All repos",
    severity: "blocking",
  },
]

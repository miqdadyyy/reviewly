import {
  Activity,
  Bot,
  FolderGit2,
  GitPullRequest,
  Link2,
  ShieldCheck,
  TableProperties,
} from "lucide-react"

import type { NavItem } from "./types"

export const navGroups: Array<{ title: string; items: NavItem[] }> = [
  {
    title: "Workspace",
    items: [
      { screen: "overview", label: "Overview", icon: Activity },
      { screen: "queue", label: "Review Queue", icon: TableProperties },
      { screen: "detail", label: "PR Review", icon: GitPullRequest },
    ],
  },
  {
    title: "Connections",
    items: [
      { screen: "repos", label: "Repositories", icon: FolderGit2 },
      { screen: "ai", label: "AI Connectors", icon: Bot },
      { screen: "pm", label: "Project Mgmt", icon: Link2 },
    ],
  },
  {
    title: "Config",
    items: [{ screen: "rules", label: "Review Rules", icon: ShieldCheck }],
  },
]

export const overviewStatsA = [
  { label: "Open reviews", value: "12" },
  { label: "Avg AI review", value: "48s" },
  { label: "Issues found / wk", value: "37" },
  { label: "Ticket match", value: "82%" },
]

export const activityFeed = [
  { pr: "#478", provider: "GH", repo: "api-core", ai: "warning", ticket: "AC mismatch" },
  { pr: "#482", provider: "GH", repo: "web-app", ai: "passed", ticket: "Ready to merge" },
  { pr: "#514", provider: "GL", repo: "mobile", ai: "blocking", ticket: "Missing logout coverage" },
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

export const repoRows = [
  { repo: "api-core", provider: "GitHub", autoReview: "On", trigger: "PR open", model: "Anthropic" },
  { repo: "web-app", provider: "GitHub", autoReview: "On", trigger: "+ each push", model: "Custom endpoint" },
  { repo: "mobile", provider: "GitLab", autoReview: "Off", trigger: "Manual", model: "Local proxy" },
]

export const aiConnectors = [
  { name: "Anthropic", detail: "BYO key · claude-3.7-sonnet", status: "active" },
  { name: "Custom endpoint", detail: "review-proxy.internal/v1", status: "fallback" },
  { name: "Local proxy", detail: "Ollama · codellama", status: "idle" },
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

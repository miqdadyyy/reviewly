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
      {
        screen: "pm",
        path: "/pm",
        label: "Project Mgmt",
        icon: Link2,
        hidden: true,
      },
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

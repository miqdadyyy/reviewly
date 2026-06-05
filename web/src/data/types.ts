import type { LucideIcon } from "lucide-react"

export type Screen =
  | "overview"
  | "queue"
  | "detail"
  | "repos"
  | "ai"
  | "pm"
  | "rules"
  | "methods"

export type NavItem = {
  screen: Screen
  path: string
  label: string
  icon: LucideIcon
}

export type HeaderAction = {
  label: string
  variant?: "default" | "outline" | "ghost"
  onClick?: () => void
}

export type HeaderMeta = {
  crumb: [string, string]
  title: string
  subtitle: string
  actions?: HeaderAction[]
}

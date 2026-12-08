import type { LucideIcon } from "lucide-react"

export type Screen =
  | "overview"
  | "review"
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
  hidden?: boolean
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
  backTo?: string
  actions?: HeaderAction[]
}

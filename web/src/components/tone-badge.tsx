import type { ComponentProps } from "react"

import { Badge } from "@/components/ui/badge"
import { cn } from "@/lib/utils"

type ToneBadgeProps = Omit<ComponentProps<typeof Badge>, "variant"> & {
  tone?: string
}

function toneToProps(tone: string): {
  variant: ComponentProps<typeof Badge>["variant"]
  className?: string
} {
  switch (tone.toLowerCase()) {
    case "passed":
    case "active":
    case "linked":
      return {
        variant: "outline",
        className:
          "border-green-500/20 bg-green-500/10 text-green-700 dark:text-green-300",
      }
    case "warning":
    case "fallback":
      return {
        variant: "outline",
        className:
          "border-amber-500/20 bg-amber-500/10 text-amber-700 dark:text-amber-300",
      }
    case "blocking":
    case "not ready":
      return { variant: "destructive" }
    case "queued":
    case "idle":
      return {
        variant: "outline",
        className:
          "border-blue-500/20 bg-blue-500/10 text-blue-700 dark:text-blue-300",
      }
    default:
      return { variant: "secondary" }
  }
}

export function ToneBadge({
  tone = "default",
  className,
  ...props
}: ToneBadgeProps) {
  const { variant, className: toneClassName } = toneToProps(tone)
  return (
    <Badge
      variant={variant}
      className={cn(toneClassName, className)}
      {...props}
    />
  )
}

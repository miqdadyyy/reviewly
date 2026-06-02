import { cn } from "@/lib/utils"

type DiffLineProps = {
  tone: "neutral" | "add" | "remove"
  code: string
}

export function DiffLine({ tone, code }: DiffLineProps) {
  const toneClass =
    tone === "add"
      ? "bg-green-500/10 text-green-700 dark:text-green-300"
      : tone === "remove"
        ? "bg-red-500/10 text-red-700 dark:text-red-300"
        : "bg-muted/40 text-foreground"

  return <div className={cn("rounded-md px-3 py-2", toneClass)}>{code}</div>
}

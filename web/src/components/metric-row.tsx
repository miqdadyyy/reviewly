type MetricItem = {
  label: string
  value: string
}

type MetricRowProps = {
  items: MetricItem[]
}

export function MetricRow({ items }: MetricRowProps) {
  return (
    <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
      {items.map((item) => (
        <div
          key={item.label}
          className="rounded-xl border bg-card px-6 py-6 shadow-xs ring-1 ring-foreground/10"
        >
          <p className="text-sm text-muted-foreground">{item.label}</p>
          <p className="mt-3 text-2xl font-semibold tracking-tight">{item.value}</p>
        </div>
      ))}
    </div>
  )
}

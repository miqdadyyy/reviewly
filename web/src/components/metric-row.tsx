type MetricItem = {
  label: string
  value: string
  hint: string
}

export function MetricRow({ items }: { items: MetricItem[] }) {
  return (
    <dl className="grid divide-border overflow-hidden rounded-xl bg-card shadow-xs ring-1 ring-foreground/10 max-xl:gap-px max-xl:bg-border sm:grid-cols-2 xl:grid-cols-4 xl:divide-x">
      {items.map((item) => (
        <div key={item.label} className="bg-card px-5 py-5">
          <dt className="text-xs font-medium tracking-wide text-muted-foreground uppercase">
            {item.label}
          </dt>
          <dd className="mt-2 font-display text-4xl leading-none font-semibold tracking-tight tabular-nums">
            {item.value}
          </dd>
          <dd className="mt-2 text-xs text-muted-foreground">{item.hint}</dd>
        </div>
      ))}
    </dl>
  )
}

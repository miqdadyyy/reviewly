type BarChartProps = {
  values: number[]
}

export function BarChart({ values }: BarChartProps) {
  return (
    <div className="flex h-48 items-end gap-3">
      {values.map((value, index) => (
        <div
          key={`${value}-${index}`}
          className="flex flex-1 flex-col items-center gap-2"
        >
          <div
            className="w-full rounded-t-2xl bg-primary/80"
            style={{ height: `${value * 12}px` }}
          />
          <span className="text-xs text-muted-foreground">W{index + 1}</span>
        </div>
      ))}
    </div>
  )
}

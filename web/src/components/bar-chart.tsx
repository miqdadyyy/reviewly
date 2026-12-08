const weekday = new Intl.DateTimeFormat(undefined, { weekday: "short" })

// values holds one count per day, oldest first, ending today.
export function BarChart({ values }: { values: number[] }) {
  const max = Math.max(...values, 1)
  const today = new Date()

  return (
    <div className="flex h-44 items-end gap-2">
      {values.map((value, index) => {
        const day = new Date(today)
        day.setDate(today.getDate() - (values.length - 1 - index))
        const isToday = index === values.length - 1
        return (
          <div
            key={index}
            className="flex h-full flex-1 flex-col items-center gap-1.5"
          >
            <div className="flex w-full flex-1 flex-col items-center justify-end gap-1">
              <span className="text-xs text-muted-foreground tabular-nums">
                {value > 0 ? value : ""}
              </span>
              <div
                title={`${value} review${value === 1 ? "" : "s"}`}
                className={`w-full rounded-t-md ${
                  value === 0
                    ? "bg-muted"
                    : isToday
                      ? "bg-primary"
                      : "bg-secondary/80"
                }`}
                style={{ height: `${Math.max((value / max) * 85, 2)}%` }}
              />
            </div>
            <span
              className={`text-xs ${isToday ? "font-medium text-foreground" : "text-muted-foreground"}`}
            >
              {isToday ? "Today" : weekday.format(day)}
            </span>
          </div>
        )
      })}
    </div>
  )
}

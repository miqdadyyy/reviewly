import { useQuery } from "@tanstack/react-query"
import { apiGet } from "@/lib/api"
import type { GetOverviewResponse } from "@/lib/types"

export function useOverview() {
  return useQuery({
    queryKey: ["overview"],
    queryFn: () => apiGet<GetOverviewResponse>("/overview/"),
  })
}

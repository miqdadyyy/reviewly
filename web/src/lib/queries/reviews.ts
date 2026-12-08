import { useQuery } from "@tanstack/react-query"
import { apiGet } from "@/lib/api"
import type {
  GetReviewDetailResponse,
  GetReviewListResponse,
  ReviewDetail,
  ReviewListItem,
} from "@/lib/types"

const RUNNING_STATUSES = ["queued", "analyzing", "posting"]
const RUNNING_POLL_MS = 5000

export function useReviews() {
  return useQuery({
    queryKey: ["reviews"],
    queryFn: async (): Promise<ReviewListItem[]> => {
      const resp = await apiGet<GetReviewListResponse>("/reviews/")
      return resp.items ?? []
    },
    // Poll only while something is in flight so statuses update without a reload.
    refetchInterval: (query) =>
      query.state.data?.some((r) => RUNNING_STATUSES.includes(r.status))
        ? RUNNING_POLL_MS
        : false,
  })
}

export function useReviewDetail(id: number | null) {
  return useQuery({
    queryKey: ["reviews", id],
    enabled: id !== null,
    queryFn: async (): Promise<ReviewDetail> => {
      const resp = await apiGet<GetReviewDetailResponse>(`/reviews/${id}`)
      return resp.review
    },
    refetchInterval: (query) =>
      query.state.data && RUNNING_STATUSES.includes(query.state.data.status)
        ? RUNNING_POLL_MS
        : false,
  })
}

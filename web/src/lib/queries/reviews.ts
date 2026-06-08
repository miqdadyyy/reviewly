import { useQuery } from "@tanstack/react-query"
import { apiGet } from "@/lib/api"
import type {
  GetReviewDetailResponse,
  GetReviewListResponse,
  ReviewDetail,
  ReviewListItem,
} from "@/lib/types"

export function useReviews() {
  return useQuery({
    queryKey: ["reviews"],
    queryFn: async (): Promise<ReviewListItem[]> => {
      const resp = await apiGet<GetReviewListResponse>("/reviews/")
      return resp.items ?? []
    },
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
  })
}

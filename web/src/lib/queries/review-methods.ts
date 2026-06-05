import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { apiGet, apiPut } from "@/lib/api"
import type {
  ReviewMethodConfigResponse,
  UpdateReviewMethodConfigRequest,
} from "@/lib/types"

const REVIEW_METHOD_CONFIG_KEY = ["review-method-config"]

export function useReviewMethodConfig() {
  return useQuery({
    queryKey: REVIEW_METHOD_CONFIG_KEY,
    queryFn: () =>
      apiGet<ReviewMethodConfigResponse>("/setting/review-method"),
  })
}

export function useUpdateReviewMethodConfig() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (body: UpdateReviewMethodConfigRequest) =>
      apiPut<ReviewMethodConfigResponse>("/setting/review-method", body),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: REVIEW_METHOD_CONFIG_KEY })
    },
  })
}

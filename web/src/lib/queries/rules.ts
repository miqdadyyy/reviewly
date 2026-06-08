import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"

import { apiGet, apiPut } from "@/lib/api"
import type {
  GetRepositoryRuleResponse,
  UpsertRepositoryRuleRequest,
  UpsertRepositoryRuleResponse,
} from "@/lib/types"

export function useRepositoryRule(repositoryId: number | null) {
  return useQuery({
    queryKey: ["repository-rule", repositoryId],
    enabled: repositoryId !== null && repositoryId > 0,
    queryFn: async (): Promise<GetRepositoryRuleResponse> => {
      const resp = await apiGet<GetRepositoryRuleResponse>(
        `/rules/?repository_id=${repositoryId}`,
      )
      return { rule: resp.rule ?? null }
    },
  })
}

export function useUpsertRepositoryRule() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (body: UpsertRepositoryRuleRequest) =>
      apiPut<UpsertRepositoryRuleResponse>("/rules/", body),
    onSuccess: (_data, variables) => {
      void queryClient.invalidateQueries({
        queryKey: ["repository-rule", variables.repository_id],
      })
    },
  })
}

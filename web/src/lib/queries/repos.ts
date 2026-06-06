import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { apiDelete, apiGet, apiPost, apiPut } from "@/lib/api"
import type {
  ConnectResponse,
  GithubAppInstallURLResponse,
  GithubAppManifestRequest,
  GithubAppManifestResponse,
  ListGitRepositoriesResponse,
  RegisterProviderRequest,
  RegisterProviderResponse,
  Repo,
  RepoAIConnector,
  UpdateRepoAIConnectorRequest,
} from "@/lib/types"

export interface ReposQueryData {
  repositories: Repo[]
  defaultAIConnector: RepoAIConnector | null
}

export function useRepos() {
  return useQuery({
    queryKey: ["repos"],
    queryFn: async (): Promise<ReposQueryData> => {
      const resp = await apiGet<ListGitRepositoriesResponse>("/git/")
      return {
        repositories: resp.repositories ?? [],
        defaultAIConnector: resp.default_ai_connector ?? null,
      }
    },
  })
}

export function useRegisterProvider() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (body: RegisterProviderRequest) =>
      apiPost<RegisterProviderResponse>("/git/providers", body),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["repos"] })
    },
  })
}

export function useConnectProvider() {
  return useMutation({
    mutationFn: (providerId: number) =>
      apiPost<ConnectResponse>(`/git/connect/${providerId}`),
  })
}

export function useDisconnectRepo() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => apiDelete(`/git/${id}`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["repos"] })
    },
  })
}

export function useUpdateRepoStatus() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, status }: { id: number; status: number }) =>
      apiPut(`/git/${id}/status`, { status }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["repos"] })
    },
  })
}

export function useUpdateRepoAIConnector() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({
      id,
      body,
    }: {
      id: number
      body: UpdateRepoAIConnectorRequest
    }) => apiPut(`/git/${id}/ai-connector`, body),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["repos"] })
    },
  })
}

export function useGithubAppManifest() {
  return useMutation({
    mutationFn: (body: GithubAppManifestRequest) =>
      apiPost<GithubAppManifestResponse>("/git/github-app/manifest", body),
  })
}

export function useGithubAppInstallURL() {
  return useMutation({
    mutationFn: (providerId: number) =>
      apiGet<GithubAppInstallURLResponse>(
        `/git/github-app/install-url/${providerId}`
      ),
  })
}

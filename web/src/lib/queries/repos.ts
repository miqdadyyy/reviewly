import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { apiDelete, apiGet, apiPost, apiPut } from "@/lib/api"
import type {
  ConnectResponse,
  GithubAppInstallURLResponse,
  GithubAppManifestRequest,
  GithubAppManifestResponse,
  RegisterProviderRequest,
  RegisterProviderResponse,
  Repo,
} from "@/lib/types"

export function useRepos() {
  return useQuery({
    queryKey: ["repos"],
    queryFn: () => apiGet<Repo[]>("/repos"),
  })
}

export function useRegisterProvider() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (body: RegisterProviderRequest) =>
      apiPost<RegisterProviderResponse>("/repos/providers", body),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["repos"] })
    },
  })
}

export function useConnectProvider() {
  return useMutation({
    mutationFn: (providerId: number) =>
      apiPost<ConnectResponse>(`/repos/connect/${providerId}`),
  })
}

export function useDisconnectRepo() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => apiDelete(`/repos/${id}`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["repos"] })
    },
  })
}

export function useUpdateRepoStatus() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, status }: { id: number; status: number }) =>
      apiPut(`/repos/${id}/status`, { status }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["repos"] })
    },
  })
}

export function useGithubAppManifest() {
  return useMutation({
    mutationFn: (body: GithubAppManifestRequest) =>
      apiPost<GithubAppManifestResponse>("/repos/github-app/manifest", body),
  })
}

export function useGithubAppInstallURL() {
  return useMutation({
    mutationFn: (providerId: number) =>
      apiGet<GithubAppInstallURLResponse>(
        `/repos/github-app/install-url/${providerId}`
      ),
  })
}

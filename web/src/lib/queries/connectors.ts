import {
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query"
import { apiDelete, apiGet, apiPost, apiPut } from "@/lib/api"
import type {
  Connector,
  ConnectorDetailResponse,
  CreateConnectorRequest,
  CreateConnectorResponse,
  ListConnectorsResponse,
  TestConnectorRequest,
  TestConnectorResponse,
  UpdateConnectorRequest,
} from "@/lib/types"

export function useConnectors() {
  return useQuery({
    queryKey: ["connectors"],
    queryFn: async (): Promise<Connector[]> => {
      const resp = await apiGet<ListConnectorsResponse>("/llm-provider/")
      return resp.items ?? []
    },
  })
}

export function useConnector(id: number) {
  return useQuery({
    queryKey: ["connectors", id],
    queryFn: async (): Promise<Connector> => {
      const resp = await apiGet<ConnectorDetailResponse>(`/llm-provider/${id}`)
      return resp.provider
    },
    enabled: id > 0,
  })
}

export function useCreateConnector() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (body: CreateConnectorRequest) =>
      apiPost<CreateConnectorResponse>("/llm-provider/", body),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["connectors"] })
    },
  })
}

export function useUpdateConnector() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async (vars: {
      id: number
      body: UpdateConnectorRequest
    }): Promise<Connector> => {
      const resp = await apiPut<ConnectorDetailResponse>(
        `/llm-provider/${vars.id}`,
        vars.body
      )
      return resp.provider
    },
    onSuccess: (_data, vars) => {
      void queryClient.invalidateQueries({ queryKey: ["connectors"] })
      void queryClient.invalidateQueries({
        queryKey: ["connectors", vars.id],
      })
    },
  })
}

export function useDeleteConnector() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => apiDelete(`/llm-provider/${id}`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["connectors"] })
    },
  })
}

export function useTestConnector() {
  return useMutation({
    mutationFn: (body: TestConnectorRequest) =>
      apiPost<TestConnectorResponse>("/llm-provider/test", body),
  })
}

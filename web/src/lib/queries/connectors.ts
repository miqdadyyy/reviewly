import {
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query"
import { apiDelete, apiGet, apiPost, apiPut } from "@/lib/api"
import type {
  Connector,
  CreateConnectorRequest,
  CreateConnectorResponse,
  TestConnectorRequest,
  TestConnectorResponse,
  UpdateConnectorRequest,
} from "@/lib/types"

export function useConnectors() {
  return useQuery({
    queryKey: ["connectors"],
    queryFn: () => apiGet<Connector[]>("/connectors/"),
  })
}

export function useConnector(id: number) {
  return useQuery({
    queryKey: ["connectors", id],
    queryFn: () => apiGet<Connector>(`/connectors/${id}`),
    enabled: id > 0,
  })
}

export function useCreateConnector() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (body: CreateConnectorRequest) =>
      apiPost<CreateConnectorResponse>("/connectors/", body),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["connectors"] })
    },
  })
}

export function useUpdateConnector() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (vars: { id: number; body: UpdateConnectorRequest }) =>
      apiPut<Connector>(`/connectors/${vars.id}`, vars.body),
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
    mutationFn: (id: number) => apiDelete(`/connectors/${id}`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["connectors"] })
    },
  })
}

export function useTestConnector() {
  return useMutation({
    mutationFn: (body: TestConnectorRequest) =>
      apiPost<TestConnectorResponse>("/connectors/test", body),
  })
}

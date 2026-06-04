export type VcsProviderType = "github" | "gitlab" | "bitbucket"

export type AiProviderType = "openai" | "anthropic" | "custom"

export interface RegisterProviderRequest {
  provider_type: VcsProviderType
  name?: string
  client_id: string
  client_secret: string
  redirect_url: string
  scopes?: string[]
  base_url?: string
}

export interface RegisterProviderResponse {
  provider_id: number
  provider_type: string
  name: string
}

export interface ConnectResponse {
  authorize_url: string
  state: string
}

export interface GithubAppManifestRequest {
  organization: boolean
  organization_name?: string
}

export interface GithubAppManifestResponse {
  action_url: string
  manifest: string
  state: string
}

export interface GithubAppInstallURLResponse {
  install_url: string
}

export interface Repo {
  id: number
  provider_id: number
  provider_type: string
  provider_name: string
  external_id: string
  name: string
  full_name: string
  owner: string
  default_branch: string
  language: string
  private: boolean
  status: number
  html_url: string
  last_synced_at: string | null
}

export interface CreateConnectorRequest {
  provider_type: AiProviderType
  name?: string
  api_key: string
  model: string
  base_url?: string
}

export interface UpdateConnectorRequest {
  name?: string
  api_key?: string
  model?: string
  base_url?: string
}

export interface Connector {
  id: number
  provider_type: string
  name: string
  model: string
  base_url: string
  api_key: string
  created_at: string | null
  updated_at: string | null
}

export interface CreateConnectorResponse {
  id: number
  provider_type: string
  name: string
  model: string
}

export interface TestConnectorRequest {
  provider_type: AiProviderType
  api_key: string
  base_url?: string
}

export interface TestConnectorResponse {
  models: string[]
}

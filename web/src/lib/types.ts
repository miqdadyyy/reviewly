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
  installation_url: string
}

export interface ListGitRepositoriesResponse {
  repositories: Repo[]
  default_ai_connector: RepoAIConnector | null
}

export interface RepoAIConnector {
  id: number
  provider_type: string
  name: string
}

export interface Repo {
  id: number
  provider_id: number
  provider_type: string
  provider_name: string
  ai_connector_id: number | null
  ai_connector_name: string | null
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

export interface UpdateRepoAIConnectorRequest {
  ai_connector_id: number | null
}

export interface CreateConnectorRequest {
  provider_type: AiProviderType
  name?: string
  api_key: string
  model: string
  base_url?: string
  is_default?: boolean
}

export interface UpdateConnectorRequest {
  name?: string
  api_key?: string
  model?: string
  base_url?: string
  is_default?: boolean
}

export interface Connector {
  id: number
  provider_type: string
  name: string
  model: string
  base_url: string
  api_key: string
  is_default: boolean
  created_at: string | null
  updated_at: string | null
}

export interface CreateConnectorResponse {
  id: number
  provider_type: string
  name: string
  model: string
}

export interface ListConnectorsResponse {
  items: Connector[]
  total: number
}

export interface ConnectorDetailResponse {
  provider: Connector
}

export interface TestConnectorRequest {
  provider_type: AiProviderType
  api_key: string
  base_url?: string
}

export interface TestConnectorResponse {
  models: string[]
}

export type ReviewMethod =
  | "file_by_file"
  | "diff_only"
  | "dependency_aware"
  | "two_pass"
  | "semantic_chunk"

export type ReviewIssueLevel = "low" | "medium" | "high" | "critical"

export type ReviewBlockThreshold = ReviewIssueLevel | "none"

export type ReviewMethodSettings = Record<string, string | number | boolean>

export interface ReviewMethodConfigItem {
  method: ReviewMethod
  label: string
  description: string
  implemented: boolean
  settings: ReviewMethodSettings
}

export interface ReviewMethodConfigResponse {
  selected_method: ReviewMethod
  methods: ReviewMethodConfigItem[]
}

export interface UpdateReviewMethodConfigRequest {
  selected_method: ReviewMethod
  settings: Partial<Record<ReviewMethod, ReviewMethodSettings>>
}

export interface ReviewRepositoryInfo {
  id: number
  provider_id: number
  provider_type: string
  provider_name: string
  name: string
  full_name: string
  owner: string
  html_url: string
}

export interface ReviewLLMProviderInfo {
  id: number
  type: string
  name: string
  model: string
}

export interface ReviewPullRequestInfo {
  number: number
  title: string
  state: string
  author: string
  url: string
  source_branch: string
  target_branch: string
  head_sha: string
  created_at: string | null
  updated_at: string | null
}

export interface ReviewListItem {
  id: number
  repository: ReviewRepositoryInfo
  llm_provider: ReviewLLMProviderInfo
  pull_request: ReviewPullRequestInfo
  review_method: ReviewMethod
  status: string
  summary: string
  llm_total_tokens: number
  issue_count: number
  created_at: string | null
  updated_at: string | null
  completed_at: string | null
}

export interface ReviewResultItem {
  id: number
  file_path: string
  content: string
  line_start: number
  line_end: number
  level: string
  status: number
  provider_comment_id: string
  provider_thread_id: string
  provider_comment_url: string
  created_at: string | null
  updated_at: string | null
}

export interface ReviewDetail extends ReviewListItem {
  items: ReviewResultItem[]
}

export interface GetReviewListResponse {
  items: ReviewListItem[]
  total: number
}

export interface GetReviewDetailResponse {
  review: ReviewDetail
}

export interface RepositoryRule {
  repository_id: number
  content: string
  is_enabled: boolean
  severities: ReviewIssueLevel[]
  block_threshold: ReviewBlockThreshold
  ignored_file_types: string[]
  summarize_pr_description: boolean
}

export interface GetRepositoryRuleResponse {
  rule: RepositoryRule | null
}

export interface UpsertRepositoryRuleRequest {
  repository_id: number
  content: string
  is_enabled?: boolean
  severities: ReviewIssueLevel[]
  block_threshold: ReviewBlockThreshold
  ignored_file_types: string[]
  summarize_pr_description: boolean
}

export interface UpsertRepositoryRuleResponse {
  rule: RepositoryRule
}

export interface OverviewMetrics {
  open_reviews: number
  avg_review_seconds: number
  issues_found_this_week: number
  tokens_used_this_month: number
}

export interface OverviewRecentReview {
  id: number
  pull_request_number: number
  title: string
  repository_name: string
  provider_type: string
  status: string
  issue_count: number
  url: string
}

export interface OverviewAIConnector {
  id: number
  name: string
  provider_type: string
  model: string
  is_default: boolean
}

export interface OverviewSeverityCount {
  level: string
  count: number
}

export interface OverviewRepositoryStat {
  id: number
  name: string
  full_name: string
  provider_type: string
  ai_connector_name: string
  review_count: number
  issue_count: number
}

export interface GetOverviewResponse {
  metrics: OverviewMetrics
  recent_reviews: OverviewRecentReview[]
  ai_connectors: OverviewAIConnector[]
  issue_severity: OverviewSeverityCount[]
  reviews_per_day: number[]
  repositories: OverviewRepositoryStat[]
}

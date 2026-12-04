import { Call } from '@wailsio/runtime'

export type PricingStatus = {
  source: string
  updated_at: string
  model_count: number
  custom_count?: number
  fetched_url?: string
  imported_path?: string
  upstream_url: string
  override_path: string
}

export type PricingEntryPayload = {
  input_cost_per_token: number
  output_cost_per_token: number
  cache_creation_input_token_cost: number
  cache_read_input_token_cost: number
}

export type UnpricedModelInfo = {
  model: string
  platforms: string[]
  providers: string[]
}

export type CustomPricingItem = {
  model: string
  input_cost_per_token: number
  output_cost_per_token: number
  cache_creation_input_token_cost: number
  cache_read_input_token_cost: number
}

export type ModelPricingOption = {
  model: string
  is_custom: boolean
  input_cost_per_token: number
  output_cost_per_token: number
  cache_creation_input_token_cost: number
  cache_read_input_token_cost: number
}

export type OpenRouterModelPricing = {
  id: string
  name: string
  input_cost_per_token: number
  output_cost_per_token: number
  cache_creation_input_token_cost: number
  cache_read_input_token_cost: number
}

const emptyStatus: PricingStatus = {
  source: 'builtin',
  updated_at: '',
  model_count: 0,
  custom_count: 0,
  upstream_url: '',
  override_path: '',
}

export const fetchPricingStatus = async (): Promise<PricingStatus> => {
  const data = await Call.ByName('codeswitch/services.PricingService.GetStatus')
  return (data as PricingStatus) ?? emptyStatus
}

export const updatePricingFromUpstream = async (): Promise<PricingStatus> => {
  const data = await Call.ByName('codeswitch/services.PricingService.UpdateFromUpstream')
  return data as PricingStatus
}

export const updatePricingFromFile = async (path: string): Promise<PricingStatus> => {
  const data = await Call.ByName('codeswitch/services.PricingService.UpdateFromFile', path)
  return data as PricingStatus
}

export const resetPricingToBuiltin = async (): Promise<PricingStatus> => {
  const data = await Call.ByName('codeswitch/services.PricingService.ResetToBuiltin')
  return data as PricingStatus
}

export const listUnpricedProviderModels = async (): Promise<UnpricedModelInfo[]> => {
  const data = await Call.ByName('codeswitch/services.PricingService.ListUnpricedProviderModels')
  return Array.isArray(data) ? (data as UnpricedModelInfo[]) : []
}

export const listCustomPricings = async (): Promise<CustomPricingItem[]> => {
  const data = await Call.ByName('codeswitch/services.PricingService.ListCustomPricings')
  return Array.isArray(data) ? (data as CustomPricingItem[]) : []
}

export const upsertCustomPricing = async (
  model: string,
  entry: PricingEntryPayload
): Promise<PricingStatus> => {
  const data = await Call.ByName('codeswitch/services.PricingService.UpsertCustomPricing', model, entry)
  return data as PricingStatus
}

export const deleteCustomPricing = async (model: string): Promise<PricingStatus> => {
  const data = await Call.ByName('codeswitch/services.PricingService.DeleteCustomPricing', model)
  return data as PricingStatus
}

export const copyPricingFromModel = async (
  sourceModel: string,
  targetModel: string
): Promise<PricingStatus> => {
  const data = await Call.ByName(
    'codeswitch/services.PricingService.CopyPricingFromModel',
    sourceModel,
    targetModel
  )
  return data as PricingStatus
}

export const listAvailablePricingModels = async (
  query = '',
  limit = 50
): Promise<ModelPricingOption[]> => {
  const data = await Call.ByName(
    'codeswitch/services.PricingService.ListAvailablePricingModels',
    query,
    limit
  )
  return Array.isArray(data) ? (data as ModelPricingOption[]) : []
}

export const fetchOpenRouterModels = async (
  forceRefresh = false
): Promise<OpenRouterModelPricing[]> => {
  const data = await Call.ByName(
    'codeswitch/services.PricingService.FetchOpenRouterModels',
    forceRefresh
  )
  return Array.isArray(data) ? (data as OpenRouterModelPricing[]) : []
}

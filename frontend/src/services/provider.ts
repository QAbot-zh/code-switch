import { Call } from '@wailsio/runtime'

export type ProviderPlatform = 'claude' | 'codex'

export const fetchUpstreamModels = async (
  kind: ProviderPlatform,
  apiUrl: string,
  apiKey: string,
): Promise<string[]> => {
  const data = await Call.ByName(
    'codeswitch/services.ProviderService.FetchUpstreamModels',
    kind,
    apiUrl,
    apiKey,
  )
  return Array.isArray(data) ? data : []
}

import { Call } from '@wailsio/runtime'

export type UpdateInfo = {
  current_version: string
  latest_version: string
  has_update: boolean
  release_url: string
  download_url: string
  asset_name: string
  release_notes: string
  published_at: string
}

const callVersionMethod = async <T>(method: string): Promise<T> => {
  try {
    return (await Call.ByName(`main.VersionService.${method}`)) as T
  } catch {
    return (await Call.ByName(`codeswitch.VersionService.${method}`)) as T
  }
}

export const fetchCurrentVersion = async (): Promise<string> => {
  const version = await callVersionMethod<string>('CurrentVersion')
  return version ?? ''
}

export const checkForUpdate = async (): Promise<UpdateInfo> => {
  return callVersionMethod<UpdateInfo>('CheckForUpdate')
}

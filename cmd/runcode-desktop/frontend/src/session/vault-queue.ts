export type VaultRequestEvent =
  | 'vault:offer_request'
  | 'vault:env_request'

export type VaultDoneEvent =
  | 'vault:offer_done'
  | 'vault:env_done'

export function enqueueVaultRequest<T extends { id: string }>(queue: T[], req: T): T[] {
  return [...queue.filter((item) => item.id !== req.id), req]
}

export function removeVaultRequest<T extends { id: string }>(queue: T[], id: string): T[] {
  return queue.filter((item) => item.id !== id)
}

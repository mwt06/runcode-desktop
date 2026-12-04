// 模型 offer_vault_save 触发的确认队列（含缺密收密）。
import { useCallback } from 'react'
import { answerVaultOffer, cancelVaultOffer, errText, type VaultOfferRequest } from '@/core/bridge'
import { useVaultQueue } from './use-vault-queue'
import type { VaultOfferAcceptFields } from '@/shell/vault-tool-offer-modal'

export type { VaultOfferAcceptFields }

export interface VaultOfferController {
  current: VaultOfferRequest | null
  remaining: number
  accept: (id: string, fields: VaultOfferAcceptFields) => void
  reject: (id: string) => void
}

export function useVaultOffer(onError?: (message: string) => void): VaultOfferController {
  const { current, remaining, drop, restore } = useVaultQueue<VaultOfferRequest>(
    'vault:offer_request',
    'vault:offer_done',
  )

  const accept = useCallback((id: string, fields: VaultOfferAcceptFields) => {
    const req = current?.id === id ? current : null
    void answerVaultOffer({
      id,
      url: fields.url,
      username: fields.username,
      notes: fields.notes,
      password: fields.password,
    })
      .then(() => drop(id))
      .catch((e) => {
        if (req) restore(req)
        onError?.(errText(e))
      })
  }, [current, drop, onError, restore])

  const reject = useCallback((id: string) => {
    const req = current?.id === id ? current : null
    void cancelVaultOffer(id)
      .then(() => drop(id))
      .catch((e) => {
        if (req) restore(req)
        onError?.(errText(e))
      })
  }, [current, drop, onError, restore])

  return { current, remaining, accept, reject }
}

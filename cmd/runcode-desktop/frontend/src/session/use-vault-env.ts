import { useCallback } from 'react'
import { answerVaultEnv, cancelVaultEnv, errText, type VaultEnvRequest } from '@/core/bridge'
import { useVaultQueue } from './use-vault-queue'

export function useVaultEnv(onError?: (message: string) => void) {
  const { current, remaining, drop, restore } = useVaultQueue<VaultEnvRequest>(
    'vault:env_request',
    'vault:env_done',
  )

  const accept = useCallback((id: string) => {
    const req = current?.id === id ? current : null
    void answerVaultEnv(id)
      .then(() => drop(id))
      .catch((e) => {
        if (req) restore(req)
        onError?.(errText(e))
      })
  }, [current, drop, onError, restore])

  const reject = useCallback((id: string) => {
    const req = current?.id === id ? current : null
    void cancelVaultEnv(id)
      .then(() => drop(id))
      .catch((e) => {
        if (req) restore(req)
        onError?.(errText(e))
      })
  }, [current, drop, onError, restore])

  return { current, remaining, accept, reject }
}

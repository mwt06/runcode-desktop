import { useCallback, useEffect, useState } from 'react'
import { onEvent } from '@/core/bridge'
import {
  enqueueVaultRequest,
  removeVaultRequest,
  type VaultDoneEvent,
  type VaultRequestEvent,
} from './vault-queue'

export interface VaultQueueController<T extends { id: string }> {
  current: T | null
  remaining: number
  drop: (id: string) => void
  restore: (req: T) => void
}

export function useVaultQueue<T extends { id: string }>(
  requestEvent: VaultRequestEvent,
  doneEvent: VaultDoneEvent,
): VaultQueueController<T> {
  const [queue, setQueue] = useState<T[]>([])

  useEffect(() => {
    const offReq = onEvent(requestEvent, (payload) => {
      setQueue((items) => enqueueVaultRequest(items, payload as unknown as T))
    })
    const offDone = onEvent(doneEvent, (payload) => {
      setQueue((items) => removeVaultRequest(items, (payload as { id: string }).id))
    })
    return () => {
      offReq()
      offDone()
    }
  }, [requestEvent, doneEvent])

  const drop = useCallback((id: string) => {
    setQueue((items) => removeVaultRequest(items, id))
  }, [])

  const restore = useCallback((req: T) => {
    setQueue((items) => enqueueVaultRequest(items, req))
  }, [])

  return {
    current: queue[0] ?? null,
    remaining: Math.max(0, queue.length - 1),
    drop,
    restore,
  }
}

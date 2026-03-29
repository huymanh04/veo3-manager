import { useEffect, useCallback } from 'react';
import { useLogStore } from '../stores/useLogStore';
import type { LogLevel } from '../stores/useLogStore';
import {
  EventsOn as _EventsOn,
  EventsOff as _EventsOff,
  EventsEmit as _EventsEmit,
} from '../../wailsjs/runtime/runtime';

// Wails runtime functions (imported as ESM)
const EventsOn = _EventsOn;
const EventsOff = _EventsOff;
const EventsEmit = _EventsEmit;

export function useWailsEvent(eventName: string, callback: (...args: unknown[]) => void): void {
  useEffect(() => {
    if (!EventsOn) {
      console.warn('[Events] EventsOn not available, skipping:', eventName);
      return;
    }

    console.log('[Events] Subscribing to:', eventName);
    const cancel = EventsOn(eventName, callback);
    return () => {
      if (cancel) cancel();
      else if (EventsOff) EventsOff(eventName);
    };
  }, [eventName, callback]);
}

export function emitEvent(eventName: string, data?: unknown): void {
  if (!EventsEmit) return;
  EventsEmit(eventName, data);
}

// ═══════════ Log Listener ═══════════
let _logIdCounter = Date.now();

export function useLogListener(): void {
  const addLog = useLogStore((s) => s.addLog);

  const handler = useCallback(
    (...args: unknown[]) => {
      const data = (args[0] ?? {}) as Record<string, unknown>;
      const entry = {
        id: ++_logIdCounter,
        taskId: (data.taskId as number) ?? (data.task_id as number) ?? null,
        level: ((data.level as string) ?? 'info') as LogLevel,
        message: (data.message as string) ?? JSON.stringify(data),
        createdAt: (data.createdAt as string) ?? (data.created_at as string) ?? new Date().toISOString(),
      };
      console.log('[LogListener]', entry.level, entry.message);
      addLog(entry);
    },
    [addLog],
  );

  useWailsEvent('log:update', handler);
}

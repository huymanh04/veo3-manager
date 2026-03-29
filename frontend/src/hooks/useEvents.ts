import { useEffect, useCallback } from 'react';
import { useLogStore } from '../stores/useLogStore';
import type { LogLevel } from '../stores/useLogStore';

// Wails runtime functions
let EventsOn: ((eventName: string, callback: (...args: unknown[]) => void) => () => void) | null = null;
let EventsOff: ((eventName: string) => void) | null = null;
let EventsEmit: ((eventName: string, ...data: unknown[]) => void) | null = null;

// Try to load Wails runtime
try {
  // eslint-disable-next-line @typescript-eslint/no-require-imports
  const runtime = require('../../wailsjs/runtime/runtime');
  EventsOn = runtime.EventsOn;
  EventsOff = runtime.EventsOff;
  EventsEmit = runtime.EventsEmit;
  console.log('[Events] Wails runtime loaded OK');
} catch (e) {
  console.warn('[Events] Wails runtime not available:', e);
}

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

// Safe wrapper for Wails bindings
export async function callBinding<T>(fn: () => Promise<T>, fallback: T): Promise<T> {
  try {
    const result = await fn();
    return result;
  } catch (e) {
    // Only swallow "not a function" errors (dev mode without Wails)
    if (e instanceof TypeError && e.message.includes('is not a function')) {
      console.warn('[Wails] Binding not available:', e.message);
      return fallback;
    }
    // All other errors: re-throw so caller can handle
    throw e;
  }
}

// Safe wrapper for Wails bindings
export async function callBinding<T>(fn: () => Promise<T>, fallback: T): Promise<T> {
  try {
    const result = await fn();
    return result ?? fallback;
  } catch (e) {
    if (
      e instanceof TypeError &&
      (e.message.includes('is not a function') ||
       e.message.includes('Cannot read properties of undefined') ||
       e.message.includes('Cannot read properties of null'))
    ) {
      console.warn('[Wails] Binding not available:', e.message);
      return fallback;
    }
    throw e;
  }
}

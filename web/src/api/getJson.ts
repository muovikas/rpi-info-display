/**
 * Fetches JSON from our own backend. `T` is the expected response type from
 * types.ts; our backend is trusted to send that shape.
 */
export async function getJson<T>(path: string): Promise<T> {
  const response = await fetch(path)
  if (!response.ok) throw new Error(`${path}: HTTP ${response.status}`)
  return (await response.json()) as T
}

/**
 * Sends a change to our own backend (PUT or POST) and returns the JSON it
 * answers with. `body` is sent as JSON; leave it out for an empty request.
 */
export async function sendJson<T>(
  method: 'PUT' | 'POST',
  path: string,
  body?: unknown,
): Promise<T> {
  const response = await fetch(path, {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  if (!response.ok) throw new Error(`${path}: HTTP ${response.status}`)
  return (await response.json()) as T
}

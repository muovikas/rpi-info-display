import type { ReactNode } from 'react'

// Placeholder text for parts that are not built yet.
export function Todo({ children }: { children: ReactNode }) {
  return <p className="todo">{children}</p>
}

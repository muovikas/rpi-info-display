import { Component, type ReactNode } from 'react'

type Props = {
  className: string
  title?: string
  children: ReactNode
}

type State = { failed: boolean }

// One box on the screen. It is also an "error boundary": if anything inside
// crashes, only this box shows "–" and the rest of the screen keeps working.
// React only supports error boundaries as class components, hence the class.
export class Widget extends Component<Props, State> {
  state: State = { failed: false }

  static getDerivedStateFromError(): State {
    return { failed: true }
  }

  componentDidCatch(error: unknown) {
    console.error(`Widget ${this.props.className} crashed`, error)
  }

  render() {
    const { className, title, children } = this.props
    return (
      <section className={`box ${className}`}>
        {title && <h2>{title}</h2>}
        {this.state.failed ? <p className="todo">–</p> : children}
      </section>
    )
  }
}

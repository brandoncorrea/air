import { ApiStatus } from './ApiStatus.tsx'

// Every screen renders inside App, so each shows air-api's status.
export function App() {
  return (
    <>
      <ApiStatus />
      <main>
        <h1>Air</h1>
      </main>
    </>
  )
}

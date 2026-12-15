import { ApiStatus } from './ApiStatus.tsx'
import './App.css'
import { MapScreen } from './MapScreen.tsx'

// Every screen renders inside App, so each shows air-api's status.
export function App() {
  return (
    <>
      <ApiStatus />
      <main className="screen">
        <h1>Air</h1>
        <MapScreen />
      </main>
    </>
  )
}

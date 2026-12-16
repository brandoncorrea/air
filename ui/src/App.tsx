import { ApiStatus } from './ApiStatus.tsx'
import './App.css'
import { MapScreen } from './MapScreen.tsx'

// TODO(air-ylh.10): ask air's API for the airspace in the map's view.
const answerURL = '/fixtures/airspace.json'

// Every screen renders inside App, so each shows air-api's status.
export function App() {
  return (
    <>
      <ApiStatus />
      <main className="screen">
        <h1>Air</h1>
        <p className="hint">Tap airspace for its floor and ceiling.</p>
        <MapScreen answerURL={answerURL} />
      </main>
    </>
  )
}

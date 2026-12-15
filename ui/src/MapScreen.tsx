import { useCallback, useEffect, useState } from 'react'

import { AirspaceDetails } from './AirspaceDetails.tsx'
import { AirspaceMap } from './AirspaceMap.tsx'
import { askForAirspace, type AirspaceAnswer, type AirspaceFeature } from './airspaceAnswer.ts'
import './MapScreen.css'
import { UnknownAirspace } from './UnknownAirspace.tsx'

// TODO(air-ylh.10): ask air's API for the airspace in the map's view.
const answerURL = '/fixtures/airspace.json'

export function MapScreen() {
  const [answer, setAnswer] = useState<AirspaceAnswer>()
  const [drawn, setDrawn] = useState(false)
  const markDrawn = useCallback(() => setDrawn(true), [])
  const [undrawable, setUndrawable] = useState(false)
  const markUndrawable = useCallback(() => setUndrawable(true), [])
  const [tapped, setTapped] = useState<AirspaceFeature[]>([])

  useEffect(() => {
    void askForAirspace(answerURL).then(setAnswer)
  }, [])

  const unknown = whyUnknown(answer, undrawable)

  return (
    <section className="map-screen" aria-label="Airspace map" aria-busy={!drawn && !undrawable}>
      {answer && (
        <AirspaceMap
          features={answer.kind === 'airspace' ? answer.features : undefined}
          onDrawn={markDrawn}
          onUndrawable={markUndrawable}
          onTap={setTapped}
        />
      )}
      {unknown && <UnknownAirspace {...unknown} />}
      {tapped.length > 0 && <AirspaceDetails airspace={tapped} onClose={() => setTapped([])} />}
    </section>
  )
}

// One cover, and the answer's when air can't vouch for it, since it names the source.
function whyUnknown(answer: AirspaceAnswer | undefined, undrawable: boolean) {
  if (answer?.kind === 'unknown') {
    return answer
  }
  if (undrawable) {
    return { reason: 'The map can’t be drawn in this browser' }
  }

  return undefined
}

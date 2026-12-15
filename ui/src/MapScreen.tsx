import { useEffect, useState } from 'react'

import { AirspaceDetails } from './AirspaceDetails.tsx'
import { AirspaceMap } from './AirspaceMap.tsx'
import { askForAirspace, type AirspaceAnswer, type AirspaceFeature } from './airspaceAnswer.ts'
import './MapScreen.css'
import { UnknownAirspace } from './UnknownAirspace.tsx'

interface Props {
  answerURL: string
}

export function MapScreen({ answerURL }: Props) {
  const [answer, setAnswer] = useState<AirspaceAnswer>()
  const [drawn, setDrawn] = useState(false)
  const [undrawable, setUndrawable] = useState(false)
  const [tapped, setTapped] = useState<AirspaceFeature[]>([])

  useEffect(() => {
    let asked = true
    void askForAirspace(answerURL).then((answered) => asked && setAnswer(answered))

    // Nothing of an answer to an address no longer asked stays, or arrives late.
    return () => {
      asked = false
      setAnswer(undefined)
      setDrawn(false)
      setUndrawable(false)
      setTapped([])
    }
  }, [answerURL])

  const unknown = whyUnknown(answer, undrawable)

  return (
    <section className="map-screen" aria-label="Airspace map" aria-busy={!drawn && !undrawable}>
      {answer && (
        <AirspaceMap
          features={answer.features}
          onDrawn={setDrawn}
          onUndrawable={setUndrawable}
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

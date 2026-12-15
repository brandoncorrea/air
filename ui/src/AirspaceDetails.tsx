import type { AirspaceFeature, VerticalLimit } from './airspaceAnswer.ts'
import './AirspaceDetails.css'

interface Props {
  airspace: AirspaceFeature[]
  onClose: () => void
}

export function AirspaceDetails({ airspace, onClose }: Props) {
  return (
    <section className="airspace-details" aria-label="Airspace details">
      <button type="button" onClick={onClose}>
        Close
      </button>
      <ul>
        {airspace.map(({ properties }, index) => (
          <li key={index}>
            <h2>{properties.name}</h2>
            {properties.class && <p>Class {properties.class}</p>}
            {properties.airspaceType && <p>{properties.airspaceType}</p>}
            <dl>
              <dt>Floor</dt>
              <dd>{asGiven(properties.floor)}</dd>
              <dt>Ceiling</dt>
              <dd>{asGiven(properties.ceiling)}</dd>
            </dl>
          </li>
        ))}
      </ul>
    </section>
  )
}

// Converts nothing and rounds nothing: air's value, unit and reference, as air gave them.
function asGiven({ value, unit, reference }: VerticalLimit): string {
  return `${value} ${unit} ${reference}`
}

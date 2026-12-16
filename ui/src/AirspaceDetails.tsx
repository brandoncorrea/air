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
            <p>{classAndType(properties)}</p>
            <p>
              {verticalLimit(properties.floor)} to {verticalLimit(properties.ceiling)}
            </p>
          </li>
        ))}
      </ul>
    </section>
  )
}

function classAndType({ class: airspaceClass, airspaceType }: AirspaceFeature['properties']): string {
  return [airspaceClass && `Class ${airspaceClass}`, airspaceType].filter(Boolean).join(', ')
}

// The references measured from the ground, in which zero is the surface.
const groundReferences = ['SFC', 'AGL']

// Converts nothing and rounds nothing: air's value, unit and reference, as air gave them,
// but for the surface, and a whole number's thousands separated.
function verticalLimit({ value, unit, reference }: VerticalLimit): string {
  if (value === 0 && groundReferences.includes(reference)) {
    return 'Surface'
  }
  // Separating the thousands of any other number could round it.
  const shown = Number.isInteger(value) ? value.toLocaleString('en-US') : String(value)

  return `${shown} ${unit} ${reference}`
}

import './UnknownAirspace.css'

interface Props {
  reason: string
  source?: string
}

// Lies over the whole map, so that nothing under it reads as clear of airspace.
export function UnknownAirspace({ reason, source }: Props) {
  return (
    <div className="unknown-airspace" role="alert">
      <div>
        <p>
          <strong>Airspace unknown</strong>
        </p>
        <p>{reason}</p>
        {source && <p>Source: {source}</p>}
      </div>
    </div>
  )
}

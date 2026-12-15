import sampleAnswer from '../public/fixtures/airspace.json?url'
import {
  askForAirspace,
  type AirspaceAnswer,
  type AirspaceFeature,
} from '../src/airspaceAnswer.ts'
import { mapStyle, type MapLook } from '../src/mapStyle.ts'
import '../src/UnknownAirspace.css'
import lakes from './basemap/lakes.json?url'
import land from './basemap/land.json?url'
import states from './basemap/states.json?url'
import { looks } from './looks.ts'
import './preview.css'

// MapLibre's UMD build, which index.html loads from cdnjs. Its version is older than the
// app's (docs/standards/ui.md), but the page calls only what both have. MapLibre checks the
// style it's given and logs what it doesn't know, which fails the browser tests.
declare const maplibregl: typeof import('maplibre-gl')

// The outlines around the sample answer: Natural Earth's, cut down to stay small.
const baseMap = { land, lakes, states }

const unvouched: AirspaceAnswer = { kind: 'unknown', reason: 'Source stale', source: 'FAA NASR' }

const sample = await askForAirspace(sampleAnswer)
for (const variant of document.querySelectorAll<HTMLElement>('.variant')) {
  const look = looks[variant.id]
  if (!look) {
    throw new Error(`no look for ${variant.id}`)
  }
  const maps = [
    { label: 'Map of the sample answer', answer: sample },
    { label: 'Map of an answer air can’t vouch for', answer: unvouched },
  ].map(({ label, answer }) => {
    const region = element('section', 'answer-map')
    region.setAttribute('aria-label', label)
    return { region, answer }
  })
  // Laid out before MapLibre measures them: MapLibre 5 ignores the first change of size
  // it sees, so a map drawn before its neighbour's place was made would keep its size.
  variant.append(...maps.map(({ region }) => region))
  for (const { region, answer } of maps) {
    drawAnswer(region, answer, look)
  }
}

// Draws the answer as the app does: what air can't vouch for, or a map that can't be
// drawn, is covered as unknown.
function drawAnswer(region: HTMLElement, answer: AirspaceAnswer, look: MapLook) {
  region.setAttribute('aria-busy', 'true')
  const drawn = () => region.setAttribute('aria-busy', 'false')
  const container = element('div', 'map')
  region.append(container)

  const map = drawMap(container, look, answer.kind === 'airspace' ? answer.features : undefined)
  if (map) {
    map.once('idle', drawn)
  } else {
    drawn()
  }
  if (answer.kind === 'unknown') {
    region.append(unknownAirspace(answer.reason, answer.source))
  } else if (!map) {
    region.append(unknownAirspace('The map can’t be drawn in this browser'))
  }
}

// No map where MapLibre can't draw one: without WebGL 2, or with MapLibre not loaded.
function drawMap(container: HTMLElement, look: MapLook, features?: AirspaceFeature[]) {
  try {
    return new maplibregl.Map({
      container,
      style: mapStyle(look, baseMap, features),
      attributionControl: false,
    })
  } catch {
    return undefined
  }
}

// The app's UnknownAirspace, which src/UnknownAirspace.css styles.
function unknownAirspace(reason: string, source?: string): HTMLElement {
  const cover = element('div', 'unknown-airspace')
  cover.setAttribute('role', 'alert')
  const heading = document.createElement('strong')
  heading.textContent = 'Airspace unknown'
  const lines = [heading, reason, ...(source ? [`Source: ${source}`] : [])]
  const card = document.createElement('div')
  card.append(
    ...lines.map((line) => {
      const paragraph = document.createElement('p')
      paragraph.append(line)
      return paragraph
    }),
  )
  cover.append(card)

  return cover
}

function element(tag: string, className: string): HTMLElement {
  const created = document.createElement(tag)
  created.className = className
  return created
}

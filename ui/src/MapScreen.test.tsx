// @vitest-environment jsdom
import type { StyleSpecification } from 'maplibre-gl'
import { act, type ReactElement } from 'react'
import { createRoot } from 'react-dom/client'
import { beforeEach, expect, onTestFinished, test, vi } from 'vitest'

import { AirspaceMap } from './AirspaceMap.tsx'
import type { AirspaceFeature } from './airspaceAnswer.ts'
import { MapScreen } from './MapScreen.tsx'

// No WebGL in jsdom, so a map that records what it was given and lets a test draw and tap it.
const maplibre = vi.hoisted(() => {
  interface Point {
    x: number
    y: number
  }
  type Listener = (event: { point: Point }) => void
  const state = {
    drawable: true,
    workerUrl: undefined as string | undefined,
    maps: [] as FakeMap[],
    // The indexes of the airspace drawn at each point, as "x,y".
    drawnAt: {} as Record<string, number[]>,
  }
  class FakeMap {
    options: { style: StyleSpecification; attributionControl: boolean }
    removed = false
    listeners: Record<string, Listener[]> = {}

    constructor(options: { style: StyleSpecification; attributionControl: boolean }) {
      if (!state.drawable) {
        throw new Error('WebGL 2 is not supported')
      }
      this.options = options
      state.maps.push(this)
    }
    once(event: string, listener: Listener) {
      this.listeners[event] = [...(this.listeners[event] ?? []), listener]
    }
    on(event: string, listener: Listener) {
      this.once(event, listener)
    }
    queryRenderedFeatures(point: Point, { layers }: { layers: string[] }) {
      const indexes = layers.includes('airspace') ? (state.drawnAt[`${point.x},${point.y}`] ?? []) : []
      return indexes.map((id) => ({ id }))
    }
    remove() {
      this.removed = true
    }
  }

  return { state, FakeMap }
})

vi.mock('maplibre-gl', () => ({
  Map: maplibre.FakeMap,
  setWorkerUrl: (url: string) => (maplibre.state.workerUrl = url),
}))

const { state } = maplibre

beforeEach(() => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true)
  // Registered first, so it runs after each helper's unmount, which act needs this set for.
  onTestFinished(() => void vi.unstubAllGlobals())
  state.drawable = true
  state.maps = []
  state.drawnAt = {}
})

test('no map is drawn until air has answered, and the screen is busy', async () => {
  const fetch = vi.fn<typeof globalThis.fetch>(() => new Promise(() => {}))
  vi.stubGlobal('fetch', fetch)

  const screen = await open(<MapScreen answerURL={url} />)

  expect(fetch).toHaveBeenCalledWith(url)
  expect(state.maps).toHaveLength(0)
  expect(screen.busy()).toBe('true')
})

test('the airspace air answered is drawn, and the screen is busy until it is', async () => {
  answer(200, { type: 'FeatureCollection', features: [shelf('Shelf')] })

  const screen = await open(<MapScreen answerURL={url} />)

  expect(layerIds(onlyMap().options.style)).toContain('airspace')
  expect(screen.busy()).toBe('true')
  expect(screen.alert()).toBeNull()

  await screen.draw()

  expect(screen.busy()).toBe('false')
  expect(screen.alert()).toBeNull()
})

test('the map is drawn from the page’s own base map, without an attribution control', async () => {
  answer(200, { type: 'FeatureCollection', features: [] })

  await open(<MapScreen answerURL={url} />)

  const { style, attributionControl } = onlyMap().options
  expect(attributionControl).toBe(false)
  expect(Object.entries(style.sources).map(([name, source]) => [name, 'data' in source && source.data])).toEqual([
    ['land', expect.stringMatching(/land\.json$/)],
    ['lakes', expect.stringMatching(/lakes\.json$/)],
    ['states', expect.stringMatching(/states\.json$/)],
    ['airspace', expect.any(Object)],
  ])
  expect(maplibre.state.workerUrl).toMatch(/worker/)
})

test('an answer air can’t vouch for covers the map, saying why and from which source', async () => {
  answer(503, { title: 'Store unreadable', source: 'FAA NASR' })

  const screen = await open(<MapScreen answerURL={url} />)

  expect(screen.alert()).toContain('Airspace unknown')
  expect(screen.alert()).toContain('Store unreadable')
  expect(screen.alert()).toContain('Source: FAA NASR')
  expect(layerIds(onlyMap().options.style)).not.toContain('airspace')
})

test('an answer air can’t vouch for, and names no source, says no source', async () => {
  answer(503, { title: 'Store unreadable' })

  const screen = await open(<MapScreen answerURL={url} />)

  expect(screen.alert()).toContain('Store unreadable')
  expect(screen.alert()).not.toContain('Source')
})

test('tapping a map that has no airspace shows no details', async () => {
  answer(503, { title: 'Store unreadable' })
  const screen = await open(<MapScreen answerURL={url} />)

  await screen.tap(1, 2)

  expect(screen.details()).toBeNull()
})

test('a browser that can’t draw a map says so over it, and the screen is not busy', async () => {
  state.drawable = false
  answer(200, { type: 'FeatureCollection', features: [shelf('Shelf')] })

  const screen = await open(<MapScreen answerURL={url} />)

  expect(screen.alert()).toContain('Airspace unknown')
  expect(screen.alert()).toContain('The map can’t be drawn in this browser')
  expect(screen.busy()).toBe('false')
})

test('tapping airspace lists each airspace there once, in the answer’s order, as air gave it', async () => {
  const features = [shelf('First'), restrictedArea('Second'), shelf('Third')]
  answer(200, { type: 'FeatureCollection', features })
  state.drawnAt['10,20'] = [2, 0, 0]
  const screen = await open(<MapScreen answerURL={url} />)

  await screen.tap(10, 20)

  expect(screen.details()).toMatch(
    /^Close.*First.*Class B.*Floor.*4000 ft MSL.*Ceiling.*10000 ft AGL.*Third/,
  )
  expect(screen.details()).not.toContain('Second')
})

test('an airspace with no class shows none, and one with no type shows none', async () => {
  answer(200, { type: 'FeatureCollection', features: [shelf('Shelf'), restrictedArea('Range')] })
  state.drawnAt['1,1'] = [1]
  state.drawnAt['2,2'] = [0]
  const screen = await open(<MapScreen answerURL={url} />)

  await screen.tap(1, 1)
  expect(screen.lines()).toEqual(['restricted area'])

  await screen.tap(2, 2)
  expect(screen.lines()).toEqual(['Class B'])
})

test('closing the details, or tapping where there is no airspace, hides them', async () => {
  answer(200, { type: 'FeatureCollection', features: [shelf('Shelf')] })
  state.drawnAt['1,1'] = [0]
  const screen = await open(<MapScreen answerURL={url} />)
  await screen.tap(1, 1)
  expect(screen.details()).not.toBeNull()

  await screen.close()
  expect(screen.details()).toBeNull()

  await screen.tap(1, 1)
  await screen.tap(3, 3)
  expect(screen.details()).toBeNull()
})

test('asking for another answer draws the map again, from that answer', async () => {
  const fetch = vi.fn<(url: string) => Promise<Response>>(async (answerURL) =>
    Response.json({ type: 'FeatureCollection', features: [shelf(`Shelf of ${answerURL}`)] }),
  )
  vi.stubGlobal('fetch', fetch)
  const screen = await open(<MapScreen answerURL="/first.json" />)

  await screen.rerender(<MapScreen answerURL="/second.json" />)

  expect(fetch.mock.calls).toEqual([['/first.json'], ['/second.json']])
  const [first, second] = state.maps.map((map) => JSON.stringify(dataOf(map, 'airspace')))
  expect(state.maps).toHaveLength(2)
  expect(first).toContain('Shelf of /first.json')
  expect(second).toContain('Shelf of /second.json')
})

test('an answer to an address no longer asked never replaces the answer to the current one', async () => {
  let answerFirst!: (response: Response) => void
  vi.stubGlobal('fetch', (answerURL: string) =>
    answerURL === '/first.json'
      ? new Promise<Response>((resolve) => (answerFirst = resolve))
      : Promise.resolve(Response.json({ title: 'Source stale', source: 'FAA NASR' }, { status: 503 })),
  )
  const screen = await open(<MapScreen answerURL="/first.json" />)
  await screen.rerender(<MapScreen answerURL="/second.json" />)
  expect(screen.alert()).toContain('Source stale')

  await act(async () =>
    answerFirst(Response.json({ type: 'FeatureCollection', features: [shelf('Shelf of /first.json')] })),
  )

  expect(screen.alert()).toContain('Source stale')
})

test('while another address is asked, the screen is busy and shows no earlier answer', async () => {
  vi.stubGlobal('fetch', (answerURL: string) =>
    answerURL === '/first.json'
      ? Promise.resolve(Response.json({ type: 'FeatureCollection', features: [shelf('Shelf')] }))
      : new Promise<Response>(() => {}),
  )
  state.drawnAt['1,1'] = [0]
  const screen = await open(<MapScreen answerURL="/first.json" />)
  await screen.draw()
  await screen.tap(1, 1)
  expect(screen.details()).not.toBeNull()

  await screen.rerender(<MapScreen answerURL="/second.json" />)

  expect(screen.busy()).toBe('true')
  expect(screen.details()).toBeNull()
  expect(state.maps.filter((map) => !map.removed)).toHaveLength(0)
})

test('while another address is asked, a cover for a map that could not be drawn is gone', async () => {
  state.drawable = false
  vi.stubGlobal('fetch', (answerURL: string) =>
    answerURL === '/first.json'
      ? Promise.resolve(Response.json({ type: 'FeatureCollection', features: [shelf('Shelf')] }))
      : new Promise<Response>(() => {}),
  )
  const screen = await open(<MapScreen answerURL="/first.json" />)
  expect(screen.alert()).not.toBeNull()

  await screen.rerender(<MapScreen answerURL="/second.json" />)

  expect(screen.alert()).toBeNull()
})

test('the map is redrawn when the airspace changes, and gone when the screen is', async () => {
  const [first, second] = [[shelf('First')], [shelf('Second')]]
  const screen = await open(<AirspaceMap features={first} {...noop} />)

  await screen.rerender(<AirspaceMap features={second} {...noop} />)

  expect(state.maps.map((map) => map.removed)).toEqual([true, false])
  expect(state.maps.map((map) => dataOf(map, 'airspace'))).toEqual([
    expect.objectContaining({ features: first }),
    expect.objectContaining({ features: second }),
  ])

  await screen.unmount()

  expect(state.maps.map((map) => map.removed)).toEqual([true, true])
})

const url = '/answer.json'
const noop = { onDrawn: () => {}, onUndrawable: () => {}, onTap: () => {} }

function dataOf(map: { options: { style: StyleSpecification } }, name: string) {
  const source = map.options.style.sources[name]

  return source && 'data' in source ? source.data : undefined
}

function layerIds(style: StyleSpecification): string[] {
  return style.layers.map((layer) => layer.id)
}

function onlyMap() {
  expect(state.maps).toHaveLength(1)

  return state.maps[0]!
}

function answer(status: number, body: unknown) {
  vi.stubGlobal('fetch', async () => Response.json(body, { status }))
}

function shelf(name: string): AirspaceFeature {
  return {
    type: 'Feature',
    geometry: { type: 'Polygon', coordinates: [[[0, 0], [1, 0], [1, 1], [0, 0]]] },
    properties: {
      name,
      class: 'B',
      floor: { value: 4000, unit: 'ft', reference: 'MSL' },
      ceiling: { value: 10000, unit: 'ft', reference: 'AGL' },
    },
  }
}

function restrictedArea(name: string): AirspaceFeature {
  const { class: _, ...properties } = shelf(name).properties

  return { ...shelf(name), properties: { ...properties, airspaceType: 'restricted area' } }
}

async function open(element: ReactElement) {
  const container = document.createElement('div')
  document.body.append(container)
  const root = createRoot(container)
  await act(async () => root.render(element))
  onTestFinished(async () => {
    await act(async () => root.unmount())
    container.remove()
  })
  const text = (selector: string) => container.querySelector(selector)?.textContent ?? null
  const map = () => state.maps.at(-1)!
  const emit = (event: string, point?: { x: number; y: number }) =>
    act(async () => map().listeners[event]?.forEach((listener) => listener({ point: point! })))

  return {
    busy: () => container.querySelector('[aria-label="Airspace map"]')?.getAttribute('aria-busy'),
    alert: () => text('[role="alert"]'),
    details: () => text('[aria-label="Airspace details"]'),
    lines: () =>
      [...container.querySelectorAll('[aria-label="Airspace details"] p')].map((p) => p.textContent),
    draw: () => emit('idle'),
    tap: (x: number, y: number) => emit('click', { x, y }),
    close: () => act(async () => container.querySelector('button')!.click()),
    rerender: (next: ReactElement) => act(async () => root.render(next)),
    unmount: () => act(async () => root.unmount()),
  }
}

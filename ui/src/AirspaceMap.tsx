import { Map, setWorkerUrl, type PointLike } from 'maplibre-gl'
import 'maplibre-gl/dist/maplibre-gl.css'
import workerURL from 'maplibre-gl/dist/maplibre-gl-worker.mjs?worker&url'
import { useEffect, useRef } from 'react'

import type { AirspaceFeature } from './airspaceAnswer.ts'
import lakes from './basemap/lakes.json?url'
import land from './basemap/land.json?url'
import states from './basemap/states.json?url'
import { airspaceLayer, appLook, mapStyle } from './mapStyle.ts'

// A worker from the app's own files, which the CSP's script-src 'self' allows.
setWorkerUrl(workerURL)

// Natural Earth's outlines of North America (decisions/air-ylh.2.md, D5).
const baseMap = { land, lakes, states }

interface Props {
  features?: AirspaceFeature[]
  onDrawn: () => void
  onUndrawable: () => void
  onTap: (airspace: AirspaceFeature[]) => void
}

export function AirspaceMap({ features, onDrawn, onUndrawable, onTap }: Props) {
  const container = useRef<HTMLDivElement>(null)

  useEffect(() => {
    const map = createMap(container.current!, features)
    if (!map) {
      onUndrawable()
      return undefined
    }
    map.once('idle', onDrawn)
    if (features) {
      map.on('click', (event) => onTap(airspaceAt(map, event.point, features)))
    }

    return () => map.remove()
  }, [features, onDrawn, onUndrawable, onTap])

  return <div className="airspace-map" ref={container} />
}

// No map in a browser that can't draw one, as one without WebGL 2.
function createMap(container: HTMLElement, features?: AirspaceFeature[]): Map | undefined {
  try {
    return new Map({
      container,
      style: mapStyle(appLook, baseMap, features),
      attributionControl: false,
    })
  } catch {
    return undefined
  }
}

// The airspace drawn at a point, each once and in the answer's order. MapLibre finds an
// airspace once in each tile it crosses.
function airspaceAt(map: Map, point: PointLike, features: AirspaceFeature[]): AirspaceFeature[] {
  const found = map.queryRenderedFeatures(point, { layers: [airspaceLayer] })
  const indexes = new Set(found.map((feature) => feature.id))

  return features.filter((_, index) => indexes.has(index))
}

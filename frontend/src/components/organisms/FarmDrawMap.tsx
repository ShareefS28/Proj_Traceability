import { useEffect, useRef } from 'react'
import { MapContainer, TileLayer, useMap } from 'react-leaflet'
import L from 'leaflet'
import 'leaflet/dist/leaflet.css'
import '@geoman-io/leaflet-geoman-free'
import '@geoman-io/leaflet-geoman-free/dist/leaflet-geoman.css'
import { useI18n } from '../../i18n'

// Thai translations for Geoman's toolbar + on-map tooltips. Missing keys fall
// back to English (Geoman's built-in language) via the third `setLang` arg.
// Only the strings that appear in our UI (polygon draw / edit / delete) are
// translated — draw-marker / draw-line / draw-circle etc. are disabled in our
// addControls config and never surface.
const GEOMAN_TH = {
  tooltips: {
    firstVertex: 'คลิกเพื่อวางจุดแรก',
    continueLine: 'คลิกเพื่อเพิ่มจุด',
    finishPoly: 'คลิกจุดใดจุดหนึ่งเพื่อจบรูป',
  },
  actions: {
    cancel: 'ยกเลิก',
    finish: 'เสร็จสิ้น',
    removeLastVertex: 'ลบจุดล่าสุด',
    finishMode: 'เสร็จสิ้น',
  },
  buttonTitles: {
    drawPolyButton: 'วาดรูปหลายเหลี่ยม',
    editButton: 'แก้ไขรูป',
    deleteButton: 'ลบรูป',
  },
  measurements: {
    totalLength: 'ความยาวรวม',
    segmentLength: 'ความยาวส่วน',
    area: 'พื้นที่',
    perimeter: 'รอบรูป',
  },
}

export interface FarmGeometry {
  latitude?: number
  longitude?: number
  polygon?: string
  /** Area in rai, computed geodesically from the polygon (1 rai = 1,600 m²). */
  area_rai?: number
}

interface FarmDrawMapProps {
  latitude?: number
  longitude?: number
  polygon?: string
  onChange: (geom: FarmGeometry) => void
  height?: number
  readOnly?: boolean
}

const THAILAND_CENTER: [number, number] = [13.7, 100.5]
const DEFAULT_ZOOM = 6

// Geoman event/layer types are augmented on Leaflet globals. We use narrow local
// aliases rather than importing broad types from the library.
type PmCreateEvent = { layer: L.Layer & { toGeoJSON: () => GeoJSON.Feature } }

/**
 * Computes the centroid (average of vertices) of a GeoJSON polygon.
 * Returns [lat, lng] or null if the polygon is malformed.
 */
function polygonCentroid(geoJSON: string): [number, number] | null {
  try {
    const parsed = JSON.parse(geoJSON)
    const coords: [number, number][] = parsed?.coordinates?.[0]
    if (!Array.isArray(coords) || coords.length === 0) return null
    let latSum = 0
    let lngSum = 0
    const first = coords[0]
    const last = coords[coords.length - 1]
    const isClosed = first[0] === last[0] && first[1] === last[1]
    const effective = isClosed ? coords.slice(0, -1) : coords
    for (const [lng, lat] of effective) {
      latSum += lat
      lngSum += lng
    }
    return [latSum / effective.length, lngSum / effective.length]
  } catch {
    return null
  }
}

/**
 * Computes the geodesic area of a polygon on Earth's surface in square metres,
 * using the spherical shoelace formula on a WGS-84 sphere (radius 6,378,137 m).
 * Accurate to within ~0.1% for farm-sized polygons; small polygons behave
 * effectively as if on a plane. Direction-independent (uses Math.abs).
 *
 * `coords` is the polygon's outer ring as [lng, lat][] (GeoJSON order).
 */
function geodesicAreaM2(coords: [number, number][]): number {
  if (!Array.isArray(coords) || coords.length < 3) return 0
  const R = 6378137
  const D2R = Math.PI / 180
  let area = 0
  const n = coords.length
  for (let i = 0; i < n; i++) {
    const [lng1, lat1] = coords[i]
    const [lng2, lat2] = coords[(i + 1) % n]
    area += (lng2 - lng1) * D2R * (2 + Math.sin(lat1 * D2R) + Math.sin(lat2 * D2R))
  }
  return Math.abs((area * R * R) / 2)
}

/** Converts square metres to Thai rai. 1 rai = 1,600 m². */
function m2ToRai(m2: number): number {
  return m2 / 1600
}

/**
 * DrawControl wires Leaflet-Geoman polygon draw / edit / delete controls into
 * the map. It renders no DOM of its own — the toolbar is injected by Geoman.
 *
 * We chose Geoman (@geoman-io/leaflet-geoman-free, MIT) over leaflet-draw
 * because leaflet-draw@1.0.4 (unmaintained since 2018) has a bug where its
 * polygon draw handler auto-closes after 3 vertices on modern desktop browsers
 * (its `_endPoint` calls `_finishShape()` when `L.Browser.touch` is true and
 * the click lands within 10 pixels of the first vertex, which happens on every
 * touch-capable Chrome/Edge/Firefox on Windows). Geoman is actively maintained
 * and does not have this issue.
 */
function DrawControl({ polygon, onChange, readOnly }: Pick<FarmDrawMapProps, 'polygon' | 'onChange' | 'readOnly'>) {
  const map = useMap()
  const { lang } = useI18n()
  const drawnLayerRef = useRef<L.Layer | null>(null)

  useEffect(() => {
    // Match Geoman's toolbar/tooltip language to the app locale. Register our
    // Thai translations (defined at module scope) once via setLang(name, obj,
    // fallback), then activate whichever is in use.
    //
    // Cast note: Geoman's setLang types the `name` argument as a union of its
    // built-in locales (SupportLocales) and Thai is not in that list, but at
    // runtime setLang accepts arbitrary strings for user-registered locales.
    // Bind is essential — setLang uses `this` internally, and extracting the
    // method without binding would strip context and blow up as it walks its
    // own `this.map` / `this.something` chain.
    type PmSetLang = (name: string, translations?: unknown, fallback?: string) => void
    const setPmLang = map.pm.setLang.bind(map.pm) as unknown as PmSetLang
    setPmLang('sta_th', GEOMAN_TH, 'en')
    setPmLang(lang === 'th' ? 'sta_th' : 'en')

    const emit = (layer: L.Layer | null) => {
      if (!layer) {
        onChange({ latitude: undefined, longitude: undefined, polygon: undefined })
        return
      }
      const feature = (layer as L.Layer & { toGeoJSON: () => GeoJSON.Feature }).toGeoJSON()
      const polygonStr = JSON.stringify(feature.geometry)
      const centroid = polygonCentroid(polygonStr)
      // Compute area in rai from the polygon's outer ring so it stays in
      // sync with what the user actually drew — never a free-text number.
      let areaRai: number | undefined
      const geom = feature.geometry as GeoJSON.Polygon
      const outerRing = geom?.coordinates?.[0]
      if (Array.isArray(outerRing) && outerRing.length >= 3) {
        areaRai = Math.round(m2ToRai(geodesicAreaM2(outerRing as [number, number][])) * 100) / 100
      }
      onChange({
        latitude: centroid?.[0],
        longitude: centroid?.[1],
        polygon: polygonStr,
        area_rai: areaRai,
      })
    }

    const attachEditHandlers = (layer: L.Layer) => {
      layer.on('pm:edit', () => emit(layer))
      layer.on('pm:dragend', () => emit(layer))
    }

    // Render existing polygon if provided
    if (polygon) {
      try {
        const geoJSON = JSON.parse(polygon)
        const geoJsonLayer = L.geoJSON(geoJSON, { style: { color: '#1B5E20', weight: 2, fillOpacity: 0.15 } })
        geoJsonLayer.eachLayer((l) => {
          l.addTo(map)
          drawnLayerRef.current = l
          attachEditHandlers(l)
        })
        const bounds = geoJsonLayer.getBounds()
        if (bounds.isValid()) map.fitBounds(bounds, { padding: [30, 30] })
      } catch {
        /* ignore malformed polygon */
      }
    }

    if (readOnly) {
      return () => {
        if (drawnLayerRef.current) {
          map.removeLayer(drawnLayerRef.current)
          drawnLayerRef.current = null
        }
      }
    }

    // Global draw options: green stroke, semi-transparent fill, no self-intersection
    map.pm.setGlobalOptions({
      snappable: false,
      allowSelfIntersection: false,
      finishOn: 'dblclick',
      templineStyle: { color: '#1B5E20' } as L.PathOptions,
      hintlineStyle: { color: '#1B5E20', dashArray: '5, 5' } as L.PathOptions,
      pathOptions: { color: '#1B5E20', weight: 2, fillColor: '#1B5E20', fillOpacity: 0.15 },
    })

    // Toolbar: polygon draw + edit + delete only
    map.pm.addControls({
      position: 'topleft',
      drawMarker: false,
      drawCircleMarker: false,
      drawPolyline: false,
      drawRectangle: false,
      drawCircle: false,
      drawText: false,
      drawPolygon: true,
      editMode: true,
      dragMode: false,
      cutPolygon: false,
      removalMode: true,
      rotateMode: false,
    })

    const onCreate = (e: unknown) => {
      const evt = e as PmCreateEvent
      // Only one polygon per farm — remove previous if any
      if (drawnLayerRef.current && drawnLayerRef.current !== evt.layer) {
        map.removeLayer(drawnLayerRef.current)
      }
      drawnLayerRef.current = evt.layer
      attachEditHandlers(evt.layer)
      emit(evt.layer)
    }

    const onRemove = () => {
      drawnLayerRef.current = null
      emit(null)
    }

    map.on('pm:create', onCreate)
    map.on('pm:remove', onRemove)

    return () => {
      map.pm.removeControls()
      map.off('pm:create', onCreate)
      map.off('pm:remove', onRemove)
      if (drawnLayerRef.current) {
        map.removeLayer(drawnLayerRef.current)
        drawnLayerRef.current = null
      }
    }
    // Effect intentionally re-runs when readOnly OR the app language changes:
    // the initial polygon is rendered once at the current-language pass so it
    // does not flicker on every parent re-render during editing, but a language
    // toggle re-runs the effect so Geoman's toolbar labels re-render in the new
    // language. eslint-disable-next-line react-hooks/exhaustive-deps
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [readOnly, lang])

  return null
}

export function FarmDrawMap({ latitude, longitude, polygon, onChange, height = 400, readOnly = false }: FarmDrawMapProps) {
  const center: [number, number] =
    latitude != null && longitude != null ? [latitude, longitude] : THAILAND_CENTER
  const zoom = latitude != null && longitude != null ? 15 : DEFAULT_ZOOM

  return (
    <div style={{ height, borderRadius: 6, overflow: 'hidden', border: '1px solid #E9ECEF' }}>
      <MapContainer center={center} zoom={zoom} style={{ height: '100%', width: '100%' }}>
        <TileLayer
          attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>'
          url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png"
        />
        <DrawControl polygon={polygon} onChange={onChange} readOnly={readOnly} />
      </MapContainer>
    </div>
  )
}

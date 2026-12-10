import { useEffect, useState } from "react"
import { fetchJson } from "./fetchJson.js"

// coverRequests holds one request per cube, so the sidebar, the cube home and
// the welcome page share a single fetch of each cube's cover.
const coverRequests = new Map()

// requestCover returns the cube's cover request, starting it on first use. A
// failed request is forgotten so a later visit can try again.
function requestCover(cube) {
  if (!coverRequests.has(cube)) {
    const request = fetchJson(`/api/${cube}/cover`).catch(err => {
      coverRequests.delete(cube)
      throw err
    })
    coverRequests.set(cube, request)
  }
  return coverRequests.get(cube)
}

// useCubeCover returns the cube's CubeCobra cover art: { image, artist, card }.
// It's undefined while loading, and null when the cube has no cover or the
// request failed, so callers can fall back to their plain look.
export function useCubeCover(cube) {
  const [cover, setCover] = useState(undefined)

  useEffect(() => {
    let stale = false
    setCover(undefined)
    requestCover(cube)
      .then(found => {
        if (!stale) {
          setCover(found)
        }
      })
      .catch(() => {
        if (!stale) {
          setCover(null)
        }
      })
    return () => {
      stale = true
    }
  }, [cube])

  return cover
}

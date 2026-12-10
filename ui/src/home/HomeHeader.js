import React from "react"
import { Skeleton, Text, Title } from "@mantine/core"
import { useCubeCover } from "../utils/useCubeCover.js"

// coverCredit names the cover art's card and artist, like "Celestial Colonnade,
// art by Ann-Sophie De Steur". A card that couldn't be named leaves just the artist.
function coverCredit(cover, copy) {
  const byArtist = `${copy.artBy} ${cover.artist}`
  if (cover.card) {
    return `${cover.card}, ${byArtist}`
  }
  return byArtist.charAt(0).toUpperCase() + byArtist.slice(1)
}

// asSentence ends text with a period unless it already ends in punctuation.
function asSentence(text) {
  if (/[.!?]$/.test(text)) {
    return text
  }
  return `${text}.`
}

// HomeHeader is the cube home's title block: the cube's CubeCobra cover art when
// it has one, then its name, description, card count, and the art's credit.
export function HomeHeader({ cube, meta, cardCount, copy }) {
  const cover = useCubeCover(cube)
  if (!meta) {
    return <Skeleton height={28} width={320} radius="md" />
  }

  // The description and card count read as sentences, since a description
  // usually ends in its own period.
  const details = []
  if (meta.description) {
    details.push(asSentence(meta.description))
  }
  if (cardCount !== undefined) {
    details.push(`${cardCount} ${copy.cards}.`)
  }

  return (
    <div className="home-header">
      {cover && <img className="home-cover" src={cover.image} alt={cover.card || ""} />}
      <div className="home-header-text">
        <Title order={2} className="home-title">{meta.name}</Title>
        <Text className="home-subtitle">{details.join(" ")}</Text>
        {cover && <Text className="home-credit">{coverCredit(cover, copy)}</Text>}
      </div>
    </div>
  )
}

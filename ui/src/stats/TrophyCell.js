// A table cell counting a row's trophy decks, linking to them on the Decks page.

import React from "react"
import { Link } from "react-router-dom"
import { IconTrophy } from "@tabler/icons-react"
import { pageHrefWithMatch } from "../shell/paths.js"
import "./stats.css"

// trophyMatch is the Decks page filter for a row's trophy decks: the page's
// own filter, the row's term, and finish:trophy.
export function trophyMatch(filter, term) {
  return [filter, term, "finish:trophy"].filter(part => part && part.trim()).join(" ")
}

// TrophyCell shows a row's trophy count beside a small trophy icon. With a
// term and at least one trophy, the count links to those decks on the Decks
// page, keeping the stats page's filter and dates. nav carries the cube,
// dates, filter and the onMatch callback that sets a followed link's filter.
export function TrophyCell({ count, term, nav }) {
  const content = (
    <>
      <IconTrophy size={14} className="trophy-icon" aria-hidden="true" />
      {count}
    </>
  )

  // No trophies, or no deck filter that picks out this row, leaves nothing to link to.
  if (!count || !term || !nav) {
    return <td className="trophy-cell trophy-cell-empty">{content}</td>
  }

  const match = trophyMatch(nav.match, term)
  return (
    <td className="trophy-cell">
      <Link
        to={pageHrefWithMatch(nav.cube, "decks", match, nav.start, nav.end)}
        onClick={(e) => {
          e.stopPropagation()
          nav.onMatch(match)
        }}
        title="Show these trophy decks"
      >
        {content}
      </Link>
    </td>
  )
}

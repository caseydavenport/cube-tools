import React, { useState, useEffect, useMemo } from 'react';
import { ColorWidget } from "../stats/colors/ColorWidget.js";
import { ArchetypeWidget } from "../stats/archetypes/ArchetypeWidget.js";
import { COLOR_WORDS, ManaToggles } from "../components/ManaToggles.js";
import { DeckWidget } from "../stats/deckstats/DeckWidget.js";
import { CardWidget } from "../stats/cards/CardWidget.js";
import { useStatsFilters, useStatsData } from "./StatsHooks.js";
import { isAnonymous } from "../utils/Players.js"
import { useNavigate } from "react-router-dom"
import { useCube } from "../contexts/CubeContext.js"
import { cardPageHref } from "../shell/paths.js"
import { useCubeInfo } from "../utils/useCubeWritable.js"
import { StatsToolbar } from "../stats/StatsToolbar.js"
import { StatsSettings } from "../stats/StatsSettings.js"
import { noDecksMatch } from "../stats/statsSummary.js"
import { EmptyState } from "../components/kit/EmptyState.js"
import { LoadFailedNotice } from "../stats/LoadFailedNotice.js"
import { COLORS_COPY } from "../stats/colors/copy.js"
import { matchWithDeckColors } from "../stats/statsUrls.js"
import { CheckboxesToColors } from "../utils/Utils.js"

// COPY holds the text the stats pages add around their widgets: page titles,
// the toolbar, and its settings.
const COPY = {
  titles: {
    cards: "Cards",
    colors: "Colors",
    types: "Archetypes",
    deckstats: "Deck stats",
  },
  filterPlaceholder: "Filter decks",
  refresh: "Refresh",
  settings: "Settings",
  bucketSize: "Bucket size",
  draftSize: "Draft size",
  winConfidence: "Win % confidence",
  drafts: "drafts",
  decks: "decks",
  players: "players",
  matches: "matches",
  games: "games",
  colorStats: "Color stats",
  noMatchingDecks: "No decks match this filter",
  loadFailed: "Some of this page's data didn't load.",
  retry: "Try again",
}

// StatsViewer displays stats spanning the selected drafts. props.view picks
// which page to show; each one sits under the shared stats toolbar and is told
// what data the cube has (info), so it can hide what the cube can't fill.
export function StatsViewer(props) {
  const cubeID = useCube();
  const info = useCubeInfo(cubeID);
  const navigate = useNavigate();
  const [refresh, setRefresh] = useState(1);
  const triggerRefresh = () => setRefresh(prev => prev + 1);

  // Global deck filter (debounced)
  const [typingStr, setTypingStr] = useState(props.matchStr || "");
  const [debouncedMatchStr, setDebouncedMatchStr] = useState(props.matchStr || "");

  // Local card filter (for specific widgets like Cards)
  const [localMatchStr, setLocalMatchStr] = useState("");

  useEffect(() => {
    const timer = setTimeout(() => {
      setDebouncedMatchStr(typingStr);
      if (props.onMatchUpdated) {
        props.onMatchUpdated({ target: { value: typingStr } });
      }
    }, 300); // 300ms debounce delay
    return () => clearTimeout(timer);
  }, [typingStr]);

  // Pass debounced matchStr to the data hook instead of the raw props.
  const debouncedProps = useMemo(() => ({
    ...props,
    matchStr: debouncedMatchStr,
  }), [props.startDate, props.endDate, props.onStartSelected, props.onEndSelected, debouncedMatchStr]);

  const filters = useStatsFilters();
  const data = useStatsData(filters, debouncedProps, refresh, props.view, localMatchStr);

  const {
    decks, decksLoaded, cube, archetypeMatchups, cardData, cardSearch,
    colorMatchupData, colorsPlayedData, colorMethodsData, colorHistoryData,
    parsed, graphData, failed, deckCharts,
  } = data;

  // Destructure filter setters for the SelectorBar and Widgets
  const {
    bucketSize,
    manaValue, setManaValue, selectedBucket, setSelectedBucket, colorTypeSelection, setColorTypeSelection,
    colorSortBy, setColorSortBy, colorMode, setColorMode, colorMirrors, setColorMirrors, colorSmoothness, setColorSmoothness, colorCheckboxes, setColorCheckboxes,
    cardWidgetSelection, setCardWidgetSelection, minDrafts, setMinDrafts, minGames, setMinGames,
    winConfidence, setWinConfidence,
    minPlayers, setMinPlayers, maxPlayers, setMaxPlayers, selectedCard, setSelectedCard,
    popularityFilter, setPopularityFilter, cardWidgetColorSelection, setCardWidgetColorSelection,
    cardWidgetSortBy, setCardWidgetSortBy, cardWidgetSortInvert, setCardWidgetSortInvert, cardXAxis, setCardXAxis, cardYAxis, setCardYAxis,
    deckXAxis, setDeckXAxis, deckYAxis, setDeckYAxis,
    sortBy, setSortBy,
  } = filters;

  // toggleDeckColor flips one color of the deck color filter, whose flags
  // are in WUBRG order.
  function toggleDeckColor(color) {
    const index = "WUBRG".indexOf(color)
    const updated = [...colorCheckboxes]
    updated[index] = !updated[index]
    setColorCheckboxes(updated)
  }

  // trophyNav is what a table's trophy link needs: the cube, dates, the
  // filter its numbers were computed with, and how to set a followed link's
  // filter. The archetype stats also add the color checkboxes as dc: terms.
  const trophyNav = {
    cube: cubeID, start: props.startDate, end: props.endDate, match: debouncedMatchStr, onMatch: props.onLinkMatch,
  }
  const archetypeTrophyNav = { ...trophyNav, match: matchWithDeckColors(debouncedMatchStr, CheckboxesToColors(colorCheckboxes)) }

  const playerNames = useMemo(() => {
    let seen = new Set();
    for (let deck of decks) {
      if (deck.player && !isAnonymous(deck)) seen.add(deck.player);
    }
    return Array.from(seen).sort();
  }, [decks]);

  const archetypes = useMemo(() => {
    let seen = new Set();
    for (let deck of decks) {
      if (deck.macro_archetype) seen.add(deck.macro_archetype);
      if (deck.labels) {
        for (let label of deck.labels) {
          seen.add(label);
        }
      }
    }
    return Array.from(seen).sort();
  }, [decks]);

  // Only the widget for this page is rendered, and useStatsData loads only
  // the data this page reads.
  let widget = null
  if (props.view === "colors") {
    widget = (
      <ColorWidget
        info={info}
        copy={COPY}
        winConfidence={winConfidence}
        parsed={parsed}
        ddOpts={[
          { label: COLORS_COPY.widget.typeAny, value: "Any" },
          { label: COLORS_COPY.widget.typeMono, value: "Mono" },
          { label: COLORS_COPY.widget.typeDual, value: "Dual" },
          { label: COLORS_COPY.widget.typeTrio, value: "Trio" },
        ]}
        colorTypeSelection={colorTypeSelection}
        onSelected={(e) => setColorTypeSelection(e.target.value)}
        onBucketSelected={(e) => setSelectedBucket(e.target.value)}
        decks={parsed.filteredDecks}
        onHeaderClick={(e) => setColorSortBy(e.currentTarget.id)}
        colorSortBy={colorSortBy}
        bucketSize={bucketSize} colorMode={colorMode}
        onColorModeChanged={(e) => setColorMode(e.target.value)}
        colorMirrors={colorMirrors}
        onColorMirrorsChanged={(e) => setColorMirrors(e.target.value)}
        selectedBucket={selectedBucket}
        show={true}
        colorMatchupData={colorMatchupData}
        colorsPlayedData={colorsPlayedData}
        colorHistoryData={colorHistoryData}
        colorSmoothness={colorSmoothness}
        onColorSmoothnessChanged={setColorSmoothness}
        colorMethodsData={colorMethodsData}
        trophyNav={trophyNav}
      />
    )
  } else if (props.view === "types") {
    widget = (
      <ArchetypeWidget
        info={info}
        winConfidence={winConfidence}
        parsed={parsed} decks={decks} cubeID={cubeID} deckCharts={deckCharts}
        show={true} bucketSize={bucketSize} matchups={archetypeMatchups}
        dropdownSelection={colorTypeSelection}
        sortBy={sortBy} onHeaderClick={(e) => setSortBy(e.currentTarget.id)}
        trophyNav={archetypeTrophyNav}
      />
    )
  } else if (props.view === "cards") {
    widget = (
      <CardWidget
        info={info}
        parsed={parsed} matchStr={debouncedMatchStr} startDate={props.startDate} endDate={props.endDate}
        cardData={cardData}
        decks={parsed.filteredDecks} dropdownSelection={cardWidgetSelection}
        cardSearch={cardSearch}
        popularityFilter={popularityFilter} onPopularityFilterSelected={(e) => setPopularityFilter(e.target.value)}
        onSelected={(e) => setCardWidgetSelection(e.target.value)}
        onCardSelected={(e) => navigate(cardPageHref(cubeID, e.currentTarget.id))}
        trophyNav={trophyNav}
        selectedCard={selectedCard}
        colorSelection={cardWidgetColorSelection} onColorSelected={(e) => setCardWidgetColorSelection(e.target.value)}
        minDrafts={minDrafts} onMinDraftsSelected={(e) => setMinDrafts(e.target.value)}
        minGames={minGames} onMinGamesSelected={(e) => setMinGames(e.target.value)}
        winConfidence={winConfidence} onWinConfidenceSelected={(e) => setWinConfidence(e.target.value)}
        minPlayers={minPlayers} maxPlayers={maxPlayers} onMinPlayersSelected={(e) => setMinPlayers(e.target.value)}
        onMaxPlayersSelected={(e) => setMaxPlayers(e.target.value)}
        onHeaderClick={(e) => {
          const id = e.currentTarget.id
          if (id === cardWidgetSortBy) {
            setCardWidgetSortInvert(v => !v)
          } else {
            setCardWidgetSortBy(id)
            setCardWidgetSortInvert(false)
          }
        }}
        manaValue={manaValue} onManaValueSelected={(e) => setManaValue(e.target.value)}
        sortBy={cardWidgetSortBy} sortInvert={cardWidgetSortInvert} bucketSize={bucketSize} cube={cube}
        xAxis={cardXAxis} yAxis={cardYAxis} onXAxisSelected={(e) => setCardXAxis(e.target.value)}
        onYAxisSelected={(e) => setCardYAxis(e.target.value)}
        show={true}
        localMatchStr={localMatchStr}
        onLocalMatchUpdated={(e) => setLocalMatchStr(e.target.value)}
        cardNames={cube.cards.map(c => c.name)}
      />
    )
  } else if (props.view === "deckstats") {
    widget = (
      <DeckWidget
        info={info}
        parsed={parsed} graphData={graphData} decks={parsed.filteredDecks} show={true}
        deckCharts={deckCharts}
        xAxis={deckXAxis} yAxis={deckYAxis} onXAxisSelected={(e) => setDeckXAxis(e.target.value)}
        onYAxisSelected={(e) => setDeckYAxis(e.target.value)}
      />
    )
  }

  // The Archetypes page filters its decks by color from the toolbar, beside
  // the deck filter.
  let toolbarFilters = null
  if (props.view === "types") {
    toolbarFilters = (
      <ManaToggles
        label="Deck colors"
        selected={[..."WUBRG"].filter((color, i) => colorCheckboxes[i])}
        onToggle={toggleDeckColor}
        tip={color => `Only decks that play ${COLOR_WORDS[color]}`}
      />
    )
  }

  let noMatches = null
  if (noDecksMatch(props.view, decksLoaded, parsed.filteredDecks)) {
    noMatches = <EmptyState>{COPY.noMatchingDecks}</EmptyState>
  }

  return (
    <div id="root" className="stats-root">
      <StatsToolbar
        title={COPY.titles[props.view]}
        props={props}
        filter={typingStr}
        onFilterChange={(e) => setTypingStr(e.target.value)}
        extraFilters={toolbarFilters}
        settings={<StatsSettings filters={filters} info={info} copy={COPY} />}
        onRefresh={triggerRefresh}
        decks={parsed.filteredDecks || []}
        filterSuggestions={{ cardNames: cube.cards.map(c => c.name), playerNames, archetypes }}
        copy={COPY}
      />

      <div id="widgets" className="house-for-widgets">
        <LoadFailedNotice failed={failed} onRetry={triggerRefresh} copy={COPY} />
        {noMatches}
        {widget}
      </div>
    </div>
  );
}

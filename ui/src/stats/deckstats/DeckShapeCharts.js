// The Deck stats pie of how many colors decks play.

import React from 'react'
import { Pie } from 'react-chartjs-2'
import { seriesColor, withAlpha } from "../../theme/chartTheme.js"
import { DECKSTATS_COPY } from "./copy.js"
import "../stats.css"

// NumColorsPieChart splits the decks by how many colors each plays.
export function NumColorsPieChart(input) {
  let title = DECKSTATS_COPY.shapeCharts.pieTitle
  let graphData = [0, 0, 0, 0, 0]
  let labels = ["1", "2", "3", "4", "5"]

  // Go through each deck, and count the number of colors, incrementing
  // the corresponding data entry.
  for (let deck of input.decks) {
    if (deck.colors.length == 0) {
      continue
    }
    let idx = deck.colors.length - 1
    graphData[idx] += 1
  }

  let data = {
    labels: labels,
    datasets: [
      {
        label: title,
        data: graphData,
        backgroundColor: graphData.map((_, i) => withAlpha(seriesColor(i), 0.35)),
        borderColor: graphData.map((_, i) => seriesColor(i)),
        borderWidth: 1,
      },
    ],
  };

  const options = {
    responsive: true,
    maintainAspectRatio: false,
    plugins: {
      title: {
        display: true,
        text: title,
        font: {
          size: "16pt",
        },
      },
      legend: {
        labels: {
          font: {
            size: "16pt",
          },
        },
      },
    },
  };

  return (
    <div className="stats-widget-chart">
      <Pie height={"300px"} width={"300px"} options={options} data={data} />
    </div>
  );
}

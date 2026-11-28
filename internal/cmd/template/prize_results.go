package template

import (
	"fmt"
	"strings"

	"github.com/charmingruby/alomobot/internal/core/prize"
	"github.com/charmingruby/alomobot/internal/format"
)

func PrizeResults(c prize.Catalog, results ...prize.Result) string {
	const (
		headingPattern   = "🎁 Prizes from **%s**!\n\n"
		placementPattern = "🎁 Prizes from **%s** for **%s**!\n\n"
	)

	var content strings.Builder

	if len(results) != 1 {
		fmt.Fprintf(&content, headingPattern, c.String())
	}

	for _, result := range results {
		label := result.Placement.String() + " place"
		if result.Player != "" {
			label += " — " + result.Player
		}

		if len(results) == 1 {
			fmt.Fprintf(&content, placementPattern, c.String(), label)
		} else {
			medal := map[prize.Placement]string{
				prize.FirstPlace:  "🥇",
				prize.SecondPlace: "🥈",
				prize.ThirdPlace:  "🥉",
			}[result.Placement]

			if result.Player != "" {
				fmt.Fprintf(&content, "%s **%s**\n", medal, result.Player)
			} else {
				fmt.Fprintf(&content, "%s\n", medal)
			}
		}

		count := len(result.Guaranteed) + len(result.Choices) + len(result.Spins)
		if count == 0 {
			continue
		}

		fmt.Fprintf(&content, "**Draws** (%d)\n", count)

		index := 1
		for _, award := range result.Guaranteed {
			fmt.Fprintf(&content, "%s %s • **Guaranteed**\n",
				format.Number(index), award.Render())
			index++
		}

		for _, choice := range result.Choices {
			fmt.Fprintf(&content, "%s **%s** • **Guaranteed**\n\u2003\u00a0\u00a0\u00a0↳ Choose one: %s\n",
				format.Number(index), choice.Name, strings.Join(choice.Entries, ", "))
			index++
		}

		for _, award := range result.Spins {
			fmt.Fprintf(&content, "%s %s\n", format.Number(index), award.Render())
			index++
		}

		content.WriteString("\n")
	}

	return content.String()
}

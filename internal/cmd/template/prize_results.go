package template

import (
	"fmt"
	"strings"

	"github.com/charmingruby/alomobot/internal/core/prize"
	"github.com/charmingruby/alomobot/internal/format"
)

func PrizeResults(c prize.Catalog, results ...prize.Result) string {
	const headingPattern = "# Tournament prizes\nCatalog: `%s` · Version: `%s`\n" +
		"Stateless draw: repeating this command generates new results. Delivery is manual.\n\n"

	var content strings.Builder

	fmt.Fprintf(&content, headingPattern, c.ID, c.Version)

	for _, result := range results {
		label := format.Capitalize(result.Placement.String())
		if result.Player != "" {
			label += " — " + result.Player
		}

		fmt.Fprintf(&content, "## %s\n", label)

		for _, award := range result.Guaranteed {
			fmt.Fprintf(&content, "**Guaranteed Choice/Reward**\n%s\n\n", award.Render())
		}

		for _, choice := range result.Choices {
			options := make([]string, 0, len(choice.Entries))

			for _, entry := range choice.Entries {
				options = append(options, fmt.Sprintf("`%s`", entry))
			}

			fmt.Fprintf(&content, "**Guaranteed: %s — not chosen**\nChoose one: %s.\n"+
				"No choice has been saved. Supply `choice` when requesting the prize.\n\n",
				choice.Name, strings.Join(options, ", "))
		}

		for i, award := range result.Spins {
			fmt.Fprintf(&content, "**Draw %d**\n%s\n\n", i+1, award.Render())
		}
	}

	return content.String()
}

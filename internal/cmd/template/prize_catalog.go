package template

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/charmingruby/alomobot/internal/core/prize"
	"github.com/charmingruby/alomobot/internal/format"
)

func PrizeCatalog(c prize.Catalog) string {
	const headingPattern = "# %s\nCatalog: `%s` · Version: `%s`\n" +
		"All prizes and guaranteed choices are restricted to this catalog.\n" +
		"Draws are free. No state is kept; repeating a command draws again.\n\n"

	var content strings.Builder

	fmt.Fprintf(&content, headingPattern, c.String(), c.ID, c.Version)
	content.WriteString("## Podium\n")

	for _, placement := range []prize.Placement{prize.FirstPlace, prize.SecondPlace, prize.ThirdPlace} {
		rule := c.PodiumRules[placement]
		fmt.Fprintf(&content, "**%s:** %d draws", format.Capitalize(placement.String()), rule.Spins)

		for _, id := range rule.GuaranteedRewards {
			fmt.Fprintf(&content, " + `%s`", id)
		}

		content.WriteByte('\n')
	}

	content.WriteString("\n## Pools\nEqual chance per option within each pool.\n")

	for _, id := range slices.Sorted(maps.Keys(c.Pools)) {
		fmt.Fprintf(&content, "**%s**: %s\n",
			format.Capitalize(string(id)), strings.Join(c.Pools[id], ", "))
	}

	content.WriteString("\n## Rewards and odds\nOdds are first / second / third; — means unavailable.\n")

	for _, reward := range c.Rewards {
		odds := make([]string, 3)

		for i, placement := range []prize.Placement{prize.FirstPlace, prize.SecondPlace, prize.ThirdPlace} {
			odds[i] = "—"
			if chance, ok := reward.Chances[placement]; ok {
				odds[i] = strconv.FormatFloat(chance, 'f', -1, 64) + "%"
			}
		}

		fmt.Fprintf(&content, "**%s** (`%s`)\n%s · pool `%s` · eligible %v · %s\n",
			reward.Name, reward.ID, reward.Selection, reward.Pool, reward.EligiblePlacements, strings.Join(odds, " / "))

		if reward.Type == prize.TypeItem {
			fmt.Fprintf(&content, "%d item, no bundle.\n", reward.Attributes.Quantity)
		} else {
			fmt.Fprintln(&content, reward.Attributes.Render())
		}

		content.WriteByte('\n')
	}

	return content.String()
}

package template

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/charmingruby/alomobot/internal/core/prize"
	"github.com/charmingruby/alomobot/internal/format"
)

func PrizeCatalog(c prize.Catalog) string {
	const headingPattern = "🎁 Prize catalog from **%s**!\n\n"

	var content strings.Builder

	fmt.Fprintf(&content, headingPattern, c.String())
	content.WriteString("**Podium**\n")

	for _, placement := range []prize.Placement{prize.FirstPlace, prize.SecondPlace, prize.ThirdPlace} {
		rule := c.PodiumRules[placement]
		fmt.Fprintf(&content, "**%s:** %d draws", placement.String(), rule.Spins)

		for _, id := range rule.GuaranteedRewards {
			index := slices.IndexFunc(c.Rewards, func(reward prize.Reward) bool {
				return reward.ID == id
			})

			reward := c.Rewards[index]
			fmt.Fprintf(&content, " + %s", reward.Name)

			if reward.Selection == prize.SelectionChoice {
				content.WriteString(" (choice)")
			}
		}

		content.WriteByte('\n')
	}

	fmt.Fprintf(&content, "\n**Prizes (%d)**\n", len(c.Rewards))

	for i, reward := range c.Rewards {
		odds := []string{"—", "—", "—"}

		for j, placement := range []prize.Placement{prize.FirstPlace, prize.SecondPlace, prize.ThirdPlace} {
			if chance, ok := reward.Chances[placement]; ok {
				odds[j] = strconv.FormatFloat(chance, 'f', -1, 64) + "%"
			}
		}

		details := fmt.Sprintf("`%s`", strings.Join(odds, " / "))

		if reward.Selection == prize.SelectionChoice {
			var placements []string

			for _, placement := range []prize.Placement{prize.FirstPlace, prize.SecondPlace, prize.ThirdPlace} {
				if slices.Contains(c.PodiumRules[placement].GuaranteedRewards, reward.ID) {
					placements = append(placements, placement.String())
				}
			}

			details = "Guaranteed choice for " + strings.Join(placements, " / ")
		}

		name := reward.Name
		if reward.Type == prize.TypeItem && reward.Attributes.Quantity > 1 {
			name = fmt.Sprintf("%dx %s", reward.Attributes.Quantity, name)
		}

		entries := make([]string, 0, len(c.Pools[reward.Pool]))

		for _, entry := range c.Pools[reward.Pool] {
			if quantity := c.ItemQuantities[entry]; reward.Type == prize.TypeItem && quantity > 0 {
				entry = fmt.Sprintf("%dx %s", quantity, entry)
			}

			entries = append(entries, entry)
		}

		fmt.Fprintf(&content, "%s **%s** • %s\n\u2003\u00a0\u00a0\u00a0↳ %s\n",
			format.Number(i+1), name, details, strings.Join(entries, ", "))
	}

	return content.String()
}

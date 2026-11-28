# Tournament prizes

Prize commands are stateless: they read a versioned catalog, resolve rewards and
reply. They do not register events, remember podiums, track balances, save
history, prevent repeated draws or deliver anything to Cobbleverse.

All draws are free tournament rewards, not purchases or wagers.

## Commands

```text
/prize catalog
/prize podium first:Ana second:Bruno third:Carla choice:Scizor
/prize roll placement:1 player:Ana choice:Rotom-Wash
/prize roll placement:2 player:Bruno
/prize roll placement:3 player:Carla
```

All commands accept an optional registered `catalog` ID. The default is
`Starter`. Discord offers registered catalogs as choices. Responses
identify both catalog ID and version.

`podium` draws all three placements' rewards in one response; it does not
register a podium or save an event. `roll` resolves one placement's full
allocation, not an arbitrary number of draws:

| Placement | Allocation |
| --- | --- |
| First | One chosen shiny competitive Pokémon, plus two random rewards |
| Second | Two random rewards |
| Third | One random reward |

`choice` is a Pokémon name from the guaranteed reward's pool, not an
arbitrary species or reward ID. Only first place has a choice in the initial catalog.
Choices are case-insensitive: `Scizor`, `scizor` and `SCIZOR` select the same option.
An invalid choice is rejected before drawing any rewards. Podium names must be
nonempty and distinct (case-insensitive).

If `choice` is omitted for the champion, the response lists the available options
without randomly choosing the guaranteed Pokémon. The two random rewards are
still drawn. No pending choice is saved. Decide the choice before running the
command if you want the entire allocation resolved together: rerunning `podium`
or `roll` with a choice generates new random rewards too.

Each draw returns exactly one item or Pokémon. Repeated results are allowed;
draws are independent and do not consume pool entries.

## Initial catalog

Configuration:
`internal/core/prize/catalog/starter_prize.go`.

Catalogs are Go definitions, not JSON files. Changing one requires rebuilding
and restarting the bot. To add a catalog:

1. Declare a typed `prize.CatalogID` constant in the `catalog` package.
2. Declare a catalog variable inside `internal/core/prize/catalog`, in its own
   snake_case Go file, following
   `StarterPrize` / `starterPrize` in `starter_prize.go`, like the existing Cups.
3. Register the variable in the `Catalogs` map in `catalog/catalog.go`.

Publish a new ID and version when changing a published catalog rather than
overwriting its identity. `FindCatalog` returns the registered catalog directly.
The engine treats this Go configuration as trusted and reads it without cloning
or validating its contents.

This is a starter catalog, not a verified Cobbleverse server economy. Before
using it for real championships, review species/forms, item names and actual
acquisition difficulty for your installed version. Catalog authors are responsible
for configuration consistency and game legality.

Select rewards that are difficult to obtain on your server. Farmable resources
should not be presented as rare just because of their names. Items that directly
grant legendary encounters should be considered carefully because ordinary
item rewards are available to all three placements.

| Random reward | First | Second | Third |
| --- | ---: | ---: | ---: |
| Item | 30% | 30% | 30% |
| Three perfect IVs and correct nature | 15% | 25% | 35% |
| Six perfect IVs and correct ability | 20% | 20% | 20% |
| Shiny, no other guarantees | 15% | 12% | 10% |
| Battle ready | 12% | 10% | 5% |
| Shiny battle ready | 6% | 3% | — |
| Legendary | 1.8% | — | — |
| Shiny legendary | 0.2% | — | — |

The guaranteed champion choice is separate from this table and uses the main,
nonlegendary pool.

## Configuration model

### Catalog

- `ID`, `Version`, `Name`: required metadata.
- `Pools`: reusable lists of items or Pokémon, keyed by `PoolID`.
- `Rewards`: reward definitions, including odds and eligibility.
- `PodiumRules`: number of draws and guaranteed rewards, keyed by `Placement`.

Each domain file keeps its types, constants and methods together, following
`booster/card.go`, `booster/set.go` and the Pokémon domain:

- `catalog.go`: catalog and pool identifiers, podium rules and prize drawing.
- `reward.go`: reward identifiers, types, selection modes, chances, definitions,
  preparation guarantees and selected awards, including their short `Render()`
  methods.
- `result.go`: placements, their `String()` method, placement results and
  outstanding choice options.

There are no generic `types.go` or `render.go` aggregation files.

Go checks struct fields and incompatible named types at compile time. Go enums
are conventions, not closed sets enforced by the language. The engine does not
add runtime validation of catalog metadata, attributes, references or odds.
Only request inputs, such as placement and the champion's choice, are checked.
Those checks happen in the draw flow, not in a separate `ValidateRequest` pass.
Inputs are used as supplied, without `TrimSpace` or other name normalization.

### Pools

Pools are plain, nonempty arrays of display names with capitalized initials:

```go
Pools: map[prize.PoolID][]string{
    prize.MainPool:      {"Garchomp", "Rotom-Wash", "Scizor"},
    prize.ItemsPool:     {"Ability Patch", "Gold Bottle Cap", "Master Ball"},
    prize.LegendaryPool: {"Zapdos", "Suicune", "Rayquaza"},
}
```

No per-option object, build, identifier or type is required. Items use normal
names such as `Gold Bottle Cap`, not `cobblemon:gold_bottle_cap`. The reward definition
declares whether it uses Pokémon or items. Every array entry has the same
probability within its pool. Forms use their full name, such as `Rotom-Wash`.
The pool is consumed as configured, without deduplication or normalization.

In the initial catalog, the three-IV, six-IV, battle-ready and shiny battle-ready
definitions all refer to `MainPool`. Adding a species there makes it available for
all four preparations, without duplicating lists. Shiny and guaranteed champion
choice also reuse it. Legendary definitions share a separate pool.

Items share one pool, with no rarity subdivisions, placement restrictions or
different per-item probabilities in the initial catalog.

### Reward definitions

Each definition has:

- `ID`, `Name`.
- `Type`: `TypePokemon` or `TypeItem`.
- `Selection`: `SelectionRandom` or `SelectionChoice`.
- `Pool`: typed pool identifier.
- `EligiblePlacements`: a slice of placement constants.
- `Attributes`: preparation guarantees, not a complete build.
- `Chances`: percentages keyed by placement constants for random draws.

```go
prize.RewardDefinition{
    ID:                 prize.ShinyCompetitiveReward,
    Name:               "Shiny Battle Ready",
    Type:               prize.TypePokemon,
    Selection:          prize.SelectionRandom,
    Pool:               prize.MainPool,
    EligiblePlacements: []prize.Placement{prize.FirstPlace, prize.SecondPlace},
    Attributes:         prize.Attributes{Shiny: true, BattleReady: true},
    Chances:            prize.Chances{prize.FirstPlace: 6, prize.SecondPlace: 3},
}
```

The draw uses `math/rand/v2`, like the other random operations in the project,
and consumes the configured floating-point percentages directly. Catalog authors
should configure odds totaling 100% per placement and only give odds to eligible
placements. The engine does not validate totals or redistribute probabilities.

Choice definitions do not have random-draw odds. They are referenced by
`GuaranteedRewards` in the podium rules. One chosen reward per placement is
supported. Guaranteed random rewards can also be configured.

#### Pokémon attributes

| Field | Meaning |
| --- | --- |
| `Shiny` | Whether the result is shiny |
| `PerfectIVs` | Number of perfect IVs promised, from 0 to 6; zero means no guarantee |
| `CorrectNature` | A suitable nature is guaranteed |
| `CorrectAbility` | A suitable ability is guaranteed |
| `EVsTrained` | EV training is guaranteed |
| `BattleReady` | Complete competitive preparation is guaranteed |

For a prepared Pokémon, only `BattleReady: true` is needed. A shiny prepared
Pokémon uses `Attributes{Shiny: true, BattleReady: true}`.

The bot does not require, generate or expose a full build, moveset, exact stats,
level or held item. Delivery supplies an appropriate preparation, including
build-specific zero IVs when needed. The response simply says **Battle Ready**.
Other tiers display only their guarantees, such as **3 Perfect IVs · Correct
Nature**. Missing guarantees are not additional promises.

#### Item attributes

The starter catalog uses `Attributes{Quantity: 1}`. The engine accepts the
configured quantity and attributes without further validation.

### Podium rules

Each placement defines `Spins` and `GuaranteedRewards`, a slice of `RewardID`
definition IDs. These rules are used directly from the catalog.

## Implementation

- `internal/core/prize`: types, weighted selection and short `Render()` methods
  for individual awards and attributes. The domain does not build complete
  command messages, import the registry or validate/clone its configuration.
- `internal/core/prize/catalog`: catalog variables, the registry and lookup.
- `internal/app/prize_catalog.go`, `roll_prize.go`, `podium_prize.go`: one use
  case per file. Each draw use case owns its filter and result
  type, like `OpenBoosterResult` and `DrawCardsResult`. `RollPrizeResult` returns
  the selected catalog and a single placement result; `PodiumPrizeResult` returns
  the selected catalog and the three placement results.
- Catalog lookup uses `catalog.FindCatalog`, like `set.FindSet`; missing catalogs
  return `app.ErrPrizeCatalogNotFound`. There is no catalog loading layer or
  generic `app/prize.go` result wrapper. Podium input errors use
  `app.ErrInvalidPrizePodium`.
- `internal/cmd/prize_catalog.go`, `roll_prize.go`, `podium_prize.go`: self-contained
  commands. Each file declares its parameters, handles errors and calls its
  template. There is no shared `internal/cmd/prize.go` helper.
- `internal/cmd/template/prize_catalog.go`, `prize_results.go`: complete command
  messages, including catalog sections, podium layout and draw results.
- `internal/format`: generic formatting utilities only, such as `Capitalize`.
  It contains no prize-specific presentation.

No database, external Pokémon API call or Cobbleverse integration is needed.
Results exist only in the command response; manual delivery must meet the
displayed preparation guarantees.

# Collection Statistics

> Charts, rankings and quality metrics of your collection.

## Overview

**Stats** opens a summary and expands into focused views. Wishlist coins and quick-capture drafts stay out of the collection figures.

| View | Route | Purpose |
|---|---|---|
| Summary | `/stats` | Summary cards, distributions, top coins and overview charts |
| Distribution | `/stats/distribution` | The collection by period (or era) and theme, as a heat map |
| Timeline | `/stats/timeline` | When each coin joined the collection |
| Map | `/stats/mint-map` | Mint geography for coins with a mapped mint |
| Health | `/stats/health` | Collection health score and what to fix |

## Summary

- **Summary cards** — coins owned, coins on the wish list, total value, total invested and ROI
- **Distributions** — by monetary system, theme, period (or era), material and grade, plus the top rulers. How the era is shown is chosen in Admin › Coin Properties: by default each country's period stands in its place («União Europeia (Euro) · Portugal»), the first 12 and then all, each opening its coins in the gallery; with *Show the era* it is the eras, and with *Hide the era* neither.
- **Price ranges** — how many coins fall in each value band, in the collection currency
- **Top coins** — the most valuable coins

## Health

A score from 0 to 100 and a grade (A–F) for the collection's coins and
banknotes (not the wishlist), weighted across four dimensions:

- **Metadata** (40%) — face value, country, monetary system, material,
  grade and, for a coin, its mint (a banknote has a printer instead); the
  theme is optional and not counted
- **Image coverage** (20%) — two photos or more count in full, one by half
- **Valuation freshness** (20%) — a value checked within 30 days counts in
  full, less as it ages; a value of unknown age (no date of when it was set,
  nor a purchase date) counts as one over six months old. A purchase date is
  not needed.
- **AI coverage** (20%) — an AI analysis of each side

While no AI provider is set up (Admin → AI), no item can have an AI analysis:
that dimension is left out and the others share its weight (metadata 50%,
images 25%, valuation 25%), and no analysis is asked for. Missing items are
named in the app's language.

Below the score, a list of what needs attention, with quick actions (edit metadata, upload images, run a valuation, run an AI analysis). Administrators see the health of every collection in **Administration → Health**.

## Map

Mints with coordinates appear on the map with the coins struck there. Global mint locations are managed in **Administration → Coin Properties**; your own in **Settings → Data**. The app comes with the modern mints (INCM in Lisbon, the Royal Mint, the Monnaie de Paris, the Royal Dutch Mint, Madrid, Rome and others, and the German and American mint-mark cities); the ancient ones earlier versions seeded were taken away. A coin whose mint is written and has no map location is linked to the one its mint names when it is saved: by name or alias, without the mint mark in brackets, or by the mint mark alone on a German (A Berlin, D Munich, F Stuttgart, G Karlsruhe, J Hamburg), American (P Philadelphia, D Denver, S San Francisco, W West Point), Swiss (B Berne), Spanish (M Madrid), Mexican (Mo) or Italian coin (R Rome). Coins with no map location are still placed by the map's own list of mints, the same one, from their mint text. Add the others in Settings → Data.

## API Endpoints

```
GET    /api/stats                     # Summary statistics
GET    /api/stats/distribution        # Distribution by era and theme (?by=period: by country and period)
GET    /api/stats/health              # Collection health
```

## Related Features

- [Coin Sets](coin-sets.md) — Per-set analytics and value trend
- [Collection Management](collection-management.md)

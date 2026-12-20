# Collection Statistics

> Charts, rankings and quality metrics of your collection.

## Overview

**Stats** opens a summary and expands into focused views. Wishlist coins and quick-capture drafts stay out of the collection figures.

| View | Route | Purpose |
|---|---|---|
| Summary | `/stats` | The whole collection, its coins and its banknotes, each in a tab: their numbers, highlights, condition and what they are made of; the coins' tab also their gold, silver and other materials, and how much of the euro coins the collection has (the old `/stats/distribution` address opens it) |
| Timeline | `/stats/timeline` | When each coin or banknote joined the collection, by month of purchase; one year of purchase can be chosen (`?kind=banknote&year=2025` keeps both, so coming back from an item finds the same view) |
| Map | `/stats/mint-map` | Mint geography for coins with a mapped mint |
| Health | `/stats/health` | Collection health score, what to fix, and **Complete data** (one tab for each thing many items lack: themes, monetary systems, mints, places on the map, face values, countries, materials, grades, photos and valuations; and what does not agree in an item) |

## Summary

Three tabs (all of it, its coins, its banknotes), the one chosen kept for the next visit. Each starts with shortcuts to the parts further down (Completion, Decades, Themes…; not the distribution, highlights and condition, just under them), each scrolling to its chart; a tab of two parts or fewer has none:

- **At a glance** — the pieces, value, money invested and countries; for the coins and the banknotes their distribution and highlights; then their condition
- **Precious metals and materials** — on the coins' tab, right after their condition: the fine gold and silver (from the Numista types' composition), the whole weight of those coins, and under them the coins' other materials, most first
- **What it is made of** — after the condition (on the coins' tab, after their metals and materials), every chart counting what the tab shows:
  - **Countries** — on the coins' tab only: how much of each country's catalogue the coins fill (the banknotes have none), the **decades** under it and, beside them, the **completion progress**: how much of the euro coins the collection has, the €2 commemoratives (whose ring opens their catalogue) and the circulation coins, year by year, of every country or of one. Of every country, the circulation coins count only those of the countries the collection has some of
  - **Decades** — the pieces by decade, as wide as their card (on the coins' tab, under the countries; on the banknotes', right under their condition)
  - **Monetary systems** — the most common, the others added up
  - **Themes** — until an item has one, a card in their place opens Health › **Complete data** at its themes (on the banknotes' tab too, until a banknote has one)
  - **Periods** (or eras) — how the era is shown is chosen in Admin › Coin Properties: by default each country's period stands in its place («União Europeia (Euro) · Portugal»), the first 8 and then all; with *Show the era* it is the eras, and with *Hide the era* neither
  - **Rulers** — the top rulers, every one on asking; not while the periods are shown, as their regimes («Segunda República») would repeat them
  - **Heat map** — the periods (or eras) by theme, never taller than the screen leaves it: as the euro grid, the rest scrolls inside, the themes kept on top and the rows' names on the left

  Each opens its pieces in their gallery: the banknotes' charts the banknote gallery (a period with its country, a ruler as a search).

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

The checklist also asks, as low items listed last, for the theme («Sem
tema») and, for a coin whose mint is written, for the mint's place on the
map («Casa da moeda fora do mapa»); neither changes the score, so a score
does not drop with an update, and a few mints are not on the map.

Each part of the score but the AI's has a link beside it («Corrigir metadados», «Adicionar fotos», «Atualizar valores») that opens **Complete data**, below, at the first tab of that part with something missing that lowers the score (the themes and the mints' places on the map do not count, so they open only when nothing else of the metadata is missing). Each item's own health page (`/coin/{id}/health`) lists what it lacks, the AI's analysis included, with a way to fix it. Administrators see the health of every collection in **Administration → Health**.

Below the score, **Complete data** («Completar dados») helps with what many coins and banknotes lack, to confirm at once: one tab for each thing the health check can find missing but the AI's analysis (without an AI provider that is never asked for). The themes, monetary systems and mints are always there; the others while some item lacks what they complete: the mints on the map, face values, countries, materials, grades, consistency (what does not agree), photos (none; obverse and reverse) and valuations (none; old). Each tab tells how many items lack it («Fotografias (344)»). The tabs go by part of the score: on a wider screen, «Metadados», «Imagens» and «Avaliação» (while more than one has tabs), then the tabs of the part shown; a part opens as its diagnosis link does. On a narrow screen, one menu lists every tab, by part. A tab's list is asked for when it is shown; once a tab applies something (or it is undone), the tabs are counted again and the score is read again. `/stats/health?complete=monetarySystems` (or any tab: `themes`, `mints`, `mintLocations`, `faceValues`, `countries`, `materials`, `grades`, `coherence`, `photos`, `photoSides`, `values`, `staleValues`) opens it at that tab; the addresses of the pages they had before, `/stats/themes` and `/stats/monetary-systems`, lead there.

## Map

Mints with coordinates appear on the map with the coins struck there. Global mint locations are managed in **Administration → Coin Properties**; your own in **Settings → Data**. The app comes with the modern mints (INCM in Lisbon, the Royal Mint, the Monnaie de Paris, the Royal Dutch Mint, Madrid, Rome and others, and the German and American mint-mark cities); the ancient ones earlier versions seeded were taken away. A coin whose mint is written and has no map location is linked to the one its mint names when it is saved: by name or alias, without the mint mark in brackets, or by the mint mark alone on a German (A Berlin, D Munich, F Stuttgart, G Karlsruhe, J Hamburg), American (P Philadelphia, D Denver, S San Francisco, W West Point), Swiss (B Berne), Spanish (M Madrid), Mexican (Mo), Italian (R Rome, BI Birmingham), French (A Paris, B Beaumont-le-Roger), Argentine (B, the Royal Mint) or Russian coin (L / Л / ЛМД St Petersburg, M / М / ММД Moscow), or by «State Mint» on a Romanian one (Bucharest); the country is a whole word of its name (a Belarusian coin's "L" is not Russian). The mints everyone has are named in Portuguese («Casa da Moeda da Áustria», «Casa da Moeda Real do Reino Unido»), with the names Numista writes them by ("Austrian Mint") among their aliases. Coins with no map location are still placed by the map's own list of mints, the same one, from their mint text. Add the others in Settings → Data.

## Complete data: themes

**Stats › Health › Complete data › Themes** proposes a theme for each coin and banknote of the collection that has none (the wishlist is left out), among Admin › Coin Properties' themes:

- **From the name** — the words of what it celebrates, after its face value ("Jogos Olímpicos" → Sport, "Castelo de Schwerin" → Architecture, "Tratado de Roma" → Europe, "Nascimento de…" → People), in Portuguese or English, whole words; a phrase weighs more than a word. Its country's name ("– Reino Unido") and the euro of its face value count for nothing. These come ticked.
- **From the description** — failing the name, the words of its sides' descriptions: weaker clues, folded away and unticked.

Each shows the words that gave the theme; its theme can be changed (which ticks it), a chip shows one suggested theme at a time, and **Apply** gives the ticked ones their themes at once (one bulk `theme` action per theme). Nothing is saved before. An admin's own theme is found by its name and its Portuguese name.

A coin or banknote added later with no theme gets the one its name tells when it is saved (from the form, Numista, the uCoin import, a quick capture or an identification; not the JSON import): only from the name, never from the descriptions, and only when one is found. A theme chosen stays.

## Complete data: monetary systems

**Stats › Health › Complete data › Monetary systems** proposes a monetary system for each coin and banknote of the collection that has none (the wishlist is left out), written as a coin stores it ("Euro", "Escudo (1911-2001)"):

- **From Numista** — the system of the Numista type the item is linked to, when the app keeps that type (as Admin › Complete from Numista reads it): no Numista request is made. These come ticked.
- **From the country and year** — the only system its country used in its year, among the collection's other items (those from Numista included; a system's years are read from its name, "(1911-2001)", or else from its items' years); failing that, the euro (a face value in euros, or a member of the euro area since it joined: 2002 for the first ones, Croatia 2023…) or Portugal's escudo (1911–2001). Unticked, to check. Two systems for the same country and year give no guess.

A list chooses one suggested system at a time, and **Apply** gives the ticked ones their systems at once (one bulk `monetarySystem` action per system). Nothing is saved before. Each tab's **Apply** can be undone from its toast, for 10 seconds (the suggestions come back).

## Complete data: mints

**Stats › Health › Complete data › Mints** proposes a mint for each coin of the collection that has none (not the banknotes, nor the wishlist), from what the app keeps of the Numista type it is linked to (no Numista request is made). Only what Numista tells for sure:

- **By the year's mint mark** — every Numista issue of the coin's year names the same mint: by its mark, a mint's name or alias on the map ("INCM") or a country's mark alone, as the map reads them ("B" on a Swiss coin, Berne), or the initials of one of the type's mints ("FM", the Franklin Mint); or in Numista's note on the issue ("Proof; Paris"), when it names one of the type's mints only. A year with an issue that names no mint, or another, gives nothing: a Maltese cent of 1977 may be the Franklin Mint's proof ("FM") or the Royal Mint's coin for circulation, with no mark; a German coin's year has its five mints.
- **By the Numista type** — failing that, the type's only mint.

Both come ticked. The mint is written the way the collection writes it (or by its Portuguese name, as the mints everyone has), with the mark the issues show, and «Fora do mapa» when the map does not have it. A list chooses one suggested mint at a time, and **Apply** gives the ticked ones their mints at once (one bulk `mint` action per mint, each coin linked to the mint location it names in its country), to undo from its toast for 10 seconds.

## Complete data: face values, countries, materials and mints on the map

**Face values**, **Countries** and **Materials** propose, for each coin and banknote of the collection that lacks it, what the Numista type it is linked to says, as the app keeps it (no Numista request is made): the type's face value, its issuer, or a coin's material from its composition (as Admin › Complete from Numista reads it; a banknote's paper is no coin's material, and a composition that is none of the app's materials gives nothing). **Mints on the map** proposes, for each coin whose mint is written but names no place on the map, the place its Numista type tells for sure, as the Mints tab does, when the map has it; applied, the mint is rewritten the way the collection writes it and linked to that place (the coin's own text is shown beside it). All come ticked; a list chooses one proposed value at a time, and **Apply** completes the ticked ones at once (one bulk `denomination`, `country`, `material` or `mint` action per value), to undo from its toast for 10 seconds. The items lacking it with no proposal are listed below the list, folded, each with a link to its edit page, to fix by hand (with the mint it has written, for the mints on the map). For the mints on the map, a coin whose mint is written as a mark («A», «(D)») gets the mint of its year's Numista issues with that mark, when they name one.

## Complete data: grades

**Grades** lists the coins and banknotes without a grade, by country (one at a time, or all), with their photos; **Split by face value** groups each country's by face value too, in the gallery filter's order (1, 2½, 10 Escudos). Nothing is proposed: the user ticks those in the same condition, chooses a grade (a coin's, BNC and PRF included; P when a banknote is ticked) and gives it to them at once (one bulk `grade` action), to undo from its toast. Numista prices each coin by its grade, so the valuations tabs leave out the coins without one and point here; once graded, those linked to Numista with no value or an old one can have their prices asked of Numista at once, from the bar below (as the valuations tabs ask them), and the valuations tabs are a click away.

## Complete data: photos

**Photos** lists the coins and banknotes with no photo, **Obverse and reverse** those with one only. For the ticked ones, one at a time, the app finds the official photos of the sides they have none of (the ECB's images of euro coins, a mint's photos of its collector coins, as on the coin's page) and then, unless unticked, the Numista catalogue's photos of their Numista type. With **See the photos before adding them** (on by default) they are shown first, all ticked: only those kept ticked are added, with **Add**. Each photo's author, licence and page are written in the coin's notes (Numista's photos are its members'). What was added shows under each coin, with its source, to check: a wrong photo can be taken away at once. When Numista does not give its photos (bot protection, which also keeps their previews out of some browsers), it is not asked again and only the official ones are looked for. **Choose photos**, on each coin, opens the photo search of its page: official sources, Numista, Wikimedia Commons, or the user's own photos.

With the photos seen first, **Wikimedia Commons' photos too** also looks on Wikimedia Commons for the sides still without a photo, by the item's country (in English, as Commons names its categories), face value and year: only files whose title or categories give its country and face value, and whose title gives its year (a category's years span other coins), never of another part of its country ("East Germany" for Germany), with its subject for a euro coin that has one; four at most, the best first, the Numista type read only from what the app keeps. None comes chosen: each shows its file name and a menu, **Leave out**, **Obverse** or **Reverse** (the sides the item has no photo of), and choosing a side leaves out any other photo chosen for it. Its author, licence and page go in the item's notes. Without the photos seen first, Commons is not looked at: its photos are anyone's, and a file's name only hints at its side.

## Complete data: valuations

**Valuations** lists the coins and banknotes without a value, **Old valuations** those valued more than 180 days ago (as the health check counts), each with Numista's price for its grade in the collection's currency when the app keeps a recent one (30 days). The others can be asked of Numista from the tab, 10 coins a request (up to two Numista requests each: the type's issues and the issue's prices), with a button to stop; asking stops when this month's requests are nearly spent, as the daily update of values does, and starts again next month. Coins without a grade Numista prices, or not linked to Numista, are left out and counted. **Apply** makes the ticked prices their current value: the value replaced stays in the coin's value history, and the same price marks the value as recent; the daily update does not check them again for 30 days. It can be undone from its toast for 10 seconds: each value, its date, its value history and the daily update's check go back as they were. When the daily update of values (Admin › Schedules) is off, the tabs say so: old values are then only renewed here; an administrator gets a link to switch it on.

With a Numista key set, the tabs say how many requests the app can still make to Numista this month before it pauses (each price takes one or two); none once paused.

A monetary system from Numista is always written by its Portuguese name: Numista names a currency in the language a type is read in ("Dollar (1858-date)" in English, "Dólar (1858-hoje)" in Portuguese), so the app learns each currency's Portuguese name from the types it keeps in Portuguese and uses it whatever the language a type was read in. A currency never read in Portuguese keeps its name, with "-hoje)" for "-date)" ("Rand (1961-hoje)"; Numista's Portuguese pages leave some names untranslated, "New Shekel (1986-hoje)"). The same holds in the forms' prefill from Numista and Admin › Complete from Numista.

## Complete data: consistency

**Consistency** («Coerência»), among the metadata's tabs, lists the coins and banknotes in which something surely does not agree, by country and name, each with what and a link to correct it on its edit page (nothing is changed from the tab):

- **A year still to come** — after next year (a coin of next year may be announced already).
- **A euro item before 1999** — its face value or monetary system is the euro.
- **A purchase date** more than a year before its year (a pre-order is a year at most), or still to come.
- **Its name** — the year right after the face value it starts with, or that face value, is not the item's ("5 francos 1993" with 50 Francos, or with 1992).
- **Its Numista type's years** — its year is before the first of the issues the app keeps of its type, or after the last when Numista would list it (two years before they were fetched), with the type's title and a link to it on Numista. A type with an undated issue (its year is a convention: the year of an event, of issue) or dated in another calendar (an Ottoman coin's AH year) is left out; a date on the coin and its year of striking both count ("1975 (76)").
- **Another item of its Numista type** with another face value or country, with a link to it.

No Numista request is made. The tab shows while some item has something to correct and does not count for the score; «Corrigir metadados» opens it when nothing else of the metadata is missing.

## API Endpoints

```
GET    /api/stats                     # Summary statistics
GET    /api/stats/distribution        # Distribution by era and theme (?by=period: by country and period)
GET    /api/stats/health              # Collection health
GET    /api/coins/theme-suggestions   # A theme for each item with none (nothing saved)
GET    /api/coins/monetary-system-suggestions  # A monetary system for each item with none (nothing saved)
GET    /api/coins/mint-suggestions    # A mint for each coin with none, from its Numista type and issues (nothing saved)
GET    /api/coins/data-suggestions?field=denomination|country|material|mintLocation|grade  # From the cached Numista types (nothing saved); grade: the items to grade
GET    /api/coins/photo-suggestions?kind=none|oneSide  # The items lacking photos
GET    /api/coins/coherence-checks    # What surely does not agree in the items (nothing changed)
POST   /api/coins/{id}/complete-photos  # The official photos, then Numista's, of the sides an item has none of (preview: only listed; commons: Wikimedia Commons' too)
GET    /api/coins/value-suggestions?kind=missing|stale  # Numista's price for each item's grade, as the app keeps it, and the requests left this month
POST   /api/coins/value-suggestions/fetch  # Ask Numista the prices of up to 10 items
POST   /api/coins/value-suggestions/apply  # Make Numista's prices the items' values (with undoKey, to undo)
POST   /api/coins/value-suggestions/undo   # Put back the values the last application replaced
```

## Related Features

- [Coin Sets](coin-sets.md) — Per-set analytics and value trend
- [Collection Management](collection-management.md)

# Collection Management

> Browse, filter, group, search and organize your coins and banknotes.

## Overview

The collection has three views:

- **Collection overview** (`/collection`) — totals, the releases (those out in the last twelve months and those due in the next three, a coin known by its year only as its list has it: the ECB's of this year and the last, a mint's from this year on, Numista's euro coins of this year and the countries outside the euro's of this year and the last; in the order they come out whatever the country: upcoming first, then the newest, the coins Numista knows only by year in the order it catalogued them; a country's coins of one series as one card that opens to show them; the ECB's in Portuguese when the app is, and a country's €2 coins of the year the ECB does not list yet from its mint's shop (Portugal's, France's, Austria's, the Vatican's) or from Numista, with the mint's photo when its shop sells it, even when the ECB lists others of that country and year (Portugal's Calouste Gulbenkian Foundation of 2026, beside its Rotary) once the shop or Numista names each of those it lists, versions (coloured, hologram) and usual series left out; outside the euro, the United Kingdom's new 50 pence and 2 pounds of base metal, sold uncirculated now that it no longer puts its commemoratives into circulation, with the Royal Mint's photo of each one's reverse; Canada's with the Royal Canadian Mint's photo of its roll's coin, with or without colour as the coin is, Russia's with the Bank of Russia's (the coin of the number Numista gives it in the bank's catalogue, or whose name its reverse reads), Hungary's with the Hungarian National Bank's (the only commemorative of its year and face value), Mexico's with Banco de México's (the World Cup's host cities by their names) and Australia's with the Royal Australian Mint's (by name, only the coins its "Check Your Change" page pictures alone on white, not those of two, of both sides or on a coloured background); among the euro countries' coins from Numista, Germany's with the Münze Deutschland shop's photo of its design (by its name, or the shop's only coin of its year, face value and metal), Spain's with the FNMT shop's (by its name in Spanish or English, the shop's Spanish words also read in English, as "CONSEJO DE ESTADO" for the Council of State, or the only coin of its kind; the side with the design, not the King's portrait), Slovakia's with its central bank's photo of the reverse (by name), Latvia's, Luxembourg's, Cyprus's, Slovenia's and Ireland's with their central banks' photos of the design (by name; Slovenia's only for the coin its picture shows, as the 3 euros of a series with gold and silver ones), and Croatia's 2 euros not yet in the ECB's list with its central bank's picture of both sides, Ireland's with its central bank shop's, Belgium's with the Royal Mint of Belgium's picture of both sides (its page on the FPS Finance site: a news item's picture of a coin alone, a PNG, never its photos of a launch, given the year and theme of the page's table of official coins); each mint read in the background once a week, and a coin it does not show, or that it cannot tell, shows none, as the other countries' do; each added to the collection with its Numista details, see [Numista Catalog Lookup](numista-integration.md#new-coins-from-the-releases)), the duplicates to trade (**Show in the gallery** opens the coin gallery, or the banknotes, with only them; **Share list** makes a file of them for other collectors, see [Sharing the Lists](wish-list.md#sharing-the-lists))
- **Coin gallery** (`/`) — every collection coin, with search, filters, grouping and select mode
- **Banknote gallery** (`/banknotes`) — the same for banknotes: **View by** **All banknotes** (one list, without groups, in the order chosen), or in groups by country (each with its flag, the first choice), monetary system, year or rarity, with how many in each; search, sort, country, **Face value** (as the coins' filter, below, when the banknotes have more than one; `/banknotes?denomination=1000 Escudos`), **Banknote type** (as Numista classifies it, when it says) and grid or list. The list has no presentation column

## Coin Gallery

### Search and filters

The search takes the first row; below it, every field has the same size, in equal columns:

- **Face value** — the collection's face values by unit, alphabetically (without case, accents or plural, irregular ones too: «1 Escudo» and «10 Escudos», «1 Penny» and «5 Pence», «1 Grosz» and «2 Groszy», «1 Dólar» and «5 Dólares» together), and in each unit by amount, the smallest first (1, 2, 2½, 5, 10, 20 Euro; «10.000 Reis» after «100 Reis»), with how many coins of each; a typed letter finds a unit («e» the first Escudo, «eu» the first Euro) and a number an amount, in the app's own menu (as the **Country** menu, below); one written in more than one way ("2 euro", "2 Euros", "10 cêntimos de euro" beside "10 cêntimos") is one choice, named as most of its coins write it, and keeps all of them. Each face value is kept in one spelling, coins and banknotes alike, its first letter a capital: at the start after the update that brought it, the items written in a way that only differs by case, accents, plural or fractions were given the way most write it ("2 euro" and "2 Euros" → "2 Euro"; the "de euro" of a cent stays), and since then every item that is saved (added, edited, imported or promoted from a draft) takes that spelling; a face value none of them has is kept as typed, a capital first
- **Sort** — recently updated, newest or oldest first, value (those without a value last, either way), random (the coins that lack data are listed in **Stats › Health**, not in the gallery). In groups (**View by**, in either gallery), the items of each group follow the order, and so do the groups: the group of the item that comes first in it comes first (with the highest value, the country of the dearest coin), but in **Last Updated**, where the groups keep their own order (countries alphabetically, years from the oldest…)
- **View by** — all coins, or grouped by country, period, monetary system, year, rarity or presentation. **Period** groups each country's coins by period, most recent first, as uCoin lists them: **Portugal · República Portuguesa 1986–2001**, **Portugal · União Europeia (Euro) 2002–2024**, **Reino Unido · Rainha Isabel II 1971–2008**, with the country's flag; a period whose name gives no years shows those of its coins, and coins without a period come last in their country (see [Period](coin-details.md#period)). A monetary system is named as Numista names its currency, with its dates (**Escudo (1911-2001)**, **Real (decimalizado, 1835-1910)**, so the réis of Portugal and the real of Brazil stay apart); every euro coin, whatever its country, is in **Euro**. Coins without one come last
- **Country** — each with its flag, in alphabetical order in the app's language ("África do Sul" with the A's), and *Extinct countries* (USSR, Yugoslavia, Ottoman Empire…) in its own alphabetical place among them, by its name («Países extintos» with the P's, after «Países Baixos»), in the coin and banknote galleries alike when the collection has any
- **Period** — once a country is chosen, its periods, the most recent first, with how many coins each has (**República Portuguesa 1986–2001 (48)**, **União Europeia (Euro) 2002–2024 (55)**); choosing another country starts the choice again. `GET /api/coins/periods?country=` lists them; `GET /api/coins?period=` filters by one
- **Coin type** — standard circulation, circulating commemorative or non-circulating, as Numista classifies it
- **Presentation** — loose, coincard, capsule…
- **Rarity**
- **Set** — shown when you have standard sets
- **Layout** — grid or list
- **Face** — obverse or reverse on the cards

Search covers the name, denomination, ruler, era, mint, inscriptions, notes and country.

The mint is kept in one spelling too, the way most of the collection's coins write it: "Imprensa Nacional - Casa da Moeda (INCM)" and "(incm)" are saved as "Imprensa Nacional - Casa da Moeda" (case, accents, punctuation and a mint mark in brackets at the end do not count; "Royal Mint (Tower Hill)" is another mint). A coin saved with its mint written and no map location is linked to the mint location it names (see [Statistics](statistics.md)). The mints everyone has are written by their Portuguese names: a coin saved with "Austrian Mint" (as Numista writes it) is saved with "Casa da Moeda da Áustria".

The coin form's mint is picked from a list grouped by country (each with its flag; your own mints first, «Desconhecida» at the top, «Criar nova casa da moeda…» at the end), with a box that finds one by its name, another name it goes by, its city or its country ("Lisboa", "Royal Mint", "Áustria").

A filter turned on from the collection overview (current or commemorative coins, only the duplicates to trade) shows as a chip above the gallery; its × removes it.

A coin or banknote offered to trade from the selection shows the trade icon beside its quantity. **Only on the trade list**, among the gallery's filters (coins and banknotes), shows every item on the trade list: held more than once, or offered to trade. **See in the gallery**, on the trade list, opens the gallery with that filter on (the banknotes' as `/banknotes?trade=true`).

The country's flag also shows in the titles of the view by country (coins, banknotes and set albums), and in the list layout of coins and banknotes alike. The flags are the system's emoji, so they need no download; Chrome and Edge on Windows show the two letters of the country code instead.

Countries that no longer exist have no emoji. Those that flew a living country's flag show its emoji everywhere: Czechoslovakia the Czech Republic's, the Ottoman Empire Turkey's, and colonies their mother country's (Portuguese India 🇵🇹, Dutch East Indies 🇳🇱, French West Africa 🇫🇷, British India 🇬🇧, British West Indies 🇬🇧, Belgian Congo 🇧🇪…); a part of a country flies its country's (the Azores 🇵🇹, the Galápagos 🇪🇨, Easter Island 🇨🇱). Numista's names count whatever the browser calls the country: República Checa, Myanmar, Trinidade e Tobago, Congo, República Democrática do, Bahrein, Palestina and others have their flag in every browser, and the eurozone the European Union's. For the others (USSR, Yugoslavia, East Germany, Netherlands Antilles, French Indochina, Zaire, Rhodesia, South Vietnam, the German states and more) the app draws the flag, shown in the titles, the list and the galleries' **Country** menu. That menu is the app's own, not the browser's, so its options can show the drawings: it opens with a click or the arrow keys, moves with the arrows, Home and End, jumps to the first option that starts with a typed letter (or what is typed within half a second), chooses with Enter and closes with Escape. Opened by a click it takes the focus, which Safari does not give a button, so the letters typed then reach it. The new releases' country menu, in the row of filters, is the same menu, so a typed letter finds a country though its flag comes first. The other filters are the browser's own menus, which jump to a typed letter themselves.

Grouping by country fills in, once per browser session, the country of coins linked to Numista but saved without one.

### Select mode

Choose **Select coins** in the title bar (or **Select** in the installed app), pick coins, then:

- **Add to set** — adds the selected coins to one of your standard sets
- **Delete** — deletes them, after confirmation

The banknotes have the same: **Select banknotes** on their page, then **Select all** or one by one, **Add to set** or **Delete**.

### Random sort

Random sort uses a seed kept in `sessionStorage` (`coins:randomSeed`), so pagination stays stable within a session. Choosing Random again reshuffles; in the installed app, coming back after a while reshuffles too.

### Mobile and installed app

- Swipe gallery for browsing on phones, with the position kept across navigation
- Pull to refresh
- The filters open from a menu, full width

## How to Access

1. After signing in, the coin gallery opens
2. Use the search and the filters above the gallery
3. Click a coin card to open its details

## API Reference

```
GET    /api/coins                 # List coins (filters below)
POST   /api/coins                 # Create a coin
GET    /api/coins/:id             # Coin details
PUT    /api/coins/:id             # Update a coin
DELETE /api/coins/:id             # Delete a coin
POST   /api/coins/bulk            # Bulk actions: set, delete, export, grade, theme, rarity, presentation, monetarySystem, mint, denomination, country, material, trade
POST   /api/coins/bulk/undo       # Puts back what the last bulk change (its undoKey) replaced
GET    /api/coins/ids             # The ids of every coin the list's filters keep (to select a whole search)
GET    /api/coins/monetary-system-suggestions  # A monetary system for each item with none (nothing saved)
GET    /api/coins/mint-suggestions    # A mint for each coin with none, from its Numista type and issues (nothing saved)
GET    /api/coins/denominations   # Face values with their counts
GET    /api/coins/themes          # Themes with their counts
GET    /api/coins/countries       # Countries with their counts
```

### Query parameters of `GET /api/coins`

- `kind` — `coin` or `banknote`
- `search` — full-text search
- `denomination`, `country`, `extinct`, `presentation`, `rarity`
- `circulation`, `commemorative`, `classification`
- `theme`, `era` (and `category`, no longer shown); a coin added with no theme gets the one its name tells (see [Statistics](statistics.md#suggest-themes))
- `set` — a set ID
- `repeated` — only coins held more than once
- `trade` — only coins on the trade list: held more than once, or offered to trade (`forTrade`)
- `wishlist` — `true` for the wish list, `false` for the collection
- `sort`, `order`, `seed` — sorting
- `page`, `limit` — pagination (up to 100 per page)

The complete list is in [`docs/openapi.json`](../openapi.json).

## See Also

- [Coin Details](coin-details.md) — The full record of each coin
- [Coin Sets](coin-sets.md) — Organize coins into sets
- [Bulk Operations](bulk-operations.md) — Select mode
- [Collection Statistics](statistics.md) — Analyze your collection

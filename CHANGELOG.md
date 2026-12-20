# Changelog

Each version's section is its release notes: the release workflow publishes
it on GitHub, and **Admin → Updates** shows it to the apps that can update.
Versions follow [Semantic Versioning](https://semver.org).

## [1.12.0] - 2026-12-20

### Added

- **Estatísticas › Saúde › Completar dados** has a tab for each other
  thing «Tudo o que falta» lists, the AI's analysis aside: «Casas da moeda
  no mapa», «Valores faciais», «Países», «Materiais», «Estados de
  conservação», «Fotografias», «Anverso e reverso», «Avaliações» and
  «Avaliações desatualizadas». Each shows while some item lacks it, with
  how many do («Fotografias (344)»). The tabs go by part of the score:
  «Metadados», «Imagens» and «Avaliação», then that part's tabs; on a
  narrow screen one menu lists them all, by part. After a change, or its
  undoing, the tabs are counted again and the score is read again.
- Face values, countries and materials are proposed from the Numista type
  each item is linked to, as the app keeps it, with no Numista request;
  a mint written but on no place of the map gets the place its type tells
  for sure, a mint written as a mark («A», «(D)») by the issues of its
  year with that mark. «Aplicar» completes the ticked ones at once, to
  undo from its toast. The items with no proposal are listed under it,
  each with a link to its edit page.
- «Estados de conservação» lists the items without a grade by country,
  with their photos, or by country and face value («Separar por valor
  facial»), to tick those in the same condition and grade them at once.
  Once graded, those linked to Numista with no value or an old one can
  have their prices asked of Numista from there.
- «Fotografias» and «Anverso e reverso» find, for the ticked items, the
  official photos of the sides they have none of, then the Numista
  catalogue's, and show them first: only those kept ticked are added, with
  their author, licence and page in the item's notes. «Escolher
  fotografias», on each item, opens the photo search of its page (official
  sources, Numista, Wikimedia Commons or the user's own).
- With «Ver as fotografias antes de as juntar», «Fotografias» and «Anverso
  e reverso» can also look on Wikimedia Commons («Também fotografias da
  Wikimedia Commons»), for the sides still without a photo: only files
  that give the item's country and face value, and its year in their
  name, never of another part of the country (East Germany's for
  Germany's), four at most. None comes chosen: each has a menu, «Não
  juntar», «Anverso» or «Reverso», and one photo per side is kept. Its
  author, licence and page go in the item's notes.
- **Completar dados › Coerência**, among the metadata's tabs, lists what
  surely does not agree in an item, with a link to correct it: a year
  still to come; a euro item before 1999; a purchase date more than a year
  before its year, or still to come; a name whose year or face value is
  not the item's; a year outside the issues the app keeps of its Numista
  type (types with undated issues or dated in another calendar are left
  out); another item of its Numista type with another face value or
  country. It shows while some item has something to correct, and does
  not count for the score.
- «Avaliações» and «Avaliações desatualizadas» say how many Numista
  requests the app can still make this month, each price taking one or
  two.
- «Avaliações» and «Avaliações desatualizadas» give Numista's price for
  each coin's grade when the app keeps a recent one, and ask Numista the
  others 10 at a time, stopping when this month's requests are nearly
  spent. «Aplicar» makes the ticked prices their values, to undo from its
  toast (the value, its date and history go back as they were). When the
  daily update of values is off, the tabs say so, with a link to
  Administração › Agendamentos for an administrator.
- The banknote gallery has the face value filter of the coin gallery.
- **Cronologia da coleção** has a menu of the years of purchase, newest
  first, each with how many items were bought in it («2025 (12)»), to show
  one year only: its months and its totals (items, invested, value). The
  year and the coins or banknotes shown stay in the address, so coming back
  from an item finds the same view.
- The banknotes' tab of Estatísticas has the themes card, to propose
  themes, until a banknote has one, and shortcuts at its top.
- **API:** `GET /coins/data-suggestions`, `GET /coins/photo-suggestions`,
  `GET /coins/coherence-checks`, `POST /coins/{id}/complete-photos` (with
  `preview`, which only lists, and `commons`, Wikimedia Commons' photos
  too), `GET /coins/value-suggestions` (with `requestsLeft`) and
  `POST /coins/value-suggestions/fetch`, `/apply` and `/undo`;
  `POST /coins/bulk` takes the actions `denomination`, `country` and
  `material`.

### Changed

- The galleries' face value filter lists the face values by unit,
  alphabetically, then by amount (1, 2, 2½, 5, 10, 20 Euro together),
  irregular plurals included («1 Penny» and «5 Pence», «1 Grosz» and
  «2 Groszy»). A typed letter finds a unit, a number an amount.
- The country filter has «Países extintos» in its alphabetical place,
  after «Países Baixos», in the coin and banknote galleries.
- The new releases' country filter finds a country by a typed letter.
- The heat map is never taller than the screen: the rest scrolls inside,
  the themes kept on top and the rows' names on the left, as the euro grid.
- The diagnosis' links in Saúde («Corrigir metadados», «Adicionar fotos»,
  «Atualizar valores») open «Completar dados» at the first tab of that
  part with something missing that lowers the score: «Corrigir metadados»
  opens «Temas» or «Casas da moeda no mapa», which do not count, only when
  nothing else is missing. The AI's analyses have no link there: each
  item's page analyses it.

### Removed

- **Ações prioritárias** in Saúde, the list of the items to fix one at a
  time and its quick review: «Completar dados» fills the same fields, for
  many at once, and each item's own health page still lists what it lacks,
  with a way to fix it.

### Fixed

- In Safari, the country menu opened with a click ignored the letters
  typed to find a country.
- Escape in the galleries' country menu closed the whole filters panel;
  it closes the menu only.
- On a narrow screen, a tab opened by a link or an address («Completar
  dados» at «Avaliações») stayed past the edge of its row; the row now
  scrolls to it.

## [1.11.0] - 2026-12-18

### Added

- **Estatísticas › Saúde › Completar dados › Casas da moeda** proposes a
  mint for each coin of the collection that has none (not the banknotes,
  nor the wishlist), from the Numista type it is linked to, with no Numista
  request: the mint every issue of the coin's year names (by its mark, a
  mint's name or alias, or Numista's note on the issue), else the type's
  only mint. «Aplicar» gives the ticked ones their mints at once, to undo
  from its toast; «Casa da moeda em falta» in the health opens it.
  `GET /api/coins/mint-suggestions` gives the suggestions, and
  `POST /api/coins/bulk` takes the action `mint` (each coin linked to the
  mint location it names in its country).
- The new releases have the photos of more official sources. Outside the
  euro: the Royal Mint's (the United Kingdom's 50 pence and 2 pounds of
  base metal, now sold uncirculated, are in the list), the Royal Canadian
  Mint's, the Bank of Russia's, the Hungarian National Bank's, Banco de
  México's and the Royal Australian Mint's (only the coins it shows alone,
  on white). Among the euro countries' coins from Numista: the shops of
  Münze Deutschland and of Spain's FNMT, the central banks of Slovakia,
  Latvia, Luxembourg, Cyprus, Slovenia, Croatia and Ireland, and the Royal
  Mint of Belgium's pictures on the FPS Finance site. Each source is read
  in the background once a week; a coin it does not show, or that it cannot
  tell for sure, has no photo rather than another's.
- A country's €2 coin of the year that the ECB does not list yet comes from
  its mint's shop or from Numista, with its mint's photo, even when the ECB
  lists others of that country and year: Portugal's 2026 coin for the 70
  years of the Calouste Gulbenkian Foundation, with the INCM's photo, is in
  the new releases and the euro grid.
- The new releases show a country's coins of one series as one card, with
  how many there are and their period, that opens to show them; the ECB's
  commemoratives have their Portuguese names when the app is in Portuguese.
- Each tab of Estatísticas (Toda a coleção, Moedas, Notas) starts with
  shortcuts to its charts further down. `GET /api/stats` and
  `GET /api/stats/distribution` take `kind` (`coin` or `banknote`) to count
  only those.
- The countries' completion writes the currency of a country's old coins
  («Portugal · Escudos», «França · Francos»), and the completion progress
  of the euro coins writes over each year's bar how many coins it has.
- The banknote gallery opens at a period or a search given in its address,
  as the banknotes' charts open it.

### Changed

- Estatísticas: the charts that were under the tabs are in each tab, and
  count only what it shows (the whole collection, the coins or the
  banknotes); the banknotes' open the banknote gallery. Each tab shows the
  highlights before the condition. The coins' tab has, after their
  condition, their gold, silver and other materials, then each country's
  catalogue completion with the decades under it and, beside it, the
  completion progress of the euro coins (moved from the euro grid, which
  has its two tabs again; of every country, the circulation coins count
  only those of the countries the collection has some of). The banknotes'
  tab has their decades under their condition, and no materials (they are
  paper).
- The periods chart shows the first 8, with «Ver mais» under it.
- The new releases are the coins out in the last twelve months and those
  due in the next three, in the order they come out whatever the country:
  upcoming first, then the newest (those Numista knows only by year in the
  order it catalogued them). Five a row on a wide screen, 30 at a time.
- The new releases' metal filter shows only when the list has more than
  one metal (the €2 coins are all of base metal).
- The banknote and wishlist marks of a card are badges like the theme's,
  of the same size.
- Münze Österreich's photos are a sharper copy on the cards.

### Removed

- «Requer atenção» from the galleries' sort, and its list from the gallery:
  the coins that lack data are in Estatísticas › Saúde.
- The separate statistics pages, Composição and the old `/stats/distribution`:
  their charts are in the tabs of Estatísticas, which those addresses open.
  The price ranges chart and the summary cards went with them.

### Fixed

- In Safari, with a minimum font size set, the lists given their own height
  (the filters', the map's) showed their text cut in half.
- The galleries' sort applies in groups («Ver por»): the items of each group
  follow it, and so do the groups (by value, the country of the dearest
  coin first), but in «Última atualização», where the groups keep their own
  order. By value, those with none come last either way.
- The decades chart, alone in its row, showed no bars and filled only part
  of its card; it is as wide as the card, its bars always shown.
- The periods chart's «Ver mais» sat over the edge of the chart.
- A Monnaie de Paris coin whose name ends in a number had it read as part
  of its face value (Route 66's 200 €).

## [1.10.0] - 2026-12-13

### Added

- The app comes with the modern mints (47): INCM in Lisbon, the Royal Mint,
  the Monnaie de Paris, the Royal Dutch Mint, the Austrian, Croatian,
  Lithuanian, Hungarian, Polish, Finnish and Greek mints, Madrid, Rome,
  Berne, Kremnica, Brazil, Mexico, Canada, Australia, Japan and others, and
  the German and American cities of a mint mark (Berlin A, Munich D,
  Stuttgart F, Karlsruhe G, Hamburg J; Philadelphia P, Denver D, San
  Francisco S, West Point W), each at its city on the map with the names
  coins write it by: the same as the map's own list of mints. A coin with a mint written and no map location is
  linked to the one its mint names, once for the coins already saved and
  whenever one is added or edited: by name or alias, without the mint mark
  in brackets or the accents, or by the mint mark alone on a German,
  American, Swiss (B), Spanish (M), Mexican (Mo) or Italian (R) coin ("D"
  is Munich on a German coin, Denver on an American one). Your own mints come first; a mint that names none stays as it is.
- The galleries' selection (Coleção and Notas) gives every coin or banknote
  selected one grade or one theme at once: «Definir grau» and «Definir
  tema» beside «Juntar a um conjunto» and «Eliminar», each with a list of
  the grades (or the themes) and «Sem grau» / «Sem tema» to take it away.
  `POST /api/coins/bulk` takes the actions `grade` and `theme`, with
  `value`; only known grades and the themes of Admin › Propriedades.
- Admin › Propriedades das moedas chooses how the era is shown: «Período no
  lugar da época» (the default), «Mostrar a época» or «Esconder a época».
  With the period, the statistics count the coins by the period of each
  country («União Europeia (Euro) · Portugal», «Rainha Isabel II · Reino
  Unido»; a period opens its coins) and the heat map is period × theme;
  the era is not in the forms, the coin's page, the filters or the map.
  `/api/coin-options` gives `eraDisplay`, `/api/stats` gives `byPeriod`
  and `/api/stats/distribution?by=period` the period × theme cells.
- `task test:agent:docker` lints and tests the Python agent in Docker
  (`src/agent/Dockerfile --target test`, with the repository mounted
  read-only), so the agent's tests run with no Python set up.
- Fotos reais takes photos of your own for each side: «Carregar foto» from
  the computer, or «Colar link» with the link of a photo found on the net (or
  of the page that shows it). A photo from a link keeps the link in the
  notes; the upload API takes an optional `credit` for it.
- A coin or banknote can have a **theme**: what it shows or celebrates
  (Desporto, Fauna, Flora, Personalidades, Arquitetura, História, Arte,
  Ciência, Navegação, Transportes, Europa by default). It is chosen in the
  forms, shows beside the name, on the card when there is no monetary
  system, on the share card and in the spreadsheet export; the galleries
  filter by it, the statistics count by it (a theme opens its coins), and
  the heat map is era × theme. Admin › Propriedades sets the themes and
  their Portuguese names. A CSV import reads a `theme` column.
- Admin › Propriedades shows how many coins have each theme and era. When
  an option some coins have is renamed or taken out, it asks where those
  coins go (renamed: to the new name, chosen already) and moves them once
  the list is saved (`/admin/coin-properties/usage` and `/move`).
- Admin › Registos keeps the warnings and errors (the last 500) in the
  database, so they are still there after the app restarts; an entry of
  another day shows its date.
- **Estatísticas › Saúde › Completar dados › Temas** proposes a theme for
  each coin and banknote of the collection that has none, among Admin › Propriedades'
  themes: from the words of what its name celebrates («Jogos Olímpicos» →
  Desporto, «Castelo de Schwerin» → Arquitetura, «Tratado de Roma» →
  Europa, «Nascimento de…» → Personalidades), in Portuguese or English,
  ticked; failing that from its sides' descriptions, weaker clues folded
  away and unticked. Each shows the words that gave it, its theme can be
  changed, a chip shows one theme at a time, and «Aplicar» gives the ticked
  ones their themes at once. Nothing is saved before. Until a coin has a
  theme, the statistics show a card that opens it. («Completar dados» is
  the health page's last section, a tab each for the themes and the
  monetary systems; `/stats/themes` leads there.)
  `GET /api/coins/theme-suggestions`.
- A coin or banknote added with no theme gets the one its name tells, when
  one is found («2 euro 2024 – Jogos Olímpicos de Paris» → Desporto),
  whichever way it is added: the form (which says so under the theme when
  adding), Numista, the uCoin import, a quick capture or an
  identification. Only its name is read, never its descriptions; a theme
  chosen stays, and editing never changes it.
- Mints for the marks of a few more countries, and the coins already saved
  linked to them once: Beaumont-le-Roger (a French «B»; «A» is Paris),
  Birmingham (an Italian «BI», struck by Heaton), São Petersburgo and
  Moscovo (a Russian or Soviet «L», «Л», «ЛМД» and «M», «М», «ММД»), the
  Romanian mint in Bucharest («State Mint» on a Romanian coin) and North
  Macedonia's in Samokov («Fabrika Suvenir»); an Argentine «B» is the
  Royal Mint.
- The Agent finds the coins with no theme and the coins whose mint is not
  on the map («moedas sem tema», «sem casa da moeda no mapa»); its coins
  carry their theme.
- The galleries' selection (Coleção and Notas) gives every coin or banknote
  selected one rarity at once, and every coin one presentation: «Definir
  raridade» and «Definir apresentação» beside «Definir grau», with «Sem
  raridade» / «Sem apresentação» to take it away (banknotes have no
  presentation).
- «Lista de trocas» in the same selection puts coins and banknotes on the
  trade list even when they are held only once, with all their copies
  («Adicionar à lista de trocas»), or takes them off it («Retirar da lista
  de trocas»); a toast says how many. On the trade list they show «Marcada
  para troca», whose × takes the mark away, and the shared file (PDF or
  CSV) lists them too. A coin held more than once is there anyway, with its
  copies beyond the first. `POST /api/coins/bulk` takes the actions
  `rarity`, `presentation` and `trade` (`value` `"true"` or `"false"`);
  `GET /api/coins?trade=true` lists the trade list; coins have `forTrade`.
- The galleries mark a coin or banknote put on the trade list with the
  trade icon (beside its quantity), and their filters have «Só na lista de
  trocas», with a chip to take it off. «Ver na galeria», on the trade list,
  opens the coin gallery (or the banknotes') with only those on it.
- «Selecionar as N moedas» (or «notas»), in the galleries' selection when
  the search has more than one page, selects every coin the search and the
  filters find, not only the page's («Selecionar esta página»). Bulk
  actions go 200 items per request, so any number can be changed at once.
  `GET /api/coins/ids` takes the list's filters and gives the ids of every
  item they keep (at most 5000) and how many there are.
- The collection's health asks for the theme («Sem tema») and for the mint
  on the map («Casa da moeda fora do mapa»: a mint written that has no
  place on the map), as low items, last, without changing the score.
  Choosing «Sem tema» among what is missing offers «Completar dados».
- Estatísticas › Saúde › «Completar dados» › «Sistemas monetários» proposes
  a monetary system for each coin or banknote with none: «Pelo Numista», the system of the
  Numista type it is linked to, as the app keeps it (ticked; no Numista
  request), or «Pelo país e pelo ano», the only system its country used in
  its year among the collection's other items, else the euro (a face value
  in euros, or a member of the euro area since it joined) or Portugal's
  escudo (1911–2001), unticked to check. «Aplicar» gives the ticked ones
  their system at once; the health page offers it for «Sistema monetário em
  falta». `GET /api/coins/monetary-system-suggestions` gives them, and
  `POST /api/coins/bulk` takes the action `monetarySystem`.
- Changing 20 coins or banknotes or more at once (a grade, theme, rarity,
  presentation, the trade list or a set) asks first, saying what changes.
- «Anular»: after a bulk change (a set, grade, theme, rarity, presentation,
  monetary system or the trade list, also «Aplicar» in «Completar dados»),
  the toast offers to undo it for 10 seconds: each item gets back what it
  had, or leaves the set if the change added it. Only the last bulk change,
  once, within 10 minutes (kept in memory). `POST /api/coins/bulk` takes an
  `undoKey` and answers `undoable`; `POST /api/coins/bulk/undo` undoes it.
- A monetary system from Numista is always written by its Portuguese name,
  whatever the language its type was read in («Dólar (1858-hoje)», not
  «Dollar (1858-date)»): the app learns each currency's Portuguese name
  from the types it keeps in Portuguese, and writes «-hoje)» for «-date)»
  («Rand (1961-hoje)»). In the suggestions, the forms' prefill and Admin ›
  «Completar com o Numista».

### Changed

- The health diagnosis' «Completar dados» shortcut (the priorities of the
  metadata only) is «Corrigir metadados»: «Completar dados» is now the
  page's last section.
- The category (Modern or Other: every coin of a modern collection is
  Modern) is no longer shown: not in the forms, the coin's page, the cards,
  the timeline, the statistics or the health score. The coins keep it and
  the API still takes it. The theme stands where it was.
- The Help guide (Definições → Ajuda) teaches modern collecting: the euro
  (circulation, commemorative 2 euro coins, collector coins), escudos and
  réis, banknotes, the KM, Pick, Numista and Gomes catalogues, grades
  (with the Portuguese terms) and finishes, buying and swapping, fakes and
  how to keep coins and banknotes. The chapters on Greek, Roman and
  Byzantine coins, Latin legends and the RIC catalogues are gone, and the
  CSV columns and example use the theme.
- Fotos reais (a coin's or banknote's page) has two columns: the search and
  the photos found at the left, and «A sua seleção» at the right, with a
  place for each side. A search that finds nothing offers shorter ones made
  of its words («Tentar: 20 Euro»). Guardar fotos looks disabled until a
  photo is chosen.
- Conjuntos shows «Conjuntos» and «Por país» as tabs, like the wishlist's,
  each with how many it shows (the sets, the countries).
- NGC certification and the Red Book are no longer registered catalogues
  (Admin › Registo de catálogos): they are removed at start when no coin
  cites them. The AI identification makes an NGC certificate a reference only
  while NGC is registered, and a coin added to the wishlist from the chat
  keeps only the references to registered catalogues, so it is no longer
  refused for citing one that is not.
- The catalogue search (Adicionar moeda › Catálogo, and the banknotes') is
  one card beside the results: the words, the country, the year and what
  the collection has, then Pesquisar and Guardar pesquisa, with Limpar
  filtros at the top. The words stay in their field after a search. On a
  phone the card shows the words and the buttons, and the other filters
  under Filtros.
- The year range is one year, asked of Numista: only the types issued that
  year. A search saved with a range runs without it.
- The wishlist's availability check reads a shop page's product data
  (schema.org's in stock / out of stock, Open Graph's availability), the
  same in every language, and its words in Portuguese, Spanish, French and
  German as well as English, so fewer listings stay unknown without the AI.
  Admin's description of the check says what it does (it sends no alerts).
- Admin › Agendamentos shows the collection valuation only when the AI is
  set up: it asks the AI for every coin, so without it there is nothing to
  schedule. Without the AI it no longer runs either, scheduled or asked for.
- Admin › Registos' level filter shows a level and those above it («WARN e
  acima» shows the warnings and the errors), the AI service's too, which
  names them as Python does (WARNING). The export is named
  `orlanumis-logs-<date>.log`.
- Each face value is written one way in a collection, coins and banknotes
  alike, its first letter a capital: the way most of its items write it,
  so "2 euro" and "2 Euros" are both "2 Euro", "1 florim" is "1 Florim",
  and a "100 escudos" coin is written like the "100 Escudos" banknote.
  Only case, accents, plural and fractions differ; "10 Cêntimos de euro"
  stays apart from "10 Cêntimos". The items already saved are written that
  way once, and from then on a coin or banknote that is added, edited,
  imported (CSV, backup, uCoin) or promoted from a draft takes that
  spelling: "2 EUROS" is saved as "2 Euro". A face value the collection
  does not have yet is saved as typed, a capital first and its spaces
  tidied. A set filter on the face value finds it in any case.
- A button that cannot be used looks it everywhere (faded, and no pointer
  hover).
- The forms' examples are modern coins («ex.: 2 Euro 2007 Presidência da
  UE», «ex.: 2 Euro», «ex.: D. Luís I ou República Portuguesa», «ex.:
  1986–2001», «ex.: INCM»; a new mint «ex.: Lisboa»), not Roman ones, and a
  mint written by hand without a map location says so instead of calling
  itself «antiga».
- The 17 ancient mints the app came with (Rome, Antioch, Alexandria…) are
  taken away, once, from the mint lists and the map; one a coin or a
  wishlist search alert is linked to stays. The mints you made yourself
  are never touched, and a new mint is added from the coin form or
  Definições → Dados.
- The coin and banknote forms leave no empty space beside the longest
  section on a computer. A coin's basic information takes the left column,
  with the physical details, the purchase and the reference stacked at its
  right (the notes growing into what is left); the period stands beside the
  ruler when the era is not shown; the store's card is the third image,
  beside the obverse and the reverse, in «Imagens, inscrições e
  descrições». A banknote's notes sit under the purchase, beside the paper,
  and the rarity beside the Pick number. A phone keeps the same order.
- Admin › Numista: the button that fills the coins' empty fields from
  Numista is «Completar N moedas», at the top beside «Verificar de novo»
  (it was «Guardar em N moedas», at the end of the list).
- Each mint is written one way in a collection, like the face value: the
  way most of its coins write it, so "Imprensa Nacional - Casa da Moeda
  (INCM)" and "(incm)" are "Imprensa Nacional - Casa da Moeda". Only case,
  accents, punctuation and a mint mark in brackets at the end differ
  ("Royal Mint (Tower Hill)" stays apart from "Royal Mint"). The coins
  already saved are written that way once, and a coin added, edited,
  imported or promoted from a draft takes that spelling.
- The database file is `orlanumis.db` (it was `ancientcoins.db`, from the
  app's first name). At the first start the old file, with its `-wal` and
  `-shm` files, takes the new name; a `DB_PATH` set by hand keeps its name.
  Backups hold `database/orlanumis.db`; those made before are still
  restored. Going back to an older version afterwards needs
  `DB_PATH=/app/data/orlanumis.db`.
- The mints everyone has are named in Portuguese: «Casa da Moeda da
  Áustria», «Casa da Moeda Real do Reino Unido», «Casa da Moeda de
  Espanha», «Casa da Moeda do México»… (19 that had English or Spanish
  names). The old name stays among its aliases, so a coin that writes it
  still finds it, and the coins' mint is written the new way, its mint mark
  in brackets kept («Casa da Moeda do México (Mo)»), once for the coins
  already saved and whenever one is saved. Mints you made are not touched.
- The coin form's mint is picked from a list grouped by country, each with
  its flag (your own mints first), with a box that finds one by its name,
  another name it goes by, its city or its country.
- While the statistics show the periods in the era's place, «Principais
  governantes» is not shown: its regimes repeated the periods.
- The Agent's cleanup starter and the Help speak of coins with no theme,
  not of coins with no era.
- A mint mark is read by a whole word of the coin's country: a
  Belarusian coin's «L» is not Russian.

### Removed

- The deep identification's Roman Provincial Coinage (RPC) source, which was
  never automated and always reported "unavailable", with its setting
  (`DeepIdentificationRPCEnabled`, deleted at start) and the agent's RPC
  links.
- The year range of the catalogue search (`CatalogYearRange`), no longer
  used since the search asks for one year.
- The «Migração de referências de catálogo» of Definições → Dados and its
  route (`POST /api/coins/references/migrate-legacy`): it turned the
  free-text references of the first versions into catalogue references,
  which every coin has had for many versions now.

### Fixed

- The galleries kept the coins (or banknotes) selected when the search or a
  filter changed, so an action could reach items no longer shown; another
  search or filter now lets go of them (another page keeps them).
- The trade list showed at most 100 coins and 100 banknotes; it loads every
  page now, so its search, its countries, its tab counts and the text it
  copies cover the whole list.
- A test of the deep identification's workers failed now and then
  ("database table is locked"): its database, kept in memory, locked whole
  tables. Its tests now open a database file as the app does.
- The collection valuation's schedule said it ran every day whatever its
  repeat interval; it now says every N days, as it runs.
- The gallery's face value filter keeps every coin of a face value however
  it is written: "2 euro" now finds the coins written "2 Euros" too, and
  "10 cêntimos" those written "10 cêntimos de euro". Each face value is one
  choice in the filter, with all of its coins counted.
- The galleries' country filter, for coins and banknotes, is in alphabetical
  order: "África do Sul" and "Áustria" with the A's rather than after
  "Zâmbia", "Argélia" before "Argentina".
- Countries Numista names differently from the browser have their flag:
  República Checa, Myanmar, Trinidade e Tobago, both Congos, Bahrein,
  Åland, Antártica, Palestina, the French Southern Lands, Suazilândia and
  Macedónia do Norte, whatever the browser calls them; British, French and
  Belgian colonies fly their mother country's flag (British West Indies,
  Gilbert and Ellice Islands, Middle Congo, Belgian Congo…), and the
  Galápagos, Easter Island and the Chatham Islands their country's. The
  eurozone has the European Union's flag instead of the letters "EZ".
- The catalogue search's country filter (Adicionar moeda › Catálogo) shows
  each suggested country's flag, and the chosen country's in its chip; a
  city or a fantasy issuer has none. "China, República da" flies Taiwan's
  flag, "China, República Popular da" China's.

## [1.9.0] - 2026-11-30

### Added
- The 0 euro souvenir notes: Adicionar nota › Catálogo finds them among
  Numista's exonumia; they are saved as souvenir notes, for collectors,
  with a face value of 0.
- A coin's or banknote's photo can be removed, or replaced by another, side
  by side on its page and in the photo viewer.
- The Vatican's coins come from its numismatic office's shop (CFN) in Novos
  lançamentos and the catalogue. A mint's coins that share a name (Monnaie
  de Paris' "DC Comics") are told apart by design, each with its own photo,
  and the real photos to choose from list the mint's coins of the same face
  value and year.
- The catalogue search has its filters beside the results: the country,
  the words searched, a range of years, what the collection has (only those
  held, hiding them, only the wishlist's) and, for banknotes, the 0 euro
  notes. Above the results, the search bar, saving the search (saved
  searches are on the server, on every device), clearing the filters, the
  order and a list or a grid. Each result shows its photos, its Numista
  number, "Na coleção · N" and a heart that puts it straight on the
  wishlist; a type opens with its details and the choices for the user's
  own piece side by side.
- Adding a coin or a banknote the collection or the wishlist has already
  warns about it, with its photo and why it matches, offers to add one to
  its quantity instead, and asks before saving another record.
- An era of the statistics' "Por época" opens the coins or the banknotes of
  that era; the gallery and the banknotes can be filtered by era.
- The collection's map ("Mapa da coleção") has a tab for the coins and one
  for the banknotes.
- The wishlist has a tab for its coins and one for its banknotes, each with
  how many there are and its own countries and years to filter by.

### Changed
- On a computer, the coin gallery's and the banknotes' search and filters
  are in a column beside the list, kept in sight while it scrolls, every
  filter shown (no "Mais filtros"); a phone keeps its sheet. The two
  galleries are wider on a computer and their list fits beside the filters
  without scrolling sideways (the rarity and presentation columns from
  1280 px up).
- A coin's sections (Metadata Health, AI Analysis) show the coin small at
  the top, beside its name; the health's checklist is two to a row, and its
  menu leaves out the section it is on (none without the AI).
- The trade list's copy and share are icons in the top bar, as the
  wishlist's share, and its coins and banknotes are tabs, as the wishlist's.
- The health's "Avaliar" is "Definir valor" and opens the coin's edit page.

### Removed
- From a coin's or banknote's page: the value's evolution, the notes page
  (the notes are on the coin's page), the actions page (photos are added
  in Edit), the activity journal and copying the coin. The AI analysis is
  offered only when the AI is set up.
- From the wishlist: the search alerts (and their schedule in Admin), the
  "Check availability" button and the history of the checks. The scheduled
  availability check, and the marks it leaves on the wishlist's coins,
  stay.
- The API endpoints of what was removed: the coin's copy, journal and value
  history, the AI value estimate, the wishlist's search alerts, its manual
  availability check and the owner's check history. What they stored (the
  journal, the alerts and their results, the value history) is kept in the
  database.

### Fixed
- The catalogue's "in the collection" and "on the wishlist" marks could miss
  a count.

## [1.8.0] - 2026-11-29

### Added
- Estatísticas › Países extintos has a tab for the coins and one for the
  banknotes, each with how many of the countries the collection has; a
  country's banknotes open in the banknotes' gallery, showing only them.
- In the statistics' banknotes tab, the count of extinct countries opens
  the page on its banknotes' tab, as the coins' count does on the coins'.

### Fixed
- Novos lançamentos' tab "Fora do euro" shows on an app that had not read
  the coins outside the euro yet: their last two years are read from
  Numista first, the rest of the catalogue on the days after (before, the
  countries before the euro came first, and the tab took days to show).
- The commemorative catalogue lists every country of "Outras moedas" at
  once, those whose coins are still coming from Numista marked "A
  carregar". The coins are read country by country, each listed whole as
  soon as it is read (before, every search came first and the coins only
  after, weeks later on an app with one key); a country opened is read
  before the others.

## [1.7.0] - 2026-11-29

### Added
- A euro grid in Conjuntos › Grelha do euro: each euro country's
  circulation coins, value by value with the ECB's pictures (the common
  sides first), and its €2 commemoratives year by year. The collection's
  coins are ticked, those not had have the wishlist's heart, and a coin
  opens what is known of it: Numista's mintages year by year, or the ECB's
  volume. Filters by country, year and state; on a phone they are behind
  the floating magnifier, with a slider to make the grid larger or smaller.
- Countries that no longer exist: 98 of them, in three groups (the 20th
  century's, empires and old states, colonies). A set "Uma moeda de cada
  país extinto" has a place for each, with its flag and years, and the
  wishlist's heart. Estatísticas › Países extintos says how many the
  collection has, in all and in each group, with each country's years and
  the countries it is part of today, and opens a country's coins in the
  gallery. A colony with today's country's name (Angola, Macau) counts by
  its coin's year.
- The commemorative catalogue and Novos lançamentos have the coins of
  other currencies (the tab "Fora do euro"): Germany's, France's, Spain's
  and Italy's commemoratives before the euro, and those of 21 countries
  outside it (the United Kingdom, Switzerland, the United States, Canada,
  Australia…), read from Numista a little every day. Their pictures are
  Numista's, where the browser can show them; otherwise the coin's icon.
- Any number of Numista keys: reserve keys in Admin › Sistema take over one
  after another when a key's month is used up; each key's requests this
  month are counted, and refresh by themselves; how many requests a day
  each key spends on the catalogue can be set.
- "Limpar filtros" in every filter section, on a phone too.

### Changed
- The statistics' count of extinct countries reads "Extintos: 5 de 98" and
  opens their page; each country counts once, however its coins write it.
- A colony's coins from before its independence count as of a country that
  no longer exists, and as no longer legal tender.
- Novos lançamentos' filters are in a row under its lists, as the
  catalogue's; on a phone, behind the floating magnifier.
- On a phone, the map's continents are in its options, each continent's
  coins and value are shown as figures, and its countries as a list to
  choose from.
- On a phone, adding a coin opens the form, as for a banknote; the photo
  mode is offered only with the AI set up.

## [1.6.0] - 2026-11-28

### Changed
- On a phone the menu is in the top bar too, as on a wider screen: the
  sections' icons in a row, a tap opening a section's pages across the
  screen; then adding a coin and the account's menu. The side menu is gone;
  the language is in Settings on a phone.
- The order of the menu's sections is set in Settings › Aparência, a button
  moving each up or down (an order chosen already stays).
- Identifying a coin and the agent are offered only when the AI set up in
  Admin › IA can be used (Anthropic with its key, or Ollama answering):
  without it they are left out of the menu, the agent's button, the
  wishlist and the camera, and Settings has no Conversas tab.
- One floating "+" at the bottom right of every page (but those adding)
  opens the choice of adding a coin or a banknote, and on the wishlist a
  wanted coin besides; the pages' own buttons adding a coin or a banknote
  are gone, the phone's "+" in the top bar too.
- On a phone, the coin and banknote galleries have their search and filters
  behind a floating magnifier, above the agent's button, in a sheet (a
  search going on is said above the list, to clear it); so has the map its
  options.
- The pages that had an arrow back of their own (a set, the map, Saúde, a
  coin…) use the top bar's arrow. A coin saved or deleted takes the page's
  place: going back does not return to the form or the coin deleted.

### Added
- An arrow back at the top left of the top bar (on a phone, in the brand's
  place): a page reached through a link of another page goes back to it,
  where it was left; a page under another goes to that one.
- In the statistics, the coins' and the banknotes' count open their
  gallery.
- A set of Germany's coins from the catalogue can list each €2 coin once
  for each mint (A, D, F, G, J), each filled by the coin of that mint mark;
  its places show the letter, can be grouped by mint, and are saved to the
  wishlist with it.
- A set's coins not had have the wishlist's heart, as the new releases and
  the catalogue have: a catalogue's, a joint issue's and a type set's coins
  are saved to the wishlist with a tap, or taken off with another, and those
  already on it show so.
- Novos lançamentos has all of Austria's new coins: those the mint's issue
  programme announces are listed before its shop sells them.

### Fixed
- The map's zoom buttons no longer show over the menu's lists.

## [1.5.0] - 2026-11-19

### Changed
- The app opens on Novos lançamentos: the installed app starts there, and so
  does the server's address alone; the gallery opens from the Coleção menu.
- The coin card: the photo in a light box with its grade in a circle, the
  name in capitals over "year · material · kind", and the quantity and value
  at the bottom; four coins in a row.
- The gallery's and the banknotes' search: the search, grid or list and the
  side in a card with the filters under them ("Mais filtros" for the rest),
  kept in sight while the coins scroll.
- The statistics: the condition of the pieces in each tab (the whole
  collection, the coins, the banknotes), "Classificar agora" opening the
  coins or the banknotes without a grade; the rulers by country, as
  monarchs or regimes; a line between the tabs and the rest.
- The wishlist: each coin side by side with its photo, its country and
  shop, its price (about its face value when none is saved), "Marcar como
  comprada" and a button to remove it; a filter by country and by year once
  it has more than six coins.
- The sets: each with a picture of its coins (three piled up for a set of
  different coins), a joint issue's year apart from its name, how many of
  its coins the collection has and a progress bar, two in a row, with a
  filter by status. By country: a card per country with its flag, sets,
  coins and progress, to search and sort, its sets listed when opened.
- A set's page: its short name with its year and kind, and one card with
  what it lists beside how far it is.
- The commemorative catalogue: the countries listed beside (to search; the
  euro's or the escudos), the country's progress, filters by year, value and
  status, and the coins in rows with a button to add them and a heart for
  the wishlist. The sets page no longer links to it (the menu does).
- Flags look the same everywhere, as in the coin gallery.

### Added
- Lista de Trocas, a page of its own under Coleção: the coins and banknotes
  held more than once, to search or narrow to a country, each with its
  total and "− 1 para troca +" to change how many there are; the list can
  be copied as text or shared as a file.
- Novos lançamentos lists the year's coins the ECB has not published yet:
  every euro country's €2 coins, and the collector coins of the countries
  whose mint the app does not read (San Marino's, Slovakia's, Germany's…),
  from Numista, without a picture. The commemorative catalogue lists the
  year's €2 coins too.

### Fixed
- Austria's new coins have their picture among the new releases (the shop's
  photo of their design): they had none.

## [1.4.0] - 2026-11-17

### Changed
- On a wider screen the menu is in the top bar, each page with the pages
  under it in a list (Coleção, Identificar moeda, Agente, Estatísticas,
  Conjuntos); the account and the language are on the right. The wishlist
  is under Coleção; Estatísticas opens its own page first.
- The footer is gone: its credits are in Settings › Sobre, with the version.
- The collection's page is now Novos lançamentos: the €2 coins and the
  collector coins as tabs, with country, status, metal and edition filters
  beside them and an ⓘ that says where the list comes from.
- The statistics start with the collection at a glance, in tabs (Toda a
  coleção, Moedas, Notas): the pieces, the estimated value against the face
  value, the amount invested and the countries; the coins' tab adds the
  wishlist. The coins by Numista's kind of coin and the banknotes by
  circulation open their galleries filtered.
- The duplicates to trade are on the wishlist's page, for coins and for
  banknotes.
- Numbers always group their thousands: 3 874,51 € rather than 3874,51 €.
  A share that would round to 0% or 100% shows a decimal (0,3%).
- On the map, a country's coins scroll in a box as tall as the list of
  countries, under a header that stays.
- Saúde opens with a general diagnosis: the score as a gauge out of 100
  with its grade, each part as a bar (details, images, valuations, and AI
  analyses when an AI provider counts them), what each weighs, and a way to
  the coins that miss something of each part.

### Added
- Completion progress: how many of the €2 commemoratives and of the euro
  circulation coins (the eight of each year) the collection has, year by
  year, of every country or of one.
- Condition: every grade, best first, with its pieces and share, and those
  without a grade, which open the gallery to grade them.
- Completion by country, precious metals (the fine gold and silver, from
  the fineness Numista gives, plated coins left out) with the other
  materials, and the coins by decade.
- The gallery can show only the coins without a grade.
- Priority actions in Saúde: the coins to fix first, the most urgent
  first, each with its photo, what it misses most and the button that fixes
  it; of one country or of one thing missing, each choice with how many
  coins it would show. A quick review goes through them one coin at a time,
  with everything each one misses.

### Removed
- The time machine, the acquisition flow and the old summary cards of the
  statistics.

## [1.3.0] - 2026-11-17

### Changed
- The page of a coin (and of a banknote) reads as a museum label: its two
  sides on top, side by side and named, then its name and badges, then tabs
  so the page keeps one length: Detalhes, Inscrição, História, Referências
  de catálogo and Conjuntos.
- Detalhes opens first, with the material, weight, diameter and grade (a
  banknote's material, size and condition) in a row, and the other details
  under them. The tab chosen stays from coin to coin.
- História shows the coin's notes; Referências de catálogo has the Numista
  market value too.
- Weights and sizes are written in the language's numbers: "8,5 g",
  "25,75 mm".

### Added
- Conjuntos proposes up to three sets the coin could start, made in one
  click or opened when they exist: the catalogue album it belongs to (its
  country's €2 commemoratives or collector coins, its year's euro series,
  Portugal's escudos or réis), and sets that fill themselves with the
  collection's coins like it (its country's commemoratives, its year, its
  country). A banknote's are of banknotes.
- A set's filters can keep to coins or to banknotes.

### Fixed
- The suggested sets show only when there are some, without an empty
  "Ainda não há sugestões".

## [1.2.0] - 2026-11-16

### Added
- The collection overview shows the face value of the whole collection, of
  the coins and of the banknotes, and how much more than it they are worth
  ("Acima do facial"). It counts the face values in euros, and in escudos at
  their fixed rate of 200.482 escudos to the euro; the items in other
  currencies are counted apart ("179 sem valor facial"), and the percentage
  compares only the items that have both a face value and a value.
- New releases: filters by metal (gold, silver, base metal) and "Sem
  edições especiais", which hides the gold coins and those in proof or FDC
  finish. A design's gold, proof and FDC versions have cards of their own,
  so the filter keeps its others. The commemoratives catalogue has the same
  filter, for the designs struck only in gold, proof or FDC.
- The new releases' cards show the country's flag, and gold or silver beside
  the face value; the country filter shows the flags too.

### Changed
- "Novos lançamentos" replaces "Lançamentos", without the line under it.
- The €2 coins ("Moedas de 2 €") are the ECB's commemoratives of this year
  and the last, and the mints' €2 coins of a country and year the ECB does
  not list yet (it has not published its 2026 list); these were among the
  collector coins.
- France's and Austria's new coins say the month they go on sale, their
  edition ("Prata Proof", "Prata BNC") and their mintage, as Portugal's do.
  France's are read from each coin's page in the background: they fill in
  over a few minutes after an update.

## [1.1.1] - 2026-11-02

### Changed
- The banknote gallery on a phone is laid out as the coin gallery: only the
  search stays at the top, with the filters button (showing how many filters
  are on) and a button to add a banknote; the order, grouping, country, kind
  of banknote, grid or list, selection and export open in a sheet; two
  banknotes a row, in compact cards.

## [1.1.0] - 2026-11-01

### Changed
- On a phone the app has one layout, the same in the browser and installed,
  chosen by the size of the screen (also when the phone is turned sideways).
- The gallery on a phone: only the search stays at the top; the filters, the
  order and the view open in a sheet from a button that shows how many
  filters are on; two coins a row, in compact cards; one choice of view
  (grid, list or swipe).
- After signing in, the app opens the collection overview.
- Every dialog rises from the bottom on a phone, at most 90% of the screen
  high and scrolling on its own, and is centred on a wider screen. The page
  behind stays still, and Escape or a tap outside closes it.
- The search for a coin's real photos offers only photos of a coin of its
  country, of its face value or year, the same face value first. Wikimedia
  Commons is searched within the categories of that country's coins first.
  Photos where a coin only shows the size of something else, and unrelated
  ones, are left out; when Commons has none of the coin, none is offered.

### Fixed
- Panels that went past the bottom of the screen and could not be reached,
  such as the gallery's filters in the installed app.
- The agent's button showing over dialogs; it hides while one is open.
- Pages wider than the screen on a phone (the gallery, adding a coin).
- iOS zooming into a field when it is tapped: fields are 16px on a phone.
- Titles cut short beside their buttons (the wishlist, a coin's page).
- Two prompts at once on the first start: the install prompt waits for the
  getting-started one.

## [1.0.3] - 2026-11-01

### Fixed
- The search for a coin's real photos works for coins from before 1999: it
  refused them, and said photos could not be searched right now.

### Changed
- Real photos are found on Wikimedia Commons more often: it is searched in
  English, as Commons names coin photos ("200 lire San Marino 1995 coin"),
  for images only, with the coin's year and then without it, before the
  words typed. A text typed instead of the coin's name is searched as it is.
- Numista does not let the app save its photos, so a Numista photo now opens
  to be saved by hand, with a note saying so, instead of failing on saving.

## [1.0.2] - 2026-10-25

### Fixed
- An idle app uses a fraction of the processor it did, which matters on a
  small server:
  - the background queues (Coin Copilot, AI jobs, the set builder, search
    alerts) no longer query the database up to ten times a second; new work
    still starts at once, and missed work is looked for every five seconds;
  - the container's health check no longer starts Python every 30 seconds.
- Without AI set up, `AI_AGENT=off` also saves the AI agent's memory and
  processor time; the Unraid template says so.

## [1.0.1] - 2026-10-25

### Fixed
- The container starts when a setting is left empty, as Unraid passes it:
  an empty setting gets the image's default back. An empty trusted proxies
  setting stopped the start.
- The log no longer shows a "record not found" error, with its SQL, for
  each row a new install looks up before creating it.

## [1.0.0] - 2026-10-23

The first public release of Orla Numis, a self-hosted catalogue for a
personal collection of coins and banknotes, based on
[Aurearia](https://github.com/briandenicola/Aurearia).

### Collection
- Coin and banknote galleries with search and filters (face value, country
  with flags, period, coin type, presentation, rarity, set), viewed by
  country, period, monetary system, year, rarity or presentation.
- Coin and banknote records: numismatic details, photos, catalogue
  references (KM, Y, Pick, Numista), the period, worked out by the app,
  value history, previous and next. Banknotes also have their serial
  number, signatures and variant.
- Official photos from the ECB, INCM, Monnaie de Paris and Münze
  Österreich.
- Sets: the commemorative catalogue, challenges (each euro country, joint
  issues, a year's series, Portuguese escudo and réis types), filters, free
  sets and goals, with completion by country.
- Wish list, duplicates to trade, and lists to share as PDF or CSV; export
  to Excel or CSV; collection health that suits modern coins and
  banknotes.

### Numista
- Catalogue lookups and coins added from the catalogue; records completed
  from the cached types; values updated in daily batches within the monthly
  quota, with the requests counted by kind.

### AI (optional)
- Photo analysis, and a chat agent that searches European dealers of
  modern coins and banknotes. Anthropic Claude or a self-hosted Ollama.

### Running it
- One Docker image with the app and its AI agent, for amd64 and arm64:
  `anagermano/orlanumis`. Data in three folders; PUID and PGID for NAS
  systems; secrets made on the first start.
- Admin → Updates tells when a new version is out, with its notes, makes a
  backup and updates through Watchtower when one is set up.
- A full backup of the database and the photos every day, with import and
  restore.
- An Unraid template.

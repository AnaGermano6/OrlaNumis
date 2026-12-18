import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

const __filename = fileURLToPath(import.meta.url)
const __dirname = path.dirname(__filename)
const collectionPagePath = path.resolve(__dirname, '../CollectionPage.vue')

describe('CollectionPage', () => {
  it('does not include a floating add button in PWA mode', () => {
    const source = fs.readFileSync(collectionPagePath, 'utf8')
    expect(source).not.toContain('class="add-fab"')
    expect(source).not.toMatch(/\.add-fab\s*\{/)
  })

  it('continues to use the normal collection filters so draft rows stay excluded', () => {
    const source = fs.readFileSync(collectionPagePath, 'utf8')
    const filterSource = fs.readFileSync(path.resolve(__dirname, '../../composables/useCollectionFilters.ts'), 'utf8')

    expect(source).toContain('useCollectionFilters')
    expect(source).not.toContain('listQuickCaptureDrafts')
    expect(filterSource).toContain("wishlist: 'false'")
  })

  it('leaves the numbers and highlights to the Collection page, showing the filters its cards turn on', () => {
    const source = fs.readFileSync(collectionPagePath, 'utf8')

    expect(source).not.toContain('<CollectionKpis')
    expect(source).not.toContain('<CollectionHighlights')
    // A filter turned on from the Collection page can be seen and removed here.
    expect(source).toContain('data-testid="gallery-active-filters"')
    expect(source).toContain("@click=\"selectedCirculation = ''\"")
    expect(source).toContain("@click=\"selectedCommemorative = ''\"")
    expect(source).toContain('@click="selectedRepeated = false"')
    // The trade list's link, or the filters' box, shows only those on it.
    expect(source).toContain('@click="selectedTrade = false"')
    expect(source.match(/v-model:trade="selectedTrade"/g)).toHaveLength(2)
  })

  it("leaves «Requer atenção» to Stats › Health: no queue in the gallery, nor an order for it", () => {
    const source = fs.readFileSync(collectionPagePath, 'utf8')
    const sortSource = fs.readFileSync(path.resolve(__dirname, '../../components/SortSelect.vue'), 'utf8')
    expect(source).not.toContain('NeedsAttentionQueue')
    expect(source).not.toContain('needs_attention')
    expect(sortSource).not.toContain('needs_attention')
  })

  it('selects every coin of the search through the ids of the same filters', () => {
    const source = fs.readFileSync(collectionPagePath, 'utf8')
    expect(source).toContain('@select-search="selectSearch"')
    expect(source).toContain('await getCoinIds(listParams())')
  })

  it('lets go of the selection when the search or a filter changes, and asks before changing many coins', () => {
    const source = fs.readFileSync(collectionPagePath, 'utf8')
    expect(source).toMatch(/watch\(\[search, selectedDenomination,[^\]]*selectedTrade[^\]]*\], \(\) => \{\n {2}if \(selectedCoinIds\.value\.size\) selectedCoinIds\.value = new Set\(\)/)
    // Not on another page: those of every page can be selected.
    expect(source).not.toMatch(/watch\(\[[^\]]*\bpage\b[^\]]*\], \(\) => \{\n {2}if \(selectedCoinIds/)
    expect(source).toContain("if (!await confirmMany(change)) return")
    expect(source).toContain("const change = t('collection.bulk.changeSet', { name })")
  })

  it('says each bulk change in a toast with «Anular», one undo key per change', () => {
    const source = fs.readFileSync(collectionPagePath, 'utf8')
    expect(source.match(/const undoKey = newBulkUndoKey\(\)/g)).toHaveLength(2)
    expect(source).toContain("await bulkAction([...selectedCoinIds.value], 'set', { setId, undoKey })")
    expect(source).toContain("await bulkAction([...selectedCoinIds.value], action, { value, undoKey })")
    expect(source.match(/announceBulk\([^\n]*, undoable \? undoKey : undefined, loadCoins\)/g)).toHaveLength(2)
  })

  it('is named as the banknotes page is: in the title bar, and above the filters on a wider screen', () => {
    const source = fs.readFileSync(collectionPagePath, 'utf8')

    expect(source).toContain('<DesktopPageContext :title="t(\'nav.gallery\')">')
    expect(source).toContain('<header v-if="!isMobile" class="page-header" data-testid="gallery-title">')
    // On a phone the search and the filters button take its place.
    expect(source).toContain('<MobileCollectionHeader')
  })
})

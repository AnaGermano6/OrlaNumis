import type { Messages } from '../../types'

const messages: Messages['banknotes'] = {
  title: 'Galeria de notas',
  add: 'Adicionar nota',
  addTitle: 'Adicionar nota de banco',
  badge: 'Nota de banco',
  searchPlaceholder: 'Pesquisar notas por nome, país, inscrição…',
  failed: 'Não foi possível carregar as notas. Tente de novo daqui a pouco.',
  currentOnly: 'Só notas com curso legal',
  demonetizedOnly: 'Só notas desmonetizadas',
  repeatedOnly: 'Só repetidas para troca',
  groupCount: { one: '{count} nota', other: '{count} notas' },
  groupNone: 'Todas as notas',
  showResults: { one: 'Ver {count} nota', other: 'Ver {count} notas' },
  selectSearch: 'Selecionar as {count} notas',
  select: 'Selecionar notas',
  classification: 'Tipo de nota',
  bulk: {
    gradeTitle: { one: 'Grau de {count} nota', other: 'Grau de {count} notas' },
    themeTitle: { one: 'Tema de {count} nota', other: 'Tema de {count} notas' },
    rarityTitle: { one: 'Raridade de {count} nota', other: 'Raridade de {count} notas' },
    tradeTitle: { one: 'Lista de trocas: {count} nota', other: 'Lista de trocas: {count} notas' },
    tradeAdded: { one: '{count} nota adicionada à lista de trocas', other: '{count} notas adicionadas à lista de trocas' },
    tradeRemoved: { one: '{count} nota retirada da lista de trocas', other: '{count} notas retiradas da lista de trocas' },
    selected: { one: '{count} nota selecionada', other: '{count} notas selecionadas' },
    confirmDelete: { one: 'Eliminar {count} nota? Esta ação não pode ser anulada.', other: 'Eliminar {count} notas? Esta ação não pode ser anulada.' },
    confirmMany: 'Vai alterar {count} notas de uma vez ({change}). Pode anular logo a seguir, no aviso que aparece. Continuar?',
    changed: { one: '1 nota alterada ({change})', other: '{count} notas alteradas ({change})' },
    deleteFailed: 'Não foi possível eliminar as notas',
  },
  empty: {
    title: 'Ainda não tem notas de banco',
    body: 'Adicione uma nota, ou marque uma peça da coleção como nota de banco quando a editar.',
    noMatchTitle: 'Nenhuma nota corresponde',
    noMatchBody: 'Experimente outra pesquisa ou outro país.',
  },
}

export default messages

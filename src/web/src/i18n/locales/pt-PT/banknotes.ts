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
  select: 'Selecionar notas',
  classification: 'Tipo de nota',
  bulk: {
    gradeTitle: { one: 'Grau de {count} nota', other: 'Grau de {count} notas' },
    themeTitle: { one: 'Tema de {count} nota', other: 'Tema de {count} notas' },
    selected: { one: '{count} nota selecionada', other: '{count} notas selecionadas' },
    confirmDelete: { one: 'Eliminar {count} nota? Esta ação não pode ser anulada.', other: 'Eliminar {count} notas? Esta ação não pode ser anulada.' },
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

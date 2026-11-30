import type { Messages } from '../../types'

const messages: Messages['availability'] = {
  title: 'Histórico de verificações de disponibilidade',
  reason: 'Motivo',
  resultStatus: {
    available: 'disponível',
    unavailable: 'indisponível',
    unknown: 'desconhecido',
  },
}

export default messages

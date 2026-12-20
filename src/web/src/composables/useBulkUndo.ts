import { undoBulkAction } from '@/api/client'
import { useToast } from '@/composables/useToast'
import { t } from '@/i18n'

/** How long the toast of a bulk change offers to undo it. */
export const BULK_UNDO_TOAST_MS = 10_000

/**
 * Says a bulk change was made, with «Anular» while its toast shows when the
 * server kept what it replaced (undoKey); once undone, reload shows the items
 * as they were again.
 */
export function useBulkUndo() {
  const { showToast } = useToast()

  /** undo puts the change back (a bulk action's, unless another is given). */
  function announce(message: string, undoKey: string | undefined, reload: () => unknown, undo: (key: string) => Promise<unknown> = undoBulkAction) {
    if (!undoKey) {
      showToast(message, 'success')
      return
    }
    showToast(message, 'success', BULK_UNDO_TOAST_MS, {
      label: t('collection.bulk.undo'),
      run: async () => {
        try {
          await undo(undoKey)
          showToast(t('collection.bulk.undone'), 'success')
          await reload()
        } catch {
          showToast(t('collection.bulk.undoFailed'), 'error', 6_000)
        }
      },
    })
  }

  return { announce }
}

import { settle } from '#shared/utils/api/problem'
import type { AdminQueue } from '~/constants/admin'

type QueueCounts = Partial<Record<AdminQueue, number>>

export const ADMIN_QUEUE_COUNTS_KEY = 'admin-queue-counts'

export const useAdminQueueCounts = () => {
  const api = useApiClient()
  const canReview = useCan('trust.review')
  const canSubmissions = useCan('galgame.claim.review')
  const canSections = useCan('topic.edit_any')

  const { data, pending, refresh } = useAsyncData(
    ADMIN_QUEUE_COUNTS_KEY,
    async (): Promise<QueueCounts> => {
      const [review, submissions, sections] = await Promise.all([
        canReview.value
          ? settle(
              api.GET('/admin/review-items', {
                params: { query: { state: 'pending', limit: 1 } }
              })
            )
          : null,
        canSubmissions.value
          ? settle(
              api.GET('/work-submissions', {
                params: {
                  query: { state: ['pending'], limit: 1, include_total: true }
                }
              })
            )
          : null,
        canSections.value
          ? settle(
              api.GET('/admin/section-requests', {
                params: { query: { state: 'pending' } }
              })
            )
          : null
      ])
      const counts: QueueCounts = {}
      if (review?.ok) {
        counts.moderation = review.data.total
      }
      if (submissions?.ok && submissions.data.total != null) {
        counts.submissions = submissions.data.total
      }
      if (sections?.ok) {
        counts['section-request'] = sections.data.items.length
      }
      return counts
    },
    { lazy: true, server: false, default: (): QueueCounts => ({}) }
  )

  return { counts: data, pending, refresh }
}

export const refreshAdminQueueCounts = () =>
  refreshNuxtData(ADMIN_QUEUE_COUNTS_KEY)

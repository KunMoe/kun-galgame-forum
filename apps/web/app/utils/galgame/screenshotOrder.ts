import type { WorkScreenshot } from '#shared/utils/api/schemas'
import { galgameImageSourceRank } from '~/constants/galgameImageSource'

// DLsite and Getchu carry the same publisher samples in the same order: one
// from each source in turn put every picture beside its own copy (work 41).
// The other sources therefore share one queue, and only VNDB alternates.
export const orderPreviewScreenshots = (
  screenshots: WorkScreenshot[]
): WorkScreenshot[] => {
  const sorted = [...screenshots].sort(
    (a, b) =>
      galgameImageSourceRank(a.site) - galgameImageSourceRank(b.site) ||
      a.sort_order - b.sort_order
  )
  const vndb = sorted.filter((s) => s.site === 'vndb')
  const others = sorted.filter((s) => s.site !== 'vndb')
  return Array.from(
    { length: Math.max(vndb.length, others.length) },
    (_, i) => [...vndb.slice(i, i + 1), ...others.slice(i, i + 1)]
  ).flat()
}

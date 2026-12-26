import { deletedUserName } from '#shared/utils/deletedUser'
import { kungal } from '../../app/config/kungal'
import {
  ANNUAL_RECAP_PERSONA,
  recapStats
} from '../../app/constants/annualRecap'
import { createApiClient } from '../../shared/utils/api/client'
import { settle } from '../../shared/utils/api/problem'
import type {
  AnnualRecap,
  AnnualRecapPersona
} from '../../shared/utils/api/schemas'
import { truncateRunes } from '../../shared/utils/format'
import type { KunOgCard } from './kunOgCard'

// What earned the persona comes right after the index.
export const RECAP_CARD_HIGHLIGHTS: Record<AnnualRecapPersona, string[]> = {
  uploader: ['发布的资源', '资源被下载'],
  critic: ['写下的评分', '玩过的作品'],
  talker: ['话题与回复', '收到的喜欢'],
  player: ['玩过的作品', '写下的评分'],
  collector: ['收藏的作品', '玩过的作品'],
  quizzer: ['答过的题目', '玩过的作品'],
  regular: ['签到的日子', '收藏的作品'],
  cheerleader: ['送出的喜欢', '签到的日子'],
  wanderer: ['签到的日子', '收藏的作品']
}

const cardStats = (recap: AnnualRecap, now: number) => {
  const [index, ...rest] = recapStats(recap, now)
  const highlights = RECAP_CARD_HIGHLIGHTS[recap.persona]
  const rank = (label: string) => {
    const at = highlights.indexOf(label)
    return at < 0 ? highlights.length : at
  }
  return [index!, ...rest.sort((a, b) => rank(a.label) - rank(b.label))].slice(
    0,
    4
  )
}

export const annualRecapToOgCard = (
  recap: AnnualRecap,
  now: number
): KunOgCard => {
  const persona = ANNUAL_RECAP_PERSONA[recap.persona]
  const art = `${kungal.domain.main}/annual-recap`
  return {
    template: 'recap',
    fields: {
      heading: `${recap.year} 年终总结`,
      name: truncateRunes(recap.owner.name ?? deletedUserName, 80),
      avatar: recap.owner.avatar?.url || undefined,
      caption: '获得称号',
      title: persona.title,
      stats: cardStats(recap, now).map(({ label, value }) => ({
        label,
        value: value.toLocaleString('en-US')
      })),
      scene: `${art}/scene/${persona.scene}.webp`,
      figure: `${art}/figure/${persona.figure}.webp`,
      logo: `${art}/cover/logo.webp`
    }
  }
}

export const buildAnnualRecap = async (
  userId: number
): Promise<KunOgCard | null> => {
  const api = createApiClient({
    origin: useRuntimeConfig().apiBaseUrl,
    timeoutMs: 10000
  })
  const result = await settle(
    api.GET('/annual-recaps/{user_id}', {
      params: { path: { user_id: String(userId) } }
    })
  )
  return result.ok ? annualRecapToOgCard(result.data, Date.now()) : null
}

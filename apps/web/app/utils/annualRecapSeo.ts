import type { AnnualRecap } from '#shared/utils/api/schemas'
import {
  ANNUAL_RECAP_INDEX_MAX,
  ANNUAL_RECAP_PERSONA,
  recapDays,
  recapPostCount
} from '~/constants/annualRecap'

const count = (value: number) => value.toLocaleString('en-US')

// What a published recap says about itself outside the page: in search results,
// in a link preview, and to a reader who never turns its pages.
export const recapFacts = (recap: AnnualRecap, now: number): string[] => {
  const { games, ratings, contribution, response, checkin } = recap
  const posts = recapPostCount(recap.discussion)
  return [
    games?.played_count && `玩过 ${count(games.played_count)} 部 Galgame`,
    games?.collected_count && `收藏了 ${count(games.collected_count)} 部`,
    ratings && `写下 ${count(ratings.rating_count)} 份评分`,
    posts > 0 && `发了 ${count(posts)} 条话题、回复和评论`,
    contribution?.resource_count &&
      `发布了 ${count(contribution.resource_count)} 份资源`,
    contribution?.edit_count &&
      `编辑了 ${count(contribution.edit_count)} 个条目`,
    response?.received_like_count &&
      `收到 ${count(response.received_like_count)} 份喜欢`,
    recap.quiz_answers &&
      `答了 ${count(recap.quiz_answers.answer_count)} 道 Galgame 题目`,
    checkin && `签到 ${count(checkin.checkin_count)} 天`,
    `陪伴论坛 ${count(recapDays(recap.joined_at, now))} 天`
  ].filter((fact): fact is string => !!fact)
}

export const recapOgCard = (picture: AnnualRecap['persona'] | 'cover') => ({
  ogImage: `${kungal.domain.main}/annual-recap/og/${picture}.jpg`,
  ogImageSize: { width: 1200, height: 630 }
})

export const recapSeo = (recap: AnnualRecap, now: number) => {
  const name = recap.owner.name ?? '某位群友'
  const persona = ANNUAL_RECAP_PERSONA[recap.persona].title
  const index = recap.galgame_index
  return {
    title: `${name} 的 ${recap.year} 年终总结：${persona}`,
    description: `${name} 在鲲 Galgame 论坛的 ${recap.year} 年：称号「${persona}」，Galgame 指数 ${index.index_score}（满分 ${ANNUAL_RECAP_INDEX_MAX}），在 ${count(index.recap_count)} 人里排第 ${count(index.ranking)}。这一年${recapFacts(recap, now).slice(0, 5).join('，')}。`,
    ...recapOgCard(recap.persona)
  }
}

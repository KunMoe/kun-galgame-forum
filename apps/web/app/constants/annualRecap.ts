import type {
  AnnualRecap,
  AnnualRecapDimension,
  AnnualRecapPersona,
  AnnualSiteMetric
} from '#shared/utils/api/schemas'

// {u} and {U} in a line stand for the reader.
export const ANNUAL_RECAP_NAMES = {
  u: ['杂鱼♡', '臭杂鱼♡', '笨萝莉', '小杂鱼♡'],
  U: [
    '你这个软软的杂鱼♡',
    '你这只臭臭的小杂鱼♡',
    '你这个懒洋洋的笨萝莉',
    '你这条没救的杂鱼♡',
    '你这个嘴硬的臭杂鱼♡',
    '你这个又菜又爱玩的杂鱼♡',
    '你这个呆呆的笨萝莉'
  ]
} as const

export type RecapTextPart = { text: string; isAddress: boolean }

const hashOf = (text: string, seed: number) => {
  let hash = seed ^ 0x811c9dc5
  for (let i = 0; i < text.length; i++) {
    hash = Math.imul(hash ^ text.charCodeAt(i), 0x01000193)
  }
  return hash >>> 0
}

// The seed travels in the payload, so the server and the client pick the same
// names; a new visit draws new ones.
export const recapTextParts = (text: string, seed: number): RecapTextPart[] => {
  const parts: RecapTextPart[] = []
  const last = { u: -1, U: -1 }
  let hash = hashOf(text, seed)
  text.split(/\{(u|U)\}/).forEach((chunk, i) => {
    if (i % 2 === 1) {
      const token = chunk as 'u' | 'U'
      const names = ANNUAL_RECAP_NAMES[token]
      hash = hashOf(String(i), hash)
      let pick = hash % names.length
      if (pick === last[token]) {
        pick = (pick + 1) % names.length
      }
      last[token] = pick
      parts.push({ text: names[pick]!, isAddress: true })
    } else if (chunk) {
      parts.push({ text: chunk, isAddress: false })
    }
  })
  return parts
}

export const recapText = (text: string, seed: number) =>
  recapTextParts(text, seed)
    .map((part) => part.text)
    .join('')

export const ANNUAL_RECAP_PERSONA: Record<
  AnnualRecapPersona,
  { title: string; scene: string; figure: string; description: string }
> = {
  uploader: {
    title: '搬运大魔王',
    scene: 'contribution',
    figure: 'contribution',
    description: '搬完一箱又一箱，嘴上说着好累，手却停不下来。{U}，真好使唤♡'
  },
  critic: {
    title: '毒舌小评委',
    scene: 'ratings',
    figure: 'ratings',
    description:
      '玩完一定要打分，一分都不肯多给。{u}的小本本，作者看了会做噩梦的。'
  },
  talker: {
    title: '论坛话痨',
    scene: 'discussion',
    figure: 'talk-active',
    description: '哪里有楼，哪里就有这张停不下来的嘴。安静三分钟会死吗，{u}？'
  },
  player: {
    title: '通关小机器',
    scene: 'games',
    figure: 'games',
    description:
      '开坑、通关、再开坑，一年全都写在存档里。{U}，有好好晒过太阳吗？'
  },
  collector: {
    title: '囤积癖晚期',
    scene: 'games',
    figure: 'games',
    description:
      '收藏就等于玩过，对吧？嘴硬也没用，书架都快把鲲埋起来了哦，{u}。'
  },
  quizzer: {
    title: '答题小能手',
    scene: 'quiz',
    figure: 'quiz',
    description: '看见题目就走不动路，答对了还要偷偷笑一下。都被看见了哦，{u}。'
  },
  regular: {
    title: '打卡小怪兽',
    scene: 'calendar',
    figure: 'calendar',
    description: '话不多，可是天天来。{U}，到底是来签到的，还是来看鲲的呀？'
  },
  cheerleader: {
    title: '点赞小天使',
    scene: 'response',
    figure: 'response',
    description: '走到哪里赞到哪里，自己却不肯说一声想要。真是个笨拙的{u}。'
  },
  wanderer: {
    title: '潜水小透明',
    scene: 'sister',
    figure: 'talk-quiet',
    description: '安安静静地来，安安静静地走，以为没有人发现？太天真了，{u}。'
  }
}

// The recap counts its days in Beijing time whoever reads it, so it prints
// them in Beijing time too.
const beijing = (iso: string) => {
  const parts = new Intl.DateTimeFormat('en-US', {
    timeZone: 'Asia/Shanghai',
    year: 'numeric',
    month: 'numeric',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23'
  }).formatToParts(new Date(iso))
  return (type: Intl.DateTimeFormatPartTypes) =>
    parts.find((part) => part.type === type)?.value ?? ''
}

export const recapDateText = (iso: string) => {
  const of = beijing(iso)
  return ` ${of('year')} 年 ${of('month')} 月 ${of('day')} 日`
}

// Empty once the numbers cover the whole year.
export const recapCountedText = (iso: string, year: number) => {
  const part = beijing(iso)
  return Number(part('year')) > year
    ? ''
    : `数据截至 ${part('month')} 月 ${part('day')} 日`
}

export const recapNightText = (iso: string) => {
  const of = beijing(iso)
  return `${of('month')} 月 ${of('day')} 日凌晨 ${of('hour')}:${of('minute')}`
}

export const recapSeconds = (joinedAt: string, now: number) =>
  Math.max(0, Math.floor((now - Date.parse(joinedAt)) / 1000))

export const recapDays = (joinedAt: string, now: number) =>
  Math.floor(recapSeconds(joinedAt, now) / 86_400)

export const recapPostCount = (d: AnnualRecap['discussion']) =>
  d.topic_count + d.reply_count + d.comment_count

type Games = NonNullable<AnnualRecap['games']>

export const recapGamesHeadline = (g: Games) => {
  if (g.played_count > 0) {
    return { before: '今年玩过', value: g.played_count, unit: '部 Galgame' }
  }
  if (g.collected_count > 0) {
    return {
      before: '今年收藏了',
      value: g.collected_count,
      unit: '部 Galgame'
    }
  }
  if (g.wished_count > 0) {
    return { before: '今年想玩', value: g.wished_count, unit: '部 Galgame' }
  }
  return {
    before: '今年点赞了',
    value: g.liked_work_count,
    unit: '部 Galgame'
  }
}

export const ANNUAL_RECAP_INDEX_MAX = 1007

export const ANNUAL_RECAP_DIMENSION: Record<
  AnnualRecapDimension,
  { label: string; hint: string }
> = {
  play: { label: '游玩', hint: '玩过和通关的作品' },
  shelf: { label: '收藏', hint: '收藏、想玩和点赞的作品' },
  taste: { label: '品鉴', hint: '写下的评分，答对的题目' },
  talk: { label: '交流', hint: '话题、回复和评论，三个站都算' },
  contribute: { label: '贡献', hint: '资源、补丁、编辑和出题' },
  bond: { label: '羁绊', hint: '签到、收到的喜欢和陪伴的时间' }
}

export const ANNUAL_SITE_METRIC: Record<
  AnnualSiteMetric,
  { label: string; unit: string }
> = {
  user: { label: '注册账号', unit: '个' },
  topic: { label: '话题', unit: '个' },
  reply: { label: '回复', unit: '条' },
  comment: { label: '评论', unit: '条' },
  work: { label: 'Galgame', unit: '部' },
  resource: { label: '资源', unit: '份' },
  rating: { label: '评分', unit: '份' }
}

export const recapGrowthText = (now: number, last: number | null) => {
  if (!last) {
    return ''
  }
  const ratio = now / last
  if (ratio >= 3) {
    return `去年的 ${ratio.toFixed(1)} 倍`
  }
  const percent = Math.round((ratio - 1) * 100)
  return percent >= 0 ? `比去年多 ${percent}%` : `比去年少 ${-percent}%`
}

// What the repositories are, for a reader who has never opened GitHub.
export const ANNUAL_RECAP_REPOSITORY: Record<string, string> = {
  'kun-galgame-forum': '就是现在这个论坛',
  'nextmoe-infra': '账号、图片与资料的底座',
  'kun-galgame-patch': '补丁站 moyu',
  'kun-galgame-stickers': '表情包',
  'kun-ui': '网页组件库',
  'kun-ui-flutter': 'App 组件库',
  'kun-editor': '编辑器',
  'kun-galgame-vue': '论坛的上一代前端',
  'kun-galgame-koa': '论坛的上一代后端',
  'kun-galgame-nav-solid': '导航站',
  'nextmoe-link-shortener': '短链接',
  'nextmoe-edit-ui': '资料编辑器（已退役）'
}

export type RecapPosterStat = { label: string; value: number }

// Numbers only. A picture leaves the site for good, so it never names a work or
// a topic, and it leaves games out for an owner who keeps them private.
export const recapStats = (
  recap: AnnualRecap,
  now: number
): RecapPosterStat[] => {
  const games = recap.games?.is_private ? null : recap.games
  return [
    { label: 'Galgame 指数', value: recap.galgame_index.index_score },
    { label: '陪伴鲲的天数', value: recapDays(recap.joined_at, now) },
    { label: '玩过的作品', value: games?.played_count ?? 0 },
    { label: '收藏的作品', value: games?.collected_count ?? 0 },
    { label: '写下的评分', value: recap.ratings?.rating_count ?? 0 },
    { label: '话题与回复', value: recapPostCount(recap.discussion) },
    { label: '发布的资源', value: recap.contribution?.resource_count ?? 0 },
    { label: '资源被下载', value: recap.contribution?.download_count ?? 0 },
    { label: '收到的喜欢', value: recap.response?.received_like_count ?? 0 },
    { label: '签到的日子', value: recap.checkin?.checkin_count ?? 0 },
    { label: '答过的题目', value: recap.quiz_answers?.answer_count ?? 0 },
    { label: '送出的喜欢', value: recap.response?.given_reaction_count ?? 0 },
    { label: '编辑的条目', value: recap.contribution?.edit_count ?? 0 }
  ].filter((stat) => stat.value > 0)
}

export const recapPosterStats = (recap: AnnualRecap, now: number) =>
  recapStats(recap, now).slice(0, 8)

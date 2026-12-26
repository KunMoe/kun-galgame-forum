import type {
  AnnualRecap,
  AnnualRecapDimension,
  AnnualRecapPersona,
  AnnualSiteMetric
} from '#shared/utils/api/schemas'

export const ANNUAL_RECAP_ADDRESSES = ['杂鱼♡', '臭杂鱼♡', '笨萝莉'] as const

export type RecapTextPart = { text: string; isAddress: boolean }

const hashOf = (text: string, seed: number) => {
  let hash = seed ^ 0x811c9dc5
  for (let i = 0; i < text.length; i++) {
    hash = Math.imul(hash ^ text.charCodeAt(i), 0x01000193)
  }
  return hash >>> 0
}

// {u} stands for the reader. The seed travels in the payload, so the server and
// the client pick the same names; a new visit draws new ones.
export const recapTextParts = (text: string, seed: number): RecapTextPart[] => {
  const parts: RecapTextPart[] = []
  let hash = hashOf(text, seed)
  let last = -1
  text.split('{u}').forEach((chunk, i) => {
    if (i > 0) {
      hash = hashOf(String(i), hash)
      let pick = hash % ANNUAL_RECAP_ADDRESSES.length
      if (pick === last) {
        pick = (pick + 1) % ANNUAL_RECAP_ADDRESSES.length
      }
      last = pick
      parts.push({ text: ANNUAL_RECAP_ADDRESSES[pick]!, isAddress: true })
    }
    if (chunk) {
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
  { title: string; mascot: string; description: string }
> = {
  uploader: {
    title: '搬运大魔王',
    mascot: 'contribution',
    description: '资源是{u}搬的，条目是{u}修的，鲲只负责坐在旁边夸夸。'
  },
  critic: {
    title: '毒舌小评委',
    mascot: 'rating',
    description: '玩完一定要打分，{u}的小本本上记满了每一部的好与坏。'
  },
  talker: {
    title: '论坛话痨',
    mascot: 'talk-active',
    description: '哪里有楼哪里就有{u}，论坛的热闹有一份是{u}吵出来的。'
  },
  player: {
    title: '通关小机器',
    mascot: 'shelf',
    description: '开坑、通关、再开坑，{u}的这一年是用存档写成的。'
  },
  collector: {
    title: '囤积癖晚期',
    mascot: 'shelf',
    description: '收藏等于玩过，对吧？{u}的书架已经快把鲲埋起来了。'
  },
  quizzer: {
    title: '答题小能手',
    mascot: 'quiz',
    description: '看到题目就走不动路，{u}是不是偷偷背过答案？'
  },
  regular: {
    title: '打卡小怪兽',
    mascot: 'checkin',
    description: '话不多，但是天天来。{u}按下的每一个章，鲲都数过。'
  },
  cheerleader: {
    title: '点赞小天使',
    mascot: 'response',
    description: '走到哪里赞到哪里，好多人的一天是被{u}点亮的。'
  },
  wanderer: {
    title: '潜水小透明',
    mascot: 'talk-quiet',
    description: '安安静静地来，安安静静地走，但是鲲看见{u}了哦。'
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
    return { before: '今年{u}玩过', value: g.played_count, unit: '部 Galgame' }
  }
  if (g.collected_count > 0) {
    return {
      before: '今年{u}收藏了',
      value: g.collected_count,
      unit: '部 Galgame'
    }
  }
  if (g.wished_count > 0) {
    return { before: '今年{u}想玩', value: g.wished_count, unit: '部 Galgame' }
  }
  return {
    before: '今年{u}点赞了',
    value: g.liked_work_count,
    unit: '部 Galgame'
  }
}

export const recapGamesTrait = (g: Games) => {
  const shelved = g.collected_count + g.wished_count
  if (g.played_count === 0) {
    return shelved >= 30
      ? '囤了这么多，却一部都没标记玩过。{u}的书架是拿来供着的吗？'
      : '一部都没标记玩过，{u}是忘了记，还是真的没时间玩？'
  }
  if (shelved >= 30 && shelved >= g.played_count * 8) {
    return '买得快、收得快、玩得慢，{u}是典型的囤积癖。'
  }
  if (g.played_count >= 5 && g.finished_count >= g.played_count * 0.7) {
    return '开了坑就会填完，{u}意外地很靠谱嘛。'
  }
  if (g.played_count >= 8 && g.finished_count <= g.played_count * 0.3) {
    return '到处开坑，到处不填，{u}的存档在哭哦。'
  }
  if (g.wished_count >= 20) {
    return '想玩清单已经能绕鲲一圈了，{u}打算什么时候动手？'
  }
  return '不紧不慢，按自己的节奏玩，{u}很懂享受嘛。'
}

export const recapRatingTrait = (r: NonNullable<AnnualRecap['ratings']>) => {
  const diff = r.average_overall - r.site_average_overall
  if (diff >= 0.6) {
    return '比全站平均高出一截，{u}嘴上嫌弃，手上给的全是高分。'
  }
  if (diff <= -0.6) {
    return '比全站平均低了一截，{u}好严格，作者看了要哭的。'
  }
  return '和全站平均差不多，{u}的口味意外地很大众嘛。'
}

export const ANNUAL_RECAP_TALKATIVE = 10

export const recapTalkTrait = (posts: number) => {
  if (posts === 0) {
    return {
      before: '一句话都没说过。看起来{u}是不擅长交流的',
      after: '同学。'
    }
  }
  if (posts < ANNUAL_RECAP_TALKATIVE) {
    return {
      before: '看起来{u}是不擅长交流的',
      after: '同学，明年多说两句嘛。'
    }
  }
  if (posts < 100) {
    return { before: '看起来{u}是很活跃的', after: '同学，鲲记住这个名字了。' }
  }
  return { before: '论坛有一半的声音都是{u}吧？说的就是', after: '同学。' }
}

export const recapQuizTrait = (q: NonNullable<AnnualRecap['quiz_answers']>) => {
  const rate = q.correct_count / q.answer_count
  if (rate >= 0.8) {
    return '正确率高得可疑，{u}是不是开挂了？'
  }
  if (rate >= 0.5) {
    return '对的比错的多，{u}勉强算是及格。'
  }
  return '错的比对的多，{u}果然是杂鱼呢。'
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

export const recapRankLine = (rank: number, total: number) => {
  if (rank === 1) {
    return '第一名！今年最懂 Galgame 的就是{u}，鲲甘拜下风。'
  }
  if (rank <= 10) {
    return '前十名！{u}藏得好深，平时怎么都不说？'
  }
  if (rank <= total * 0.1) {
    return '排在最前面的一成，{u}原来是高手。'
  }
  if (rank <= total * 0.5) {
    return '比一半以上的人都要靠前，{u}还不错嘛。'
  }
  return '名次有点靠后，不过{u}明年还有机会，鲲看好哦。'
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
  'kun-touchgal-next': 'TouchGal',
  'nextmoe-infra': '账号、图片与资料的底座',
  'kun-galgame-patch': '补丁站 moyu',
  'kun-galgame-stickers': '表情包',
  'kun-ui': '网页组件库',
  'kun-ui-flutter': 'App 组件库',
  'kun-editor': '编辑器',
  'kun-galgame-vue': '论坛的上一代前端',
  'kun-galgame-koa': '论坛的上一代后端',
  'kun-galgame-nav-solid': '导航站',
  'nextmoe-link-shortener': '短链接'
}

export const recapDrawLine = (points: number) => {
  if (points >= 870) {
    return '百里挑一的手气！{u}今年的运气是不是全用在这里了？'
  }
  if (points >= 450) {
    return '好多！{u}偷偷拜过鲲对不对？'
  }
  if (points >= 150) {
    return '还不错嘛，{u}拿去买点喜欢的东西吧。'
  }
  return '才这么一点，{u}的手气果然是杂鱼级别的呢。'
}

export type RecapPosterStat = { label: string; value: number }

// Numbers only. A picture leaves the site for good, so it never names a work or
// a topic, and it leaves games out for an owner who keeps them private.
export const recapPosterStats = (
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
  ]
    .filter((stat) => stat.value > 0)
    .slice(0, 8)
}

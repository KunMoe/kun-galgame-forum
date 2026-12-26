import type { AnnualRecap } from '#shared/utils/api/schemas'

// What the mascots say. {u} is a short name for the reader and {U} a longer
// one; most sentences go without either, because a name in every line stops
// being teasing. 鲲 is smug and lazy, 莲 cold and exact, 琥珀 polite with an
// edge, 白花 shy and honest to a fault.

type Section<K extends keyof AnnualRecap> = NonNullable<AnnualRecap[K]>

const n = (value: number) => value.toLocaleString('en-US')

export const daysLine = (days: number) =>
  `哎呀呀，整整 ${n(days)} 天，一直赖在这里没走呢。该说是专情好，还是说……没有别的地方可以去？♡ 开玩笑的。谢谢{u}，一直陪着鲲。`

export const sitesLine = (sites: AnnualRecap['sites']) => {
  if (!sites.has_visited_moyu && !sites.has_visited_letmoe) {
    return '今年天天泡在 kungal，moyu 和 LetMoe 却一次都没有登录过。{U}，是不敢敲门吗？附属站和友站用同一个账号就能进。……要我领路的话，就直说。'
  }
  return sites.has_visited_letmoe
    ? '附属站 moyu，今年一次都没有登录过。汉化补丁都摆好了等着，{u}却连门在哪里都不知道。……真拿这种人没办法，往这边走。'
    : '友站 LetMoe，今年一次都没有登录过。琥珀在门口站了一整年哦？{U}，好歹去打个招呼吧。'
}

export const gamesLine = (g: Section<'games'>) => {
  const shelved = g.collected_count + g.wished_count
  if (g.played_count === 0) {
    return shelved >= 30
      ? '那、那个……收了这么多，一部都没有玩过吗？白花数了三遍哦。{U}，书架不是拿来供着的……'
      : '一部都没有标记玩过呢。是忘记写了，还是太忙了？没、没关系，白花不会告诉别人的。……大概。'
  }
  if (shelved >= 30 && shelved >= g.played_count * 8) {
    return `囤了 ${n(shelved)} 部，玩过 ${n(g.played_count)} 部……白花数学不好，可是照这样，要玩到下辈子去了吧？{U}。`
  }
  if (g.played_count >= 5 && g.finished_count >= g.played_count * 0.7) {
    return '开过的坑，都好好填完了……白花有一点意外。原来{u}也有这么靠谱的时候呀。'
  }
  if (g.played_count >= 8 && g.finished_count <= g.played_count * 0.3) {
    return '到处都是开了个头就丢下的存档……它们晚上会哭的哦？好狠心，{u}。'
  }
  if (g.wished_count >= 20) {
    return '想玩的清单，已经可以绕鲲一圈了。明年会玩的，对吧？……对吧？白花记在小本子上了哦。'
  }
  return '不快也不慢，按自己的步调在玩呢。白花觉得很好……虽然有一点普通。啊，普通是在夸奖哦？'
}

export const ratingsLine = (r: Section<'ratings'>) => {
  const average = r.average_overall.toFixed(2)
  const diff = r.average_overall - r.site_average_overall
  if (diff >= 0.6) {
    return `平均 ${average} 分，比全站高出一截。嘴上那么挑剔，手倒是软得很嘛。{U}，是不是被可爱的立绘骗走的？`
  }
  if (diff <= -0.6) {
    return `平均 ${average} 分，比全站低了一截。哼，要求这么高，倒是自己做一部出来看看啊，{u}。……不过，我不讨厌严格的人。`
  }
  return '和全站的平均几乎一模一样。真是毫无个性的品味呢，{u}。怎么，生气了？那明年就打一个让我刮目相看的分数。'
}

export const TALKATIVE = 10

export const talkLine = (posts: number, name: string) => {
  if (posts === 0) {
    return `一整年……一句话都没有说过呢。看起来，${name} 同学是不擅长交流的类型？没关系，白花也是。……可是，连白花都说过一句哦。`
  }
  if (posts < TALKATIVE) {
    return `只说了 ${n(posts)} 句……看起来，${name} 同学不太擅长交流呢。{U}，明年可以从「早上好」开始练习。白花会回的。……大概。`
  }
  if (posts < 100) {
    return `诶～看起来 ${name} 同学很活跃嘛！说了 ${n(posts)} 句，是不是没人理就会寂寞得睡不着呀？真拿{u}没办法，鲲就勉为其难地听着吧。`
  }
  return `${n(posts)} 句！论坛有一半的声音，都是 ${name} 同学吵出来的吧？{U}，嘴巴一刻都停不下来呢。噗噗，明年也吵给鲲听～`
}

export const contributionLine = (c: Section<'contribution'>) => {
  if (c.download_count >= 1000) {
    return `${n(c.download_count)} 次下载……有这么多人在张着嘴等呢。一边喊累，一边又跑去搬下一箱，真是个好使唤的孩子♡ 辛苦了哦，{u}。`
  }
  if (c.resource_count > 0) {
    return '一箱一箱地搬过来，汗都没顾上擦呢。{U}，不夸一下就会闹别扭吧？好好好，真厉害，真厉害。'
  }
  return '悄悄把错的地方都改好了，却一声也没有吭。是想等着被发现，再顺便挨一顿夸吧？被琥珀逮到了哦，{u}。'
}

export const sisterLine = () =>
  '哎呀，在隔壁也踩了不少脚印呢。这边也要，那边也要，{u}还真是贪心。嘛，反正都是自家人，这次就不追究了。'

export const responseLine = (r: Section<'response'>) => {
  const received = r.received_like_count + r.received_upvote_count
  if (received === 0) {
    return '光顾着喜欢别人，自己一份都没有收到……是、是笨蛋吗？……给。这一份是白花补的。不许问为什么，{u}。'
  }
  if (r.given_reaction_count > received * 2) {
    return '送出去的，比收到的多好多……原来{u}是会偷偷对别人好的类型呀。被白花看穿了哦。'
  }
  if (received >= 100) {
    return `${n(received)} 份……原来有这么多人，眼光都不太好呢。开、开玩笑的。可以稍微得意一下，就一下下哦，{u}。`
  }
  return '每一份，都是真的有人按下去的哦。{U}，要好好收着。……弄丢了，白花会生气的。'
}

export const quizLine = (q: Section<'quiz_answers'>) => {
  const rate = Math.round((q.correct_count / q.answer_count) * 100)
  if (rate >= 80) {
    return `${rate}%？答得这么顺，是偷偷背过答案吧。哼，老实承认的话，我可以当作没看见，{u}。`
  }
  if (rate >= 50) {
    return `${rate}%。及格是及格了，不过也就只是及格。{U}，这种程度就满足了吗？`
  }
  return `${rate}%……闭着眼睛选，也不至于这样吧。真亏{u}好意思答了 ${n(q.answer_count)} 题。……这份毅力，我倒是承认。`
}

export const calendarLine = (checkins: number) => {
  if (checkins === 0) {
    return '一次签到都没有？！该不会不知道有萌萌点可以领吧？噗，送到嘴边的都不会吃，{u}～'
  }
  if (checkins >= 100) {
    return `${n(checkins)} 天！天天准时跑过来让鲲盖章，该不会是一天见不到鲲就不行吧？诶嘿～ 真是没救了呢，{u}♪`
  }
  return `来盖过 ${n(checkins)} 次章。剩下的日子都跑到哪里野去了呀，{U}？鲲又没有在等……才没有在等哦！`
}

export const indexLine = (rank: number, total: number) => {
  if (rank === 1) {
    return '第一名。……哼，偶尔也会有这种事。把尾巴收一收，{u}。明年我会一直盯着的。'
  }
  if (rank <= 10) {
    return `第 ${n(rank)} 名。藏得够深的嘛，{U}。这么会玩，平时怎么一声都不吭？`
  }
  if (rank <= total * 0.1) {
    return '排在最前面的一成，不算丢人。……这是在夸奖，听不出来吗，{u}？'
  }
  if (rank <= total * 0.5) {
    return '比一半的人强一点点。也就一点点。{U}，要是肯认真一次，说不定能让我多看一眼。'
  }
  return `第 ${n(rank)} 名。这个分数……是专程来垫底的吗，{u}？哼，明年要是还这样，我可真要笑出声了。`
}

export const growthLine = () =>
  '鲲……长大了好多。来了这么多新朋友，{u}会不会觉得有点挤？没关系，老位置，白花都留着呢。……点一下卡片，可以看见每个月的样子哦。'

export const openSourceLine = () =>
  '论坛、补丁站和底座，代码都摆在那里。看不看得懂，就是{u}的事了。……点个 star 总会吧？不会的话，我可以教。只教一次。'

export const appLine = () =>
  '嘘——过来一点。明年，kungal App 就要登场啦！躺在被窝里也逃不出鲲的手心了呢，噗噗♡ 还没有做好哦，{u}急也没有用～'

export const drawLine = (points: number | null) => {
  if (points === null) {
    return '感谢有{u}陪着鲲。……干、干嘛，鲲偶尔也是会说谢谢的啦！喏，扭蛋机借出来转一次。转出什么都不许哭哦？'
  }
  if (points >= 500) {
    return `大、大奖？！${n(points)}？！两百颗里才藏着一颗的，怎么偏偏被{U}转到了……还给鲲！……开玩笑的啦。拿好，不许到处炫耀♡`
  }
  if (points > 300) {
    return `骗人的吧？！${n(points)}？！鲲的扭蛋机是不是坏掉了……{U}，今年的运气肯定已经全部用光了，噗噗。`
  }
  if (points >= 170) {
    return `哼～ ${n(points)} 呀，手气还不错嘛。不许得意，那是因为鲲的扭蛋机好，跟{u}可没有关系。`
  }
  if (points >= 90) {
    return `${n(points)}，普普通通，跟{u}很配呢～ 拿去买糖吃吧。`
  }
  return `噗……哈哈哈！才 ${n(points)}！{U}，连手气都是杂鱼级别的呢～ 好啦好啦，不哭不哭。`
}

export const feedbackLine = () =>
  '对 kungal，还有 nextmoe 的一切，{u}有什么反馈和建议吗？什么都可以写哦。写得太过分的话，琥珀会笑着念给大家听的♡ ……开玩笑的，只有管理员看得到。'

export const endingLine = () =>
  '好啦，全部看完了！居然真的翻到了最后一页，{u}果然很闲嘛。……明年也要来哦。不来的话，鲲就自己找上门去。'

export const visitorEndingLine = () =>
  '偷看别人的一年，看得还开心吗，{u}？想看自己的，就自己去翻呀。鲲可是每一个人的都写了……嗯，差不多每一个人。'

export const absentLine = () =>
  '哈～？翻来翻去全是白的。{U}，这一年到底躲到哪里偷懒去了呀？……努力一点，明年再来。这一页，鲲先给{u}留着♡'

export const signInLine = () =>
  '站住。门口那只，先报上名字。……不登录的话，谁分得清是哪一只{u}。登录了就放行，规矩而已，才不是想知道名字。'

export const lostLine = () =>
  '鲲翻了半天，没有翻出来……才、才不是弄丢了！过一会儿再来翻一次，{u}不许笑！'

export type RecapSpeaker = 'kun' | 'ren' | 'kohaku' | 'shirohana'

// cue: the mark that hops at the end of a line, waiting for the next page.
export const RECAP_SPEAKER: Record<
  RecapSpeaker,
  { name: string; cue: string }
> = {
  kun: { name: '鲲', cue: 'lucide:droplet' },
  ren: { name: '莲', cue: 'lucide:pencil' },
  kohaku: { name: '琥珀', cue: 'lucide:flower-2' },
  shirohana: { name: '白花', cue: 'lucide:paw-print' }
}

// One day with the mascots, dawn to New Year's fireworks: a page's place in the
// recap and the hour on its corner move together.
export const RECAP_SCENE = {
  opening: { title: '年终总结', english: 'GOOD MORNING', time: '05:12' },
  days: { title: '相伴的日子', english: 'TOGETHER', time: '07:30' },
  sites: { title: '隔壁的门', english: 'NEXT DOOR', time: '09:05' },
  games: { title: '书架', english: 'COLLECTION', time: '10:20' },
  ratings: { title: '评分簿', english: 'REVIEW', time: '11:45' },
  discussion: { title: '说过的话', english: 'VOICE', time: '12:50' },
  contribution: { title: '搬运', english: 'DELIVERY', time: '14:10' },
  sister: { title: '隔壁的脚印', english: 'FOOTPRINTS', time: '15:25' },
  response: { title: '收到的喜欢', english: 'LOVE LETTER', time: '16:00' },
  quiz: { title: '问答', english: 'QUIZ SHOW', time: '16:40' },
  growth: { title: '长大了', english: 'GROWTH', time: '17:05' },
  calendar: { title: '盖章', english: 'EVERY DAY', time: '17:30' },
  index: { title: '指数', english: 'SCORE', time: '18:20' },
  'open-source': { title: '开源', english: 'OPEN SOURCE', time: '20:15' },
  app: { title: '明年', english: 'COMING NEXT', time: '21:00' },
  draw: { title: '扭蛋', english: 'LUCKY DRAW', time: '22:07' },
  feedback: { title: '写给鲲', english: 'LETTER', time: '23:20' },
  ending: { title: '称号', english: 'SEE YOU', time: '00:00' },
  // In place of a recap, so no hour of the day belongs to them.
  absent: { title: '白纸一张', english: 'BLANK PAGE', time: '' },
  'sign-in': { title: '报上名来', english: 'WHO IS IT', time: '' },
  lost: { title: '翻不到了', english: 'LOST PAGE', time: '' }
} satisfies Record<string, { title: string; english: string; time: string }>

export type RecapSceneName = keyof typeof RECAP_SCENE

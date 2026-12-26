import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import { BULK_CRAWLERS, isBulkCrawler } from './bulkCrawlers'

describe('isBulkCrawler', () => {
  it('turns away the ones that only take', () => {
    for (const agent of [
      'Mozilla/5.0 (compatible; ExaSearchBot/1.0; +https://crawler.exa.ai/)',
      'Mozilla/5.0 (Linux; Android 5.0) AppleWebKit/537.36 (compatible; Bytespider; spider-feedback@bytedance.com)'
    ]) {
      expect(isBulkCrawler(agent), agent).toBe(true)
    }
  })

  it('lets in readers, search engines and link previews', () => {
    for (const agent of [
      undefined,
      '',
      'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36',
      'Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)',
      'Mozilla/5.0 (compatible; bingbot/2.0; +http://www.bing.com/bingbot.htm)',
      'Mozilla/5.0 (compatible; Baiduspider/2.0; +http://www.baidu.com/search/spider.html)',
      'Mozilla/5.0 (compatible; YandexBot/3.0; +http://yandex.com/bots)',
      'Twitterbot/1.0',
      'TelegramBot (like TwitterBot)',
      'Mozilla/5.0 (compatible; Discordbot/2.0; +https://discordapp.com)',
      'facebookexternalhit/1.1'
    ]) {
      expect(isBulkCrawler(agent), agent).toBe(false)
    }
  })

  it('says the same in robots.txt', () => {
    const robots = readFileSync('public/robots.txt', 'utf8')
    for (const name of BULK_CRAWLERS) {
      expect(robots).toContain(`User-agent: ${name}\n`)
    }
  })
})

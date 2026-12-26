// They fetch pages by the thousand and send no readers back. On the evening of
// 2026-12-26 ExaSearchBot alone was 23% of the pages rendered, all of them the
// slowest kind, while people waited 8 to 20 seconds. Search engines, and the
// bots that draw a card for a posted link, must never be listed here.
export const BULK_CRAWLERS = [
  'ExaSearchBot',
  'Bytespider',
  'DataForSeoBot',
  'DotBot',
  'LinkupBot',
  'ElevenlabsCrawler',
  'SemrushBot',
  'AhrefsBot',
  'MJ12bot',
  'BLEXBot'
]

const pattern = new RegExp(BULK_CRAWLERS.join('|'), 'i')

export const isBulkCrawler = (userAgent: string | undefined) =>
  !!userAgent && pattern.test(userAgent)

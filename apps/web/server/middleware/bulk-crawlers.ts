import { isBulkCrawler } from '../utils/bulkCrawlers'

export default defineEventHandler((event) => {
  if (!isBulkCrawler(getHeader(event, 'user-agent'))) return
  setResponseStatus(event, 403)
  setHeader(event, 'Content-Type', 'text/plain; charset=utf-8')
  return 'Bulk crawling is not allowed. See /robots.txt'
})

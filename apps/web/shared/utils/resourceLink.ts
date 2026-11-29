const CODE_PATTERNS = [
  /提取码\s*[：:]\s*([a-zA-Z0-9]+)/g,
  /访问码\s*[：:]\s*([a-zA-Z0-9]+)/g,
  /pwd\s*[：:=]\s*([a-zA-Z0-9]+)/gi
]

const FALLBACK_CODE_PATTERN =
  /(?<!解压缩?|压缩包?)密码\s*[：:]\s*([a-zA-Z0-9]+)/g

const PASSWORD_PATTERNS = [
  /解压码\s*[：:]\s*([^\s,，]+)/g,
  /(?:解压缩?|压缩包?)密码\s*[：:]\s*([^\s,，]+)/g,
  /unzip(?:\s*code|\s*password)?\s*[：:=]\s*([^\s,，]+)/gi
]

const URL_BODY = String.raw`[^\s<>"'，。！？、；：【】（）\u4e00-\u9fff]+`

const ED2K_FILE = String.raw`ed2k:\/\/\|file\|[^|\r\n]+\|[0-9]+\|[0-9a-f]{32}\|(?:[^|\s]+\|)*\/?`

const LINK_RE = new RegExp(
  String.raw`(?:${ED2K_FILE}|(?:https?|ftp|ftps|thunder|ed2k):\/\/${URL_BODY}|magnet:\??${URL_BODY})`,
  'gi'
)

const ED2K_FILE_LINK_RE = new RegExp(`^${ED2K_FILE}$`, 'i')

const TRAILING_PUNCTUATION_RE = /[,.!?，。！？、；：」』"'`\]】）>]+$/

export const RESOURCE_PROVIDER_KEYS = [
  'baidu',
  'aliyun',
  'quark',
  'pan123',
  'tianyiyun',
  'caiyun',
  'xunlei',
  'uc',
  'lanzou',
  'other'
] as const

export type ResourceProviderKey = (typeof RESOURCE_PROVIDER_KEYS)[number]

const PROVIDER_KEY_PATTERNS: readonly {
  key: Exclude<ResourceProviderKey, 'other'>
  patterns: readonly string[]
}[] = [
  {
    key: 'baidu',
    patterns: ['pan.baidu.com', 'tieba.baidu.com', 'pan.baidu.', 'baidu.com']
  },
  {
    key: 'aliyun',
    patterns: ['alipan.com', 'aliyun', 'aliyundrive', 'aliyuncs', 'aliyunpan']
  },
  { key: 'quark', patterns: ['pan.quark.cn', 'quark.cn', 'quark'] },
  {
    key: 'pan123',
    patterns: [
      '123pan',
      '123684',
      '123865',
      '123912',
      '123912.com',
      '123684.com',
      '123865.com',
      '123pan.cn',
      'vip.123pan'
    ]
  },
  { key: 'tianyiyun', patterns: ['cloud.189.cn', '189.cn', 'ecloud.189.cn'] },
  { key: 'caiyun', patterns: ['caiyun.139.com', 'yun.139.com', '139.com'] },
  { key: 'xunlei', patterns: ['pan.xunlei.com', 'xunlei.com'] },
  { key: 'uc', patterns: ['drive.uc.cn', 'uc.cn'] },
  {
    key: 'lanzou',
    patterns: [
      'lanzou.com',
      'lanzous.com',
      'lanzoux.com',
      'lanzoui.com',
      'lanzouw.com',
      'lanzouj.com',
      'lanzouu.com',
      'lanzouq.com'
    ]
  }
]

const PROVIDER_KEY_LABELS: Record<ResourceProviderKey, string> = {
  baidu: '百度网盘',
  aliyun: '阿里云盘',
  quark: '夸克网盘',
  pan123: '123盘',
  tianyiyun: '天翼云盘',
  caiyun: '和彩云',
  xunlei: '迅雷网盘',
  uc: 'UC网盘',
  lanzou: '蓝奏云',
  other: '其他 (自建网盘等不限速)'
}

export const detectProviderKeyFromURL = (url: string): ResourceProviderKey => {
  if (!url) return 'other'
  const s = url.toLowerCase()
  for (const entry of PROVIDER_KEY_PATTERNS) {
    for (const pattern of entry.patterns) {
      if (s.includes(pattern)) return entry.key
    }
  }
  return 'other'
}

export interface ParsedResourceLinks {
  links: string[]
  code: string
  password: string
  providers: string[]
}

export interface ApplyResourceLinkPasteInput {
  pasted: string
  existingLinks: string[]
  existingCode: string
  existingPassword: string
  replaceAll: boolean
}

export interface ApplyResourceLinkPasteResult {
  applied: boolean
  links: string[]
  code: string
  password: string
  providers: string[]
  notify: string
  warning: string
}

const unique = (values: string[]): string[] => {
  const seen = new Set<string>()
  const out: string[] = []
  for (const value of values) {
    if (!value || seen.has(value)) continue
    seen.add(value)
    out.push(value)
  }
  return out
}

const collectMatches = (input: string, patterns: RegExp[]): string[] => {
  const out: string[] = []
  for (const pattern of patterns) {
    const re = new RegExp(
      pattern.source,
      pattern.flags.includes('g') ? pattern.flags : `${pattern.flags}g`
    )
    for (const match of input.matchAll(re)) {
      if (match[1]) out.push(match[1])
    }
  }
  return unique(out)
}

const count = (text: string, char: string): number =>
  text.split(char).length - 1

const cleanMatchedUrl = (raw: string): string => {
  let url = raw.replace(TRAILING_PUNCTUATION_RE, '')
  while (url.endsWith(')') && count(url, ')') > count(url, '(')) {
    url = url.slice(0, -1).replace(TRAILING_PUNCTUATION_RE, '')
  }
  return url
}

export const isEd2kFileLink = (url: string): boolean =>
  ED2K_FILE_LINK_RE.test(url)

const MINI_PROGRAM_HOSTS = new Set(['wxaurl.cn', 'wxmpurl.cn'])
const IMAGE_PATH_RE = /\.(?:png|jpe?g|gif|webp|bmp|avif|heic|heif|svg)$/i

export const isQRCodeShareLink = (raw: string): boolean => {
  try {
    const url = new URL(raw.trim())
    return (
      MINI_PROGRAM_HOSTS.has(url.hostname.toLowerCase()) ||
      IMAGE_PATH_RE.test(url.pathname)
    )
  } catch {
    return false
  }
}

// The code of cloud.189.cn/web/share?code= is the share id, not its 访问码.
const parseCodeFromSearchParams = (url: URL): string =>
  url.searchParams.get('pwd') ||
  url.searchParams.get('password') ||
  (detectProviderKeyFromURL(url.hostname) === 'tianyiyun'
    ? ''
    : url.searchParams.get('code')) ||
  ''

export const splitResourceLinkText = (raw: string): string[] =>
  raw
    .split(/[,，]/)
    .map((item) => item.trim())
    .filter(Boolean)

const extractUrls = (input: string): string[] => {
  const re = new RegExp(LINK_RE.source, 'gi')
  const links: string[] = []
  for (const match of input.matchAll(re)) {
    const url = cleanMatchedUrl(match[0] ?? '')
    if (url) links.push(url)
  }
  return unique(links)
}

export const parseResourceLinks = (input: string): ParsedResourceLinks => {
  const trimmed = input.trim()
  if (!trimmed) {
    return { links: [], code: '', password: '', providers: [] }
  }

  const links = extractUrls(trimmed)
  const queryCodes: string[] = []
  for (const link of links) {
    try {
      const code = parseCodeFromSearchParams(new URL(link))
      if (code) queryCodes.push(code)
    } catch {
      /* query codes need a parseable URL; the matched link is still kept */
    }
  }

  const textCodes = collectMatches(trimmed, CODE_PATTERNS)
  const codes = unique([...queryCodes, ...textCodes])
  if (!codes.length) {
    codes.push(...collectMatches(trimmed, [FALLBACK_CODE_PATTERN]))
  }

  const passwords = collectMatches(trimmed, PASSWORD_PATTERNS)

  const keys = links.map(detectProviderKeyFromURL)

  return {
    links,
    code: codes.join(', '),
    password: passwords.join(', '),
    providers: unique(keys.map((key) => PROVIDER_KEY_LABELS[key]))
  }
}

export const isCleanLinkDump = (
  raw: string,
  parsed: ParsedResourceLinks = parseResourceLinks(raw)
): boolean => {
  const parts = splitResourceLinkText(raw)
  if (!parts.length || parts.length !== parsed.links.length) return false
  return parts.every((part, index) => part === parsed.links[index])
}

const buildNotify = (opts: {
  filledCode: boolean
  filledPassword: boolean
  cleaned: boolean
  merged: boolean
  linkCount: number
  providers: string[]
}): string => {
  const bits: string[] = []
  if (opts.cleaned || opts.merged) {
    bits.push(opts.linkCount === 1 ? '链接' : `${opts.linkCount} 条链接`)
  }
  if (opts.filledCode) bits.push('提取码')
  if (opts.filledPassword) bits.push('解压码')
  if (!bits.length) return ''
  const pan = opts.providers.length ? `（${opts.providers.join('、')}）` : ''
  return `已自动识别：${bits.join('、')}${pan}`
}

// Keeping the field's code dropped the pasted one silently: a resource edited
// to a new Quark link was saved with the old link's code (#369).
type SecretMode = 'replace' | 'append' | 'keep'

interface ResolvedSecret {
  value: string
  changed: boolean
  ignored: string[]
}

const SECRET_SEPARATOR = /[\s,，、;；|]+/

const resolveSecret = (
  existing: string,
  incoming: string,
  mode: SecretMode
): ResolvedSecret => {
  if (!incoming || incoming === existing) {
    return { value: existing, changed: false, ignored: [] }
  }
  if (!existing || mode === 'replace') {
    return { value: incoming, changed: true, ignored: [] }
  }
  const held = new Set(existing.split(SECRET_SEPARATOR))
  const fresh = incoming.split(', ').filter((secret) => !held.has(secret))
  if (!fresh.length) {
    return { value: existing, changed: false, ignored: [] }
  }
  if (mode === 'append') {
    return {
      value: [existing, ...fresh].join(', '),
      changed: true,
      ignored: []
    }
  }
  return { value: existing, changed: false, ignored: fresh }
}

const buildWarning = (code: ResolvedSecret, password: ResolvedSecret): string =>
  [
    code.ignored.length
      ? `提取码仍是 ${code.value}，粘贴的文本里是 ${code.ignored.join(', ')}`
      : '',
    password.ignored.length
      ? `解压码仍是 ${password.value}，粘贴的文本里是 ${password.ignored.join(', ')}`
      : ''
  ]
    .filter(Boolean)
    .map((line) => `${line}，请确认`)
    .join('；')

export const applyResourceLinkPaste = (
  opts: ApplyResourceLinkPasteInput
): ApplyResourceLinkPasteResult => {
  const parsed = parseResourceLinks(opts.pasted)
  const incoming = parsed.links
  const replacing =
    incoming.length > 0 && opts.replaceAll && opts.existingLinks.length > 0
  const merged =
    !opts.replaceAll &&
    incoming.some((link) => !opts.existingLinks.includes(link))
  const mode: SecretMode = replacing ? 'replace' : merged ? 'append' : 'keep'
  const code = resolveSecret(opts.existingCode, parsed.code, mode)
  const password = resolveSecret(opts.existingPassword, parsed.password, mode)
  const warning = buildWarning(code, password)

  if (!incoming.length) {
    const applied = code.changed || password.changed || Boolean(warning)
    return {
      applied,
      links: opts.existingLinks,
      code: code.value,
      password: password.value,
      providers: [],
      notify: buildNotify({
        filledCode: code.changed,
        filledPassword: password.changed,
        cleaned: false,
        merged: false,
        linkCount: 0,
        providers: []
      }),
      warning
    }
  }

  const links = opts.replaceAll
    ? incoming
    : unique([...opts.existingLinks, ...incoming])

  return {
    applied: true,
    links,
    code: code.value,
    password: password.value,
    providers: parsed.providers,
    notify: buildNotify({
      filledCode: code.changed,
      filledPassword: password.changed,
      cleaned: !isCleanLinkDump(opts.pasted, parsed),
      merged,
      linkCount: incoming.length,
      providers: parsed.providers
    }),
    warning
  }
}

export const applyResourceLinkBlur = (
  raw: string,
  existingCode: string,
  existingPassword: string
): ApplyResourceLinkPasteResult => {
  const parsed = parseResourceLinks(raw)
  if (!parsed.links.length) {
    return {
      applied: false,
      links: splitResourceLinkText(raw),
      code: existingCode,
      password: existingPassword,
      providers: [],
      notify: '',
      warning: ''
    }
  }

  const code = resolveSecret(existingCode, parsed.code, 'keep')
  const password = resolveSecret(existingPassword, parsed.password, 'keep')
  const cleaned = !isCleanLinkDump(raw, parsed)
  const applied = cleaned || code.changed || password.changed

  return {
    applied,
    links: parsed.links,
    code: code.value,
    password: password.value,
    providers: parsed.providers,
    notify: applied
      ? buildNotify({
          filledCode: code.changed,
          filledPassword: password.changed,
          cleaned,
          merged: false,
          linkCount: parsed.links.length,
          providers: parsed.providers
        })
      : '',
    warning: applied ? buildWarning(code, password) : ''
  }
}

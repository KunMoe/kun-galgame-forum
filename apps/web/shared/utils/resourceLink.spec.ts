import { describe, expect, it } from 'vitest'
import {
  applyResourceLinkBlur,
  applyResourceLinkPaste,
  detectProviderKeyFromURL,
  isCleanLinkDump,
  isEd2kFileLink,
  isQRCodeShareLink,
  parseResourceLinks,
  splitResourceLinkText
} from './resourceLink'

describe('parseResourceLinks', () => {
  it('passes a clean URL through and names the provider', () => {
    const parsed = parseResourceLinks('https://pan.baidu.com/s/1abcdefghijk')
    expect(parsed.links).toEqual(['https://pan.baidu.com/s/1abcdefghijk'])
    expect(parsed.code).toBe('')
    expect(parsed.providers).toEqual(['百度网盘'])
  })

  it('reads pwd from the query string', () => {
    const parsed = parseResourceLinks(
      'https://pan.baidu.com/s/1abcdefghijk?pwd=ab12'
    )
    expect(parsed.links).toEqual([
      'https://pan.baidu.com/s/1abcdefghijk?pwd=ab12'
    ])
    expect(parsed.code).toBe('ab12')
  })

  it('strips share-dump prose and fills the extraction code', () => {
    const parsed = parseResourceLinks(`通过网盘分享的文件：某某某
链接: https://pan.baidu.com/s/1abcdefghijk 提取码: ab12
复制这段内容后打开百度网盘手机App，操作更方便哦`)
    expect(parsed.links).toEqual(['https://pan.baidu.com/s/1abcdefghijk'])
    expect(parsed.code).toBe('ab12')
    expect(parsed.providers).toEqual(['百度网盘'])
  })

  it('stops the URL before adjacent CJK so 提取码 is not swallowed', () => {
    const parsed = parseResourceLinks(
      'https://pan.quark.cn/s/abc123提取码：qwer'
    )
    expect(parsed.links).toEqual(['https://pan.quark.cn/s/abc123'])
    expect(parsed.code).toBe('qwer')
    expect(parsed.providers).toEqual(['夸克网盘'])
  })

  it('collects several URLs from a mixed dump', () => {
    const parsed =
      parseResourceLinks(`百度：https://pan.baidu.com/s/aaa 提取码：ab12
夸克：https://pan.quark.cn/s/bbb
阿里：https://www.alipan.com/s/ccc`)
    expect(parsed.links).toEqual([
      'https://pan.baidu.com/s/aaa',
      'https://pan.quark.cn/s/bbb',
      'https://www.alipan.com/s/ccc'
    ])
    expect(parsed.code).toBe('ab12')
    expect(parsed.providers).toEqual(['百度网盘', '夸克网盘', '阿里云盘'])
  })

  it('keeps distinct extraction codes', () => {
    const parsed = parseResourceLinks(
      'https://pan.baidu.com/s/aaa?pwd=ab12 https://pan.baidu.com/s/bbb 提取码: cd34'
    )
    expect(parsed.code).toBe('ab12, cd34')
  })

  it('reads an unzip password separately from the extraction code', () => {
    const parsed = parseResourceLinks(
      'https://pan.baidu.com/s/aaa 提取码: ab12 解压码: kun-galgame'
    )
    expect(parsed.code).toBe('ab12')
    expect(parsed.password).toBe('kun-galgame')
  })

  it('accepts magnet URIs', () => {
    const magnet =
      'magnet:?xt=urn:btih:0ee024cfced3166973d5672471b223b7735604de&dn=x'
    const parsed = parseResourceLinks(`磁力：${magnet}`)
    expect(parsed.links).toEqual([magnet])
    expect(parsed.providers).toEqual(['其他 (自建网盘等不限速)'])
  })

  it('strips trailing punctuation copied with the URL', () => {
    const parsed = parseResourceLinks('https://pan.baidu.com/s/aaa。')
    expect(parsed.links).toEqual(['https://pan.baidu.com/s/aaa'])
  })

  it('keeps an ed2k file name in CJK and stops at the link end', () => {
    const ed2k =
      'ed2k://|file|纯白交响曲 Remake.rar|123456|0123456789ABCDEF0123456789ABCDEF|h=QWERTYUIOPASDFGHJKLZXCVBNM234567|/'
    expect(parseResourceLinks(ed2k).links).toEqual([ed2k])
    expect(parseResourceLinks(`电驴：${ed2k}提取码：ab12`)).toMatchObject({
      links: [ed2k],
      code: 'ab12'
    })
  })

  it('keeps parentheses inside a URL and drops an unmatched closing one', () => {
    expect(parseResourceLinks('https://x.com/a(1).zip').links).toEqual([
      'https://x.com/a(1).zip'
    ])
    expect(
      parseResourceLinks('https://en.wikipedia.org/wiki/Foo_(bar)').links
    ).toEqual(['https://en.wikipedia.org/wiki/Foo_(bar)'])
    expect(parseResourceLinks('链接(https://x.com/a)').links).toEqual([
      'https://x.com/a'
    ])
    expect(parseResourceLinks('(见 https://x.com/a(1).zip).').links).toEqual([
      'https://x.com/a(1).zip'
    ])
    expect(parseResourceLinks('链接（https://x.com/a）').links).toEqual([
      'https://x.com/a'
    ])
  })

  it('returns nothing when there is no URL', () => {
    expect(parseResourceLinks('提取码: ab12')).toEqual({
      links: [],
      code: 'ab12',
      password: '',
      providers: []
    })
  })
})

describe('detectProviderKeyFromURL', () => {
  it('maps the site netdisk kinds from their share URLs', () => {
    expect(detectProviderKeyFromURL('https://pan.baidu.com/s/xxx')).toBe(
      'baidu'
    )
    expect(detectProviderKeyFromURL('https://www.alipan.com/s/xxx')).toBe(
      'aliyun'
    )
    expect(detectProviderKeyFromURL('https://pan.quark.cn/s/xxx')).toBe('quark')
    expect(detectProviderKeyFromURL('https://www.123pan.com/s/xxx')).toBe(
      'pan123'
    )
    expect(detectProviderKeyFromURL('https://cloud.189.cn/t/xxx')).toBe(
      'tianyiyun'
    )
    expect(detectProviderKeyFromURL('https://yun.139.com/xxx')).toBe('caiyun')
    expect(detectProviderKeyFromURL('https://pan.xunlei.com/s/xxx')).toBe(
      'xunlei'
    )
    expect(detectProviderKeyFromURL('https://drive.uc.cn/s/xxx')).toBe('uc')
    expect(detectProviderKeyFromURL('https://wwx.lanzoui.com/xxx')).toBe(
      'lanzou'
    )
    expect(detectProviderKeyFromURL('https://mega.nz/file/xxx')).toBe('other')
  })
})

describe('splitResourceLinkText', () => {
  it('splits on ASCII and Chinese commas', () => {
    expect(
      splitResourceLinkText(
        'https://a.example/1， https://b.example/2,https://c.example/3'
      )
    ).toEqual([
      'https://a.example/1',
      'https://b.example/2',
      'https://c.example/3'
    ])
  })
})

describe('isCleanLinkDump', () => {
  it('accepts comma-separated clean URLs', () => {
    expect(
      isCleanLinkDump('https://pan.baidu.com/s/aaa, https://pan.quark.cn/s/bbb')
    ).toBe(true)
  })

  it('rejects share-dump prose', () => {
    expect(
      isCleanLinkDump('链接: https://pan.baidu.com/s/aaa 提取码: ab12')
    ).toBe(false)
  })
})

describe('applyResourceLinkPaste', () => {
  it('replaces the field when the selection covers everything', () => {
    const result = applyResourceLinkPaste({
      pasted: 'https://pan.baidu.com/s/new 提取码: zz99',
      existingLinks: ['https://old.example/a'],
      existingCode: '',
      existingPassword: '',
      replaceAll: true
    })
    expect(result.applied).toBe(true)
    expect(result.links).toEqual(['https://pan.baidu.com/s/new'])
    expect(result.code).toBe('zz99')
    expect(result.notify).toContain('提取码')
    expect(result.notify).toContain('百度网盘')
  })

  it('merges when pasting into a field that already has links', () => {
    const result = applyResourceLinkPaste({
      pasted: 'https://pan.quark.cn/s/bbb',
      existingLinks: ['https://pan.baidu.com/s/aaa'],
      existingCode: 'ab12',
      existingPassword: '',
      replaceAll: false
    })
    expect(result.links).toEqual([
      'https://pan.baidu.com/s/aaa',
      'https://pan.quark.cn/s/bbb'
    ])
    expect(result.code).toBe('ab12')
  })

  it('does not overwrite an extraction code the user already typed', () => {
    const result = applyResourceLinkPaste({
      pasted: 'https://pan.baidu.com/s/aaa 提取码: new1',
      existingLinks: [],
      existingCode: 'old1',
      existingPassword: '',
      replaceAll: true
    })
    expect(result.code).toBe('old1')
  })

  const warningFor = (
    pasted: string,
    existingCode = 'old1',
    replaceAll = true
  ) => {
    const result = applyResourceLinkPaste({
      pasted,
      existingLinks: ['https://pan.quark.cn/s/old'],
      existingCode,
      existingPassword: '',
      replaceAll
    })
    expect(result.code).toBe(existingCode || 'Ab12')
    return result.warning
  }

  it('warns that the code it kept differs from the pasted one', () => {
    const warning = '提取码仍是 old1，粘贴的文本里是 Ab12，请确认'
    const pasted = 'https://pan.quark.cn/s/new 提取码：Ab12'
    expect(warningFor(pasted)).toBe(warning)
    expect(warningFor(pasted, 'old1', false)).toBe(warning)
    expect(warningFor('https://pan.quark.cn/s/new?pwd=Ab12')).toBe(warning)
    expect(warningFor(`${pasted} 解压密码：kungal`)).toBe(warning)
    expect(warningFor(`${pasted} 解压密码：Ab12`)).toBe(warning)
    expect(
      warningFor('https://pan.quark.cn/s/new?pwd=Ab12 解压密码：Ab12')
    ).toBe(warning)
    expect(warningFor('https://wwx.lanzoux.com/new 密码:Ab12')).toBe(warning)
    expect(
      warningFor('下载后解压\n密码:Ab12\nhttps://wwx.lanzoux.com/new')
    ).toBe(warning)
    expect(
      warningFor('https://cloud.189.cn/web/share?code=aBcDeF（访问码：Ab12）')
    ).toBe(warning)
  })

  it('names only the pasted codes the form does not hold', () => {
    const pasted =
      'https://pan.baidu.com/s/1 提取码：abcd https://pan.quark.cn/s/2 提取码：efgh'
    expect(warningFor(pasted, 'abcd, efgh')).toBe('')
    expect(warningFor(pasted, '百度 abcd 夸克 efgh')).toBe('')
    expect(warningFor(pasted, 'abcd')).toContain('文本里是 efgh，')
    expect(warningFor(pasted, 'old1')).toContain('文本里是 abcd, efgh，')
  })

  it.each([
    'https://pan.quark.cn/s/new',
    'https://pan.quark.cn/s/new 提取码：old1',
    'https://pan.quark.cn/s/new 解压密码：kungal',
    'https://pan.quark.cn/s/new 解压密码：www.example.com',
    'https://pan.quark.cn/s/new 解压缩密码：kungal。',
    'https://pan.quark.cn/s/new 压缩包密码：kungal',
    'https://pan.quark.cn/s/new 压缩密码：kungal 解压密码：kun@2023',
    'https://cloud.189.cn/web/share?code=aBcDeF',
    'https://cloud.189.cn/web/share?id=1&code=aBcDeF（访问码：old1）',
    '提取码：Ab12 解压码：kungal'
  ])('does not warn when %j states no other code', (pasted) => {
    expect(warningFor(pasted)).toBe('')
  })

  it('does not warn about a code it fills in', () => {
    expect(warningFor('https://pan.quark.cn/s/new 提取码：Ab12', '')).toBe('')
  })

  it('rescues a code-only paste into the link field', () => {
    const result = applyResourceLinkPaste({
      pasted: '提取码: ab12',
      existingLinks: ['https://pan.baidu.com/s/aaa'],
      existingCode: '',
      existingPassword: '',
      replaceAll: false
    })
    expect(result.applied).toBe(true)
    expect(result.links).toEqual(['https://pan.baidu.com/s/aaa'])
    expect(result.code).toBe('ab12')
  })

  it('lets a paste with no link and no code through', () => {
    const result = applyResourceLinkPaste({
      pasted: '随便一段话',
      existingLinks: [],
      existingCode: '',
      existingPassword: '',
      replaceAll: true
    })
    expect(result.applied).toBe(false)
  })
})

describe('applyResourceLinkBlur', () => {
  it('cleans a typed dump on blur', () => {
    const result = applyResourceLinkBlur(
      '链接：https://pan.baidu.com/s/aaa 提取码：ab12',
      '',
      ''
    )
    expect(result.applied).toBe(true)
    expect(result.links).toEqual(['https://pan.baidu.com/s/aaa'])
    expect(result.code).toBe('ab12')
  })

  it('fills a query-string extraction code from an otherwise clean URL', () => {
    const result = applyResourceLinkBlur(
      'https://pan.baidu.com/s/aaa?pwd=ab12',
      '',
      ''
    )
    expect(result.applied).toBe(true)
    expect(result.links).toEqual(['https://pan.baidu.com/s/aaa?pwd=ab12'])
    expect(result.code).toBe('ab12')
  })

  it('is a no-op for already-clean links', () => {
    const result = applyResourceLinkBlur(
      'https://pan.baidu.com/s/aaa, https://pan.quark.cn/s/bbb',
      'ab12',
      ''
    )
    expect(result.applied).toBe(false)
    expect(result.links).toEqual([
      'https://pan.baidu.com/s/aaa',
      'https://pan.quark.cn/s/bbb'
    ])
    expect(result.code).toBe('ab12')
  })
})

describe('isEd2kFileLink', () => {
  it('accepts an ed2k file link the way the API does', () => {
    expect(
      isEd2kFileLink(
        'ed2k://|file|纯白交响曲.rar|123456|0123456789abcdef0123456789abcdef|/'
      )
    ).toBe(true)
    expect(
      isEd2kFileLink('ed2k://|file|a.rar|1|0123456789abcdef0123456789abcdef|')
    ).toBe(true)
  })

  it('refuses a cut or malformed ed2k link', () => {
    expect(isEd2kFileLink('ed2k://|file|')).toBe(false)
    expect(
      isEd2kFileLink('ed2k://|file|a.rar|1|NOTAHASHNOTAHASHNOTAHASHNOTAHASH|/')
    ).toBe(false)
    expect(
      isEd2kFileLink(
        'ed2k://|file|a.rar|1|0123456789abcdef0123456789abcdef|/<script>'
      )
    ).toBe(false)
    expect(isEd2kFileLink('ed2k://|server|1.2.3.4|4661|/')).toBe(false)
  })
})

describe('isQRCodeShareLink', () => {
  it('flags a picture of a QR code and a mini program link', () => {
    expect(
      isQRCodeShareLink('https://p.inari.site/usr/1903/66f1d2c5a1b2c.png')
    ).toBe(true)
    expect(isQRCodeShareLink('https://image.acg.lol/file/qr.JPG?x=1')).toBe(
      true
    )
    expect(isQRCodeShareLink('https://wxaurl.cn/abcDEF123')).toBe(true)
  })

  it('keeps plain share links, including ones whose code reads qr', () => {
    expect(
      isQRCodeShareLink('https://pan.baidu.com/s/1Qr5qAbCdEf?pwd=qr8e')
    ).toBe(false)
    expect(isQRCodeShareLink('https://files.example.invalid/cg.zip')).toBe(
      false
    )
    expect(isQRCodeShareLink('not a url')).toBe(false)
  })
})

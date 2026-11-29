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

  it('does not read the share id of a 天翼云盘 link as its code', () => {
    expect(
      parseResourceLinks('https://cloud.189.cn/web/share?code=aBcDeF').code
    ).toBe('')
    expect(
      parseResourceLinks(
        'https://cloud.189.cn/web/share?code=aBcDeF（访问码：Ab12）'
      ).code
    ).toBe('Ab12')
    expect(parseResourceLinks('https://example.com/s/1?code=Ab12').code).toBe(
      'Ab12'
    )
  })

  it.each([
    ['解压密码：kungal', 'kungal'],
    ['解压缩密码：kungal', 'kungal'],
    ['压缩密码：kungal', 'kungal'],
    ['压缩包密码：kungal', 'kungal'],
    ['压缩密码：kungal 解压密码：kun@2023', 'kungal, kun@2023']
  ])('reads %j as the unzip password only', (text, password) => {
    const parsed = parseResourceLinks(`https://pan.quark.cn/s/new ${text}`)
    expect(parsed.code).toBe('')
    expect(parsed.password).toBe(password)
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

  const pasteOver = (
    pasted: string,
    {
      existingLinks = ['https://pan.quark.cn/s/old'],
      existingCode = 'old1',
      existingPassword = '',
      replaceAll = true
    } = {}
  ) =>
    applyResourceLinkPaste({
      pasted,
      existingLinks,
      existingCode,
      existingPassword,
      replaceAll
    })

  it('takes the pasted code when the paste replaces every link', () => {
    for (const pasted of [
      '链接：https://pan.quark.cn/s/new\n提取码：Ab12',
      'https://pan.quark.cn/s/new?pwd=Ab12',
      'https://wwx.lanzoux.com/new 密码:Ab12',
      '下载后解压\n密码:Ab12\nhttps://wwx.lanzoux.com/new',
      'https://cloud.189.cn/web/share?code=aBcDeF（访问码：Ab12）'
    ]) {
      const result = pasteOver(pasted)
      expect(result.code).toBe('Ab12')
      expect(result.notify).toContain('提取码')
      expect(result.warning).toBe('')
    }
  })

  it('narrows a multi-link code when one link replaces them all', () => {
    const result = pasteOver('https://pan.quark.cn/s/new 提取码：abcd', {
      existingCode: 'abcd, efgh'
    })
    expect(result.code).toBe('abcd')
  })

  it('takes the pasted unzip password when the paste replaces every link', () => {
    const result = pasteOver(
      'https://pan.quark.cn/s/new 提取码：Ab12 解压码：newpw',
      { existingPassword: 'oldpw' }
    )
    expect(result.code).toBe('Ab12')
    expect(result.password).toBe('newpw')
  })

  it('keeps the code when a replacing paste states none', () => {
    for (const pasted of [
      'https://pan.quark.cn/s/new',
      'https://pan.quark.cn/s/new 解压密码：kungal',
      'https://pan.quark.cn/s/new 压缩包密码：kungal',
      'https://cloud.189.cn/web/share?code=aBcDeF'
    ]) {
      const result = pasteOver(pasted)
      expect(result.code).toBe('old1')
      expect(result.warning).toBe('')
    }
  })

  it('appends the codes of merged links', () => {
    const result = pasteOver('https://pan.baidu.com/s/2 提取码：efgh', {
      existingCode: 'abcd',
      existingPassword: 'kungal',
      replaceAll: false
    })
    expect(result.links).toEqual([
      'https://pan.quark.cn/s/old',
      'https://pan.baidu.com/s/2'
    ])
    expect(result.code).toBe('abcd, efgh')
    expect(result.password).toBe('kungal')
    expect(result.warning).toBe('')
  })

  it('does not append a code the field already holds', () => {
    const pasted =
      'https://pan.baidu.com/s/1 提取码：abcd https://pan.quark.cn/s/2 提取码：efgh'
    const options = {
      existingLinks: ['https://x.example/a'],
      replaceAll: false
    }
    expect(
      pasteOver(pasted, { ...options, existingCode: '百度 abcd 夸克 efgh' })
        .code
    ).toBe('百度 abcd 夸克 efgh')
    expect(pasteOver(pasted, { ...options, existingCode: 'abcd' }).code).toBe(
      'abcd, efgh'
    )
    expect(pasteOver(pasted, { ...options, existingCode: 'abcd12' }).code).toBe(
      'abcd12, abcd, efgh'
    )
  })

  it('keeps a typed code and warns when the paste states another', () => {
    const result = pasteOver('https://pan.quark.cn/s/new 提取码：Ab12', {
      existingLinks: []
    })
    expect(result.links).toEqual(['https://pan.quark.cn/s/new'])
    expect(result.code).toBe('old1')
    expect(result.warning).toBe('提取码仍是 old1，粘贴的文本里是 Ab12，请确认')
  })

  it('warns when a re-pasted link states another code', () => {
    const result = pasteOver('https://pan.quark.cn/s/old 提取码：Ab12', {
      replaceAll: false
    })
    expect(result.code).toBe('old1')
    expect(result.warning).toContain('粘贴的文本里是 Ab12')
  })

  it('warns about a kept unzip password too', () => {
    const result = pasteOver('https://pan.quark.cn/s/new 解压码：newpw', {
      existingLinks: [],
      existingCode: '',
      existingPassword: 'oldpw'
    })
    expect(result.password).toBe('oldpw')
    expect(result.warning).toBe(
      '解压码仍是 oldpw，粘贴的文本里是 newpw，请确认'
    )
  })

  it('warns instead of inserting a code-only paste that conflicts', () => {
    const result = pasteOver('提取码：Ab12', { replaceAll: false })
    expect(result.applied).toBe(true)
    expect(result.links).toEqual(['https://pan.quark.cn/s/old'])
    expect(result.code).toBe('old1')
    expect(result.warning).toContain('Ab12')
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

  it('keeps the code and warns when a typed dump states another', () => {
    const result = applyResourceLinkBlur(
      '链接：https://pan.quark.cn/s/new 提取码：Ab12',
      'old1',
      ''
    )
    expect(result.applied).toBe(true)
    expect(result.code).toBe('old1')
    expect(result.warning).toBe('提取码仍是 old1，粘贴的文本里是 Ab12，请确认')
  })

  it('does not warn again about clean links with a query code', () => {
    const result = applyResourceLinkBlur(
      'https://pan.baidu.com/s/aaa?pwd=Ab12',
      'old1',
      ''
    )
    expect(result.applied).toBe(false)
    expect(result.warning).toBe('')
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

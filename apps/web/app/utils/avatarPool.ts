import { imageHashUrl } from '#shared/utils/imageService'

// The avatar fallback pool for this site.
//
// Why this file exists: KunUI's `avatarFallbackPool` defaults to `[]`, and an
// empty pool makes `pickAvatarFallback` return the single bundled
// `KUN_AVATAR_FALLBACK` data URI for every seed. Nothing throws and nothing
// 404s -- every account without an avatar image simply renders the SAME
// picture. 94.3% of NextMoe accounts have no avatar, so that is most of the
// faces here: measured on the live forum before this file existed, one page
// carried 68 avatar <img> elements belonging to 47 distinct users and rendered
// 1 distinct image.
//
// The pick is `hash(user.name) % pool.length`, so this array is an INDEX
// SPACE, not a ranking: replacing an entry in place moves only the users who
// land on it, while changing the array's LENGTH re-assigns everybody. Keep the
// baked fallback below the same length as the live pool.
//
// See @kungal/ui-vue `docs/INTEGRATION.md` 7.1.
interface KunAvatarPoolResponse {
  code: number
  data: { version: string; variant: string; urls: string[] } | null
}

// Baked snapshot of pool version `816548d69084de5e`, so a failed or offline fetch
// degrades to a STALE pool rather than back to one repeated image. Safe to bake
// only because these images are content-addressed (`<sha256>_128.webp`): unlike
// the positional `/stickers/{pack}/{n}.webp` path this API replaced, a snapshot
// of them cannot rot.
//
// To refresh (rarely needed -- only to show newer pictures):
//
//   curl -s https://sticker.kungal.com/api/v1/avatar-pool \
//     | jq -r '.data.urls[] | capture("(?<h>[0-9a-f]{64})_").h'
export const AVATAR_POOL_FALLBACK_HASHES = [
  '36aa58cb8b7d059bfcfc6cf252241686b887214f569811d427621adff411f841',
  'aadc170448e0ef0a54d88eee10cfc05f43ab9e7087016157da94b80f1af44948',
  '4b9c33f719c709530d26abb7db11028a9ba9f5784b95dcdedcb7ffecc04dc502',
  '48b690a93bdd3042531ad868e9143420041511c4fd66359ed4eb825131749753',
  'f6fb2a42b5cc8a9aabae746d5d5490f03ff3a37af7b27debcd28dfa0b76eb6d5',
  '6e06de4887bba22d1c50bf47800395e3857cd2b62b1984d04de542438f469e34',
  '99c97711d35b889347ca49896c6256a1f3b4b4b45abdcc6c984348880fadd401',
  '586c3616d5f36c4bafca0c2cc63ace2a959bc8eae0daffa9f995fbd6d84da76b',
  'd6d03556f515a3ba00c0a6d6d75cf4dd9bd3239ec8855b8e3a244983ded57574',
  '1b8d5cc9f9f162f83319ca0d3004354a7b2bfe4ce4211e1cd5e1a657c7afb109',
  'f6a61d6b4387fead3f36a4267772fa41ef2dd7e1b4026195a0a4c0e8d31c6b49',
  'b24f9e16eea7f8fb7f3ed07d68617c62bc62055236e054b95e8d4096c9bfdf82',
  'c1fb18840ad02391e286941cf8a6885690b4932a1293a3355950847ed99cd65d',
  'e87e5229495650e187973917fa6f920be8c03eb57e31affa5f5fc31b3c245492',
  'a5dd5897d80a7de650c3fd0294c9a35223c9aa81a8fdec20bab8f995ba00a970',
  'b57d7c19cb2f2fd00497b0456d3703382b834f738b892d90723b5444582fffe3',
  'bacc330d1f187ae974ca22caa59d5f4e50aca777986131269726d5193b0a4b15',
  '184d0a7af2162e149d7fa28a08430111da5555a18d8ad852bab708e49fadf136',
  '0d67d1cca3ae39ed5d394a265c2c48727365ba36c851645905d2c998bbd9caa3',
  '0d04c5939a90283d409c9f389e1ee20c6eb6da0e44ea64370677c6814ef5ec80',
  'fd1e2bd65abef90e524d0a894cae1a40a18bc3d0e335267f0f8c4561cb86fd72',
  '36aa58cb8b7d059bfcfc6cf252241686b887214f569811d427621adff411f841',
  'aadc170448e0ef0a54d88eee10cfc05f43ab9e7087016157da94b80f1af44948',
  '4b9c33f719c709530d26abb7db11028a9ba9f5784b95dcdedcb7ffecc04dc502',
  '48b690a93bdd3042531ad868e9143420041511c4fd66359ed4eb825131749753',
  'f6fb2a42b5cc8a9aabae746d5d5490f03ff3a37af7b27debcd28dfa0b76eb6d5',
  '6e06de4887bba22d1c50bf47800395e3857cd2b62b1984d04de542438f469e34',
  '99c97711d35b889347ca49896c6256a1f3b4b4b45abdcc6c984348880fadd401',
  '586c3616d5f36c4bafca0c2cc63ace2a959bc8eae0daffa9f995fbd6d84da76b',
  'd6d03556f515a3ba00c0a6d6d75cf4dd9bd3239ec8855b8e3a244983ded57574',
  '1b8d5cc9f9f162f83319ca0d3004354a7b2bfe4ce4211e1cd5e1a657c7afb109',
  'f6a61d6b4387fead3f36a4267772fa41ef2dd7e1b4026195a0a4c0e8d31c6b49',
  'b24f9e16eea7f8fb7f3ed07d68617c62bc62055236e054b95e8d4096c9bfdf82',
  'c1fb18840ad02391e286941cf8a6885690b4932a1293a3355950847ed99cd65d',
  'e87e5229495650e187973917fa6f920be8c03eb57e31affa5f5fc31b3c245492',
  'a5dd5897d80a7de650c3fd0294c9a35223c9aa81a8fdec20bab8f995ba00a970',
  'b57d7c19cb2f2fd00497b0456d3703382b834f738b892d90723b5444582fffe3',
  'bacc330d1f187ae974ca22caa59d5f4e50aca777986131269726d5193b0a4b15',
  '184d0a7af2162e149d7fa28a08430111da5555a18d8ad852bab708e49fadf136',
  '0d67d1cca3ae39ed5d394a265c2c48727365ba36c851645905d2c998bbd9caa3',
  '0d04c5939a90283d409c9f389e1ee20c6eb6da0e44ea64370677c6814ef5ec80',
  'fd1e2bd65abef90e524d0a894cae1a40a18bc3d0e335267f0f8c4561cb86fd72',
  '36aa58cb8b7d059bfcfc6cf252241686b887214f569811d427621adff411f841',
  'aadc170448e0ef0a54d88eee10cfc05f43ab9e7087016157da94b80f1af44948',
  '4b9c33f719c709530d26abb7db11028a9ba9f5784b95dcdedcb7ffecc04dc502',
  '48b690a93bdd3042531ad868e9143420041511c4fd66359ed4eb825131749753',
  'f6fb2a42b5cc8a9aabae746d5d5490f03ff3a37af7b27debcd28dfa0b76eb6d5',
  '6e06de4887bba22d1c50bf47800395e3857cd2b62b1984d04de542438f469e34',
  '99c97711d35b889347ca49896c6256a1f3b4b4b45abdcc6c984348880fadd401',
  '586c3616d5f36c4bafca0c2cc63ace2a959bc8eae0daffa9f995fbd6d84da76b',
  'd6d03556f515a3ba00c0a6d6d75cf4dd9bd3239ec8855b8e3a244983ded57574',
  '1b8d5cc9f9f162f83319ca0d3004354a7b2bfe4ce4211e1cd5e1a657c7afb109',
  'f6a61d6b4387fead3f36a4267772fa41ef2dd7e1b4026195a0a4c0e8d31c6b49',
  'b24f9e16eea7f8fb7f3ed07d68617c62bc62055236e054b95e8d4096c9bfdf82',
  'c1fb18840ad02391e286941cf8a6885690b4932a1293a3355950847ed99cd65d',
  'e87e5229495650e187973917fa6f920be8c03eb57e31affa5f5fc31b3c245492',
  'a5dd5897d80a7de650c3fd0294c9a35223c9aa81a8fdec20bab8f995ba00a970',
  'b57d7c19cb2f2fd00497b0456d3703382b834f738b892d90723b5444582fffe3',
  'bacc330d1f187ae974ca22caa59d5f4e50aca777986131269726d5193b0a4b15',
  '184d0a7af2162e149d7fa28a08430111da5555a18d8ad852bab708e49fadf136',
  '0d67d1cca3ae39ed5d394a265c2c48727365ba36c851645905d2c998bbd9caa3',
  '0d04c5939a90283d409c9f389e1ee20c6eb6da0e44ea64370677c6814ef5ec80',
  'fd1e2bd65abef90e524d0a894cae1a40a18bc3d0e335267f0f8c4561cb86fd72',
  '36aa58cb8b7d059bfcfc6cf252241686b887214f569811d427621adff411f841'
]

// The sticker site answers with absolute URLs on its own image domain; only
// the hash is kept, so the pictures load from this site's configured base.
const HASH_IN_URL_RE = /\/([0-9a-f]{64})(?:_[a-z0-9]+)?\.webp$/

export const avatarPoolUrls = (base: string, hashes: string[]): string[] =>
  hashes.map((hash) => imageHashUrl(base, hash, '128'))

// One fetch per process, NOT per render. Module scope is safe here precisely
// because the list is immutable and not user-specific -- module-scoped state
// that IS user-visible is shared across SSR requests and leaks between users.
let poolPromise: Promise<string[]> | null = null

export const fetchAvatarPoolHashes = (): Promise<string[]> =>
  (poolPromise ??= (async () => {
    try {
      const res = await $fetch<KunAvatarPoolResponse>(
        'https://sticker.kungal.com/api/v1/avatar-pool',
        { timeout: 5000, retry: 1 }
      )
      const hashes = (res?.data?.urls ?? []).flatMap((url) => {
        const hash = url.match(HASH_IN_URL_RE)?.[1]
        return hash ? [hash] : []
      })
      return hashes.length > 0 ? hashes : AVATAR_POOL_FALLBACK_HASHES
    } catch {
      // Never fail a render over the default avatar.
      return AVATAR_POOL_FALLBACK_HASHES
    }
  })())

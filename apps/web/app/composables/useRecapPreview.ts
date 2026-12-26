// How a recap link looks once it is posted. X and Telegram print the site's name
// on a line of its own, so the title goes without it: with the suffix it was cut
// off before the interesting half.
export const useRecapPreview = (
  title: () => string | undefined,
  imageType = 'image/jpeg'
) => {
  useSeoMeta({ ogTitle: title, twitterTitle: title })
  useHead({
    meta: [{ property: 'og:image:type', content: imageType }]
  })
}

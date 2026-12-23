/** Opens the share sheet, or copies the text. Returns true if it was copied. */
export async function share(text: string, url: string) {
  try {
    if (navigator.share) await navigator.share({ title: 'Bombz', text, url })
    else {
      await navigator.clipboard.writeText(`${text} ${url}`)
      return true
    }
  } catch {
    // The share sheet was closed, or the browser refused (it wants HTTPS).
  }
  return false
}

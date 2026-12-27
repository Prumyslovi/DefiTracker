// Общие правила предпросмотра и безопасной выдачи вложений в интерфейсе.
export function isPreviewableAttachment(mediaType: string): boolean {
  const normalized = mediaType.split(';', 1)[0].trim().toLowerCase()
  return ['image/png','image/jpeg','image/gif','image/webp','image/bmp','application/pdf','text/plain','text/csv'].includes(normalized)
}

export function openAttachmentBlob(blob: Blob, name: string, mediaType: string, popup?: Window | null): void {
  const url = URL.createObjectURL(blob)
  if (isPreviewableAttachment(mediaType) && popup) {
    popup.opener = null
    popup.location.href = url
  } else {
    popup?.close()
    const link = document.createElement('a')
    link.href = url
    link.download = name
    link.rel = 'noopener'
    document.body.appendChild(link)
    link.click()
    link.remove()
  }
  window.setTimeout(() => URL.revokeObjectURL(url), 60_000)
}

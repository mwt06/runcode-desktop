export function downloadSvgText(svg: string, filename: string): boolean {
  if (!svg) return false
  const url = URL.createObjectURL(new Blob([svg], { type: 'image/svg+xml' }))
  const anchor = document.createElement('a')
  anchor.href = url
  anchor.download = filename
  anchor.click()
  // WebKitGTK 常在 click 返回后才真正取 blob；同拍 revoke 会下到空文件。
  window.setTimeout(() => URL.revokeObjectURL(url), 2_000)
  return true
}

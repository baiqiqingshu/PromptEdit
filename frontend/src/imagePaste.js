const maxImageSize = 32 * 1024 * 1024

function readImage(file) {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onerror = reader.onabort = () => reject(new Error('读取图片失败'))
    reader.onload = () => {
      const data = reader.result.split(',', 2)[1]
      if (data) resolve(data)
      else reject(new Error('图片数据为空'))
    }
    reader.readAsDataURL(file)
  })
}

export async function pasteImages(event, insertPaths, notify) {
  // Both lists usually describe the same files and are only live during paste.
  const clipboard = event.clipboardData
  const images = []
  for (const item of Array.from(clipboard?.items || [])) {
    if (item.kind !== 'file') continue
    const file = item.getAsFile()
    if (file && (file.type || item.type)?.startsWith('image/')) images.push(file)
  }
  if (!images.length) {
    for (const file of Array.from(clipboard?.files || [])) {
      if (file.type.startsWith('image/')) images.push(file)
    }
  }
  if (!images.length) return
  event.preventDefault()
  event.stopPropagation()

  const paths = []
  const errors = new Set()
  for (const file of images) {
    if (file.size > maxImageSize) {
      errors.add('单张图片不能超过 32 MiB')
      continue
    }
    try {
      const data = await readImage(file)
      const path = await window.go.main.App.SavePastedImage(data)
      if (!path) throw new Error('未返回图片路径')
      paths.push(path)
    } catch (error) {
      errors.add(`保存图片失败：${error?.message || error}`)
    }
  }
  if (paths.length && insertPaths(paths) === false) {
    errors.add('编辑位置已变化，图片已保存但未插入')
  }
  notify(errors.size ? [...errors].join('；') : `已插入 ${paths.length} 张图片的路径`)
}

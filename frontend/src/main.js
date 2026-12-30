import { createApp } from 'vue'
import App from './App.vue'
import { insertDate } from './dateShortcut.js'

window.addEventListener('keydown', insertDate, true)

let fileDragTimer
function clearFileDrag() {
  clearTimeout(fileDragTimer)
  fileDragTimer = undefined
  document.querySelectorAll('.wails-drop-target-active').forEach(element =>
    element.classList.remove('wails-drop-target-active'))
}

// Guard the whole WebView even when no task editor is mounted. Wails needs
// the bubbling Files event and its original DataTransfer to resolve paths.
function guardFileDrop(event) {
  const data = event.dataTransfer
  if (!data) return
  const dropping = event.type === 'drop'
  const files = data.types.includes('Files')
  const uri = data.types.includes('text/uri-list')
  const fileText = dropping && data.types.includes('text/plain') &&
    !data.types.includes('text/html') && /^\s*file:/i.test(data.getData('text/plain'))
  if (!files && !uri && !fileText) return
  event.preventDefault()
  if (dropping) {
    clearFileDrag()
  } else if (files) {
    // Native handling or cancellation can end a drag without a DOM drop.
    clearTimeout(fileDragTimer)
    fileDragTimer = setTimeout(clearFileDrag, 600)
  }
}
window.addEventListener('dragenter', guardFileDrop, true)
window.addEventListener('dragover', guardFileDrop, true)
window.addEventListener('drop', guardFileDrop, true)
window.addEventListener('dragleave', event => {
  if (fileDragTimer && !event.relatedTarget) clearFileDrag()
}, true)

createApp(App).mount('#app')

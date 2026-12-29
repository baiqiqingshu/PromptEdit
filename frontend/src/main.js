import { createApp } from 'vue'
import App from './App.vue'
import { insertDate } from './dateShortcut.js'

window.addEventListener('keydown', insertDate, true)

createApp(App).mount('#app')

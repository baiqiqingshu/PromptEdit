<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { Archive, FolderOpen } from 'lucide-vue-next'

const busy = defineModel('busy', { type: Boolean, required: true })
const app = () => window.go.main.App
const info = ref(null)
const enabled = ref(false)
const directory = ref('')
const amount = ref(1)
const unit = ref(1440)
const action = ref('')
const error = ref('')
const message = ref('')
const minutes = computed(() => amount.value * unit.value)
const validInterval = computed(() => Number.isInteger(amount.value) && amount.value > 0 && minutes.value <= 525600)
const path = computed(() => directory.value.trim())
const absolute = computed(() => /^Win/i.test(navigator.platform)
  ? /^(?:[a-z]:[\\/]|[\\/]{2}[^\\/]+[\\/][^\\/]+)/i.test(path.value)
  : path.value.startsWith('/'))
const directoryChanged = computed(() => path.value !== info.value?.directory)
const canSave = computed(() => validInterval.value && (absolute.value || (!enabled.value && !path.value)))
const canBackup = computed(() => absolute.value && !directoryChanged.value)
const lastSuccess = computed(() => {
  const time = info.value?.lastBackup
  return time && !time.startsWith('0001-') ? new Date(time).toLocaleString() : '暂无成功记录'
})

function loadForm(data) {
  enabled.value = data.enabled
  directory.value = data.directory
  const interval = data.intervalMinutes || 1440
  unit.value = interval % 1440 === 0 ? 1440 : interval % 60 === 0 ? 60 : 1
  amount.value = interval / unit.value
}

let timer
let reading = false
let revision = 0
async function refresh() {
  if (reading || action.value) return
  reading = true
  const current = revision
  try {
    const data = await app().BackupInfo()
    if (current !== revision) return
    // 后续轮询只刷新已保存状态，不改写正在编辑的表单。
    if (!info.value) {
      loadForm(data)
      error.value = ''
    }
    info.value = data
  } catch (reason) {
    if (!info.value) error.value = `读取备份设置失败：${reason?.message || reason || '请稍后重试'}`
  } finally {
    reading = false
  }
}
onMounted(() => {
  refresh()
  timer = setInterval(refresh, 15000)
})
onUnmounted(() => clearInterval(timer))

async function perform(label, task) {
  if (busy.value) return
  revision++
  busy.value = true
  action.value = label
  error.value = message.value = ''
  try {
    await task()
  } catch (reason) {
    error.value = `${label}失败：${reason?.message || reason || '请稍后重试'}`
  } finally {
    action.value = ''
    busy.value = false
  }
}

function pick() {
  return perform('选择目录', async () => {
    const dir = await app().PickBackupDirectory()
    if (dir) directory.value = dir
  })
}
function save() {
  if (!canSave.value) return
  return perform('保存设置', async () => {
    info.value = await app().SaveBackupSettings(enabled.value, path.value, minutes.value)
    loadForm(info.value)
    message.value = '备份设置已保存'
  })
}
function backup() {
  if (!canBackup.value) return
  return perform('立即备份', async () => {
    info.value = await app().BackupNow()
    if (!info.value.lastError) message.value = '备份完成'
  })
}
</script>

<template>
  <section>
    <h2><Archive :size="18" />定期备份</h2>
    <template v-if="info">
      <p>仅在应用运行时定期执行。ZIP 包含已保存的工作区和 images 目录，历史备份不会自动删除。</p>
      <fieldset :disabled="busy" @input="message = ''">
        <div class="row">
          <label><input v-model="enabled" type="checkbox" role="switch" />启用定期备份</label>
          <label>每 <input v-model.number="amount" type="number" min="1" :max="525600 / unit"
            step="1" required aria-label="备份周期" :aria-invalid="!validInterval" /></label>
          <select v-model="unit" aria-label="周期单位">
            <option :value="1">分钟</option>
            <option :value="60">小时</option>
            <option :value="1440">天</option>
          </select>
          <span :class="{ warning: !validInterval }">请输入正整数，折合 1–525600 分钟（默认 1 天）</span>
        </div>
        <div class="row">
          <label for="backup-directory">备份目录</label>
          <input id="backup-directory" v-model="directory" placeholder="输入绝对路径或选择目录" />
          <button @click="pick"><FolderOpen :size="16" />选择目录…</button>
        </div>
        <div class="row actions">
          <span role="status">
            <template v-if="action">{{ action }}中…</template>
            <template v-else-if="message">{{ message }}</template>
            <template v-else-if="!absolute">请填写绝对路径并保存后再备份。</template>
            <template v-else-if="directoryChanged">目录尚未保存，请先保存设置。</template>
            <template v-else>关闭定期备份后仍可立即备份。</template>
          </span>
          <button :disabled="!canBackup" @click="backup">立即备份</button>
          <button class="primary" :disabled="!canSave" @click="save">保存设置</button>
        </div>
      </fieldset>
      <p class="history">上次成功：{{ lastSuccess }}<span v-if="info.lastFile">{{ info.lastFile }}</span></p>
      <p v-if="info.lastError" class="warning" role="alert">最近备份失败：{{ info.lastError }}</p>
    </template>
    <p v-else-if="!error" role="status">正在读取备份设置…</p>
    <p v-if="error" class="warning" role="alert">
      {{ error }}
      <button v-if="!info" @click="refresh">重试</button>
    </p>
  </section>
</template>

<style scoped>
h2, .row, label, button { display: flex; align-items: center; gap: 7px; }
h2 { margin: 0; font-size: 14px; font-weight: 600; }
h2 svg, .actions span { color: var(--accent); }
p, .row { margin: 7px 0 0; overflow-wrap: anywhere; }
p, .row span { color: var(--muted); }
fieldset { min-width: 0; margin: 0; border: none; padding: 0; }
.row { flex-wrap: wrap; }
label, select, input[type=checkbox] { cursor: pointer; }
input[type=checkbox] { width: 16px; height: 16px; margin: 0; }
input:not([type=checkbox]), select, button {
  height: 29px; border: 1px solid var(--line); border-radius: 8px; padding: 0 9px; background: var(--paper);
}
input[type=number] { width: 92px; }
#backup-directory { flex: 1; min-width: 130px; }
.actions span { flex: 1; }
button:enabled:hover { color: var(--accent); background: var(--soft); }
button.primary { background: var(--accent); border-color: var(--accent); color: white; }
button.primary:enabled:hover { background: #244ac0; color: white; }
.history { border-top: 1px solid var(--line); padding-top: 7px; user-select: text; }
.history span { margin-left: 10px; color: var(--ink); font-family: var(--user-text-font, Consolas, monospace); }
.warning, .row .warning { color: #922e20; }
</style>

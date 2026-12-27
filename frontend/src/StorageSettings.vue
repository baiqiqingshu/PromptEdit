<script setup>
import { computed, inject, onMounted, ref } from 'vue'
import { ArrowLeft, FolderOpen, Lock } from 'lucide-vue-next'

const emit = defineEmits(['close'])
const { changeStorage } = inject('workspace')
const app = () => window.go.main.App
const modes = { default: '默认目录', custom: '自定义目录', portable: '便携模式' }
const info = ref(null)
const mode = ref('default')
const customDir = ref('')
const copyCurrent = ref(false)
const busy = ref(false)
const error = ref('')
const confirmation = ref(null)
const locked = computed(() => info.value?.mode === 'env')
const target = computed(() => {
  if (mode.value === 'custom') return customDir.value
  return mode.value === 'portable' ? info.value?.portableDir : info.value?.defaultDir
})
const canChange = computed(() => info.value && !locked.value && !busy.value && target.value?.trim()
  && (target.value !== info.value.dir || (!copyCurrent.value && mode.value !== info.value.mode)))
const action = computed(() => copyCurrent.value ? '复制并切换' : '切换工作区')

async function perform(label, task) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try {
    await task()
  } catch (reason) {
    error.value = `${label}失败：${reason?.message || reason || '请稍后重试'}`
  } finally {
    busy.value = false
  }
}

function load() {
  return perform('读取存储设置', async () => {
    info.value = await app().StorageInfo()
    mode.value = info.value.mode
    if (mode.value === 'custom') customDir.value = info.value.dir
  })
}
onMounted(load)

function pick() {
  return perform('选择目录', async () => {
    const dir = await app().PickDirectory()
    if (dir) customDir.value = dir
  })
}

function apply() {
  confirmation.value.close()
  if (!canChange.value) return
  return perform(action.value, async () => {
    await changeStorage(mode.value, target.value, copyCurrent.value)
    window.location.reload()
  })
}
</script>

<template>
  <main class="settings">
    <div class="content">
      <header>
        <button :disabled="busy" @click="emit('close')"><ArrowLeft :size="16" />返回</button>
        <h1>存储设置</h1>
      </header>
      <template v-if="info">
        <section>
          <div class="row">
            <h2>当前工作区 <span>{{ locked ? '环境变量' : modes[info.mode] }}</span></h2>
            <button :disabled="busy" @click="perform('打开目录', () => app().OpenStorage())">
              <FolderOpen :size="16" />打开目录
            </button>
          </div>
          <p class="path">{{ info.dir }}</p>
          <p v-if="locked"><Lock :size="14" /> 存储位置已由 PROMPTTREE_HOME 锁定。请取消该环境变量并重启应用后再更改。</p>
        </section>
        <section v-if="!locked">
          <h2>目标工作区</h2>
          <fieldset :disabled="busy" @change="error = ''">
            <legend>存储位置</legend>
            <div class="choices">
              <label v-for="(name, key) in modes" :key="key">
                <input v-model="mode" type="radio" name="mode" :value="key" />{{ name }}
              </label>
            </div>
            <p v-if="mode === 'portable'">使用程序所在目录下的 data 文件夹。</p>
            <div class="row">
              <p class="path">{{ target || '请先选择目标目录' }}</p>
              <button v-if="mode === 'custom'" @click="pick">选择目录…</button>
            </div>
          </fieldset>
          <fieldset :disabled="busy" @change="error = ''">
            <legend>切换方式</legend>
            <label>
              <input v-model="copyCurrent" type="radio" name="copy" :value="false" />
              使用目标目录中的工作区，若不存在则新建
            </label>
            <label>
              <input v-model="copyCurrent" type="radio" name="copy" :value="true" />
              复制当前工作区并切换，不覆盖已有工作区
            </label>
          </fieldset>
          <div class="row">
            <p>原目录中的数据将保留。切换成功后页面会重新加载。</p>
            <button class="primary" :disabled="!canChange" @click="confirmation.showModal()">{{ action }}</button>
          </div>
        </section>
      </template>
      <p v-else-if="busy" role="status">正在读取存储设置…</p>
      <div v-if="error" class="error row" role="alert">
        {{ error }}
        <button v-if="!info" @click="load">重试</button>
        <button v-else @click="error = ''">关闭提示</button>
      </div>
    </div>
    <dialog ref="confirmation" aria-labelledby="confirm-title">
      <h2 id="confirm-title">确认{{ action }}？</h2>
      <p>{{ copyCurrent ? '将当前工作区复制到以下目录并切换。如果已有工作区，复制将停止，不会覆盖。' : '将打开以下目录中的工作区，若不存在则新建。当前数据不会复制到目标目录。' }}</p>
      <p class="path">{{ target }}</p>
      <p>原文件将保留，切换成功后页面会重新加载。</p>
      <footer>
        <button autofocus @click="confirmation.close()">取消</button>
        <button class="primary" :disabled="!canChange" @click="apply">确认{{ action }}</button>
      </footer>
    </dialog>
  </main>
</template>

<style scoped>
.settings { flex: 1; min-width: 0; overflow: auto; background: var(--panel); }
.content { width: min(760px, 94%); margin: 28px auto; }
header, .row, .choices, label, button, footer { display: flex; align-items: center; gap: 10px; }
.row, .choices { flex-wrap: wrap; }
.row { justify-content: space-between; }
header { gap: 18px; }
h1, h2 { margin: 0; font-size: 20px; }
h2 { font-size: 16px; }
span { margin-left: 6px; padding: 3px 8px; border-radius: 6px; background: var(--soft); color: var(--accent); font-size: 12px; }
section, dialog { background: white; color: var(--ink); padding: 22px; border: 1px solid var(--line); border-radius: 14px; }
section { margin-top: 18px; }
p { color: var(--muted); margin: 12px 0 0; overflow-wrap: anywhere; }
.path { background: var(--panel); border-radius: 7px; color: var(--ink); padding: 10px 12px; user-select: text; }
.row p { margin: 0; flex: 1 1 260px; }
fieldset { border: none; margin: 18px 0; padding: 0; min-width: 0; }
legend { color: var(--muted); padding: 0; }
label { margin-top: 10px; cursor: pointer; gap: 7px; }
input { accent-color: var(--accent); margin: 0; }
.choices { column-gap: 24px; margin-bottom: 12px; }
fieldset p + .row { margin-top: 10px; }
button { gap: 7px; border: 1px solid var(--line); border-radius: 7px; background: white; padding: 7px 12px; }
button:enabled:hover { background: var(--soft); }
.primary { background: var(--accent); color: white; border-color: var(--accent); }
.primary:enabled:hover { background: #115442; }
.error { margin-top: 14px; padding: 12px; border-radius: 8px; background: #fff3ef; color: #922e20; overflow-wrap: anywhere; }
dialog { width: min(460px, 94vw); }
dialog::backdrop { background: #172e2855; }
footer { justify-content: flex-end; margin-top: 22px; }
</style>

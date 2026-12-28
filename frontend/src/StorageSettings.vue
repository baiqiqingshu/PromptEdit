<script setup>
import { computed, inject, onMounted, ref } from 'vue'
import { ArrowLeft, ArrowRightLeft, Database, Folder, FolderOpen, HardDrive, Info, Lock, Type, Usb } from 'lucide-vue-next'

const emit = defineEmits(['close'])
const font = defineModel('font', { type: String, required: true })
const families = ref(['微软雅黑', 'Microsoft YaHei UI', '宋体', '黑体', '楷体', '等线', 'PingFang SC',
  'Noto Sans CJK SC', 'Segoe UI', 'Arial', 'Consolas'])
const canListFonts = typeof window.queryLocalFonts === 'function'
const listing = ref(false)
const fontHint = ref('可选择或输入已安装的字体名称，未安装时使用默认字体。')
async function listFonts() {
  listing.value = true
  try {
    const local = await window.queryLocalFonts()
    const names = [...new Set(local.map(item => item.family))].sort((a, b) => a.localeCompare(b, 'zh-CN'))
    if (names.length) families.value = names
    fontHint.value = `已读取 ${names.length} 种系统字体，也可手动输入。`
  } catch {
    fontHint.value = '无法读取字体列表，请手动输入系统字体名称。'
  } finally {
    listing.value = false
  }
}
const { changeStorage } = inject('workspace')
const app = () => window.go.main.App
const modes = {
  default: { name: '默认目录', icon: HardDrive, hint: '使用系统用户数据目录' },
  custom: { name: '自定义目录', icon: Folder, hint: '自行选择存储文件夹' },
  portable: { name: '便携模式', icon: Usb, hint: '使用程序目录下的 data 文件夹' }
}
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
    <header>
      <button :disabled="busy" @click="emit('close')"><ArrowLeft :size="16" />返回</button>
      <h1>字体与存储设置</h1>
    </header>
    <div class="scroll">
      <section>
        <div class="row font-row">
          <h2><Type :size="17" /><label for="font">系统字体</label></h2>
          <input id="font" v-model.trim="font" list="font-families" placeholder="默认字体" maxlength="128" />
          <datalist id="font-families">
            <option v-for="family in families" :key="family" :value="family" />
          </datalist>
          <button v-if="canListFonts" :disabled="listing" @click="listFonts">读取系统字体</button>
          <button :disabled="!font" @click="font = ''">恢复默认</button>
        </div>
        <p aria-live="polite">{{ fontHint }}</p>
      </section>
      <template v-if="info">
        <section>
          <div class="row">
            <h2><Database :size="18" />当前工作区 <span class="badge">{{ locked ? '环境变量' : modes[info.mode]?.name }}</span></h2>
            <button :disabled="busy" @click="perform('打开目录', () => app().OpenStorage())">
              <FolderOpen :size="16" />打开目录
            </button>
          </div>
          <p class="path current"><Folder :size="17" />{{ info.dir }}</p>
          <p v-if="locked" class="note"><Lock :size="16" /> 存储位置已由 PROMPTTREE_HOME 锁定。请取消该环境变量并重启应用后再更改。</p>
        </section>
        <section v-if="!locked">
          <fieldset :disabled="busy" @change="error = ''">
            <legend>存储位置</legend>
            <div class="choices">
              <label v-for="(option, key) in modes" :key="key" :class="{ chosen: mode === key }">
                <component :is="option.icon" :size="18" />
                <strong>{{ option.name }}</strong>
                <input v-model="mode" type="radio" name="mode" :value="key" />
                <small>{{ option.hint }}</small>
              </label>
            </div>
            <div class="row target">
              <span>目标目录</span>
              <p class="path" aria-live="polite">{{ target || '请先选择目标目录' }}</p>
              <button v-if="mode === 'custom'" @click="pick"><FolderOpen :size="16" />选择目录…</button>
            </div>
          </fieldset>
          <fieldset :disabled="busy" @change="error = ''">
            <legend>切换方式</legend>
            <label>
              <input v-model="copyCurrent" type="radio" name="copy" :value="false" />
              <strong>直接切换</strong><span>打开目标目录中的工作区，若不存在则新建</span>
            </label>
            <label>
              <input v-model="copyCurrent" type="radio" name="copy" :value="true" />
              <strong>复制并切换</strong><span>复制当前工作区，不覆盖目标目录中已有的工作区</span>
            </label>
          </fieldset>
          <div class="row apply">
            <p class="note"><Info :size="16" />原目录中的数据将保留。切换成功后页面会重新加载。</p>
            <button class="primary" :disabled="!canChange" @click="confirmation.showModal()"><ArrowRightLeft :size="16" />{{ action }}</button>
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
      <h2 id="confirm-title"><ArrowRightLeft :size="18" />确认{{ action }}？</h2>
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
.settings { flex: 1; min-width: 0; display: flex; flex-direction: column; background: var(--panel); font-size: 13px; }
.scroll { overflow: auto; flex: 1; padding: 10px max(12px, 50% - 460px); }
header, h2, .row, label, button, footer, .note, .current { display: flex; align-items: center; gap: 7px; }
.font-row { flex-wrap: wrap; }
#font { flex: 1; min-width: 140px; height: 29px; border: 1px solid var(--line); border-radius: 7px; padding: 0 8px; cursor: text; }
svg { flex-shrink: 0; }
.row { justify-content: space-between; }
header { flex: 0 0 var(--bar-height); gap: 12px; border-bottom: 1px solid var(--line); background: var(--paper); padding: 0 14px; }
h1 { margin: 0; font-size: 16px; border-left: 1px solid var(--line); padding-left: 12px; }
h2, legend { margin: 0; padding: 0; font-size: 14px; font-weight: 600; }
h2 svg, .note svg { color: var(--accent); }
.badge { padding: 2px 9px; border-radius: 12px; background: var(--soft); color: var(--accent); font-size: 12px; font-weight: 500; }
section, dialog { background: var(--paper); color: var(--ink); padding: 10px 14px; border: 1px solid var(--line); border-radius: 12px; box-shadow: var(--shadow); }
section + section { margin-top: 10px; }
p { color: var(--muted); margin: 6px 0 0; overflow-wrap: anywhere; }
.path { background: var(--panel); border-radius: 8px; color: var(--ink); padding: 6px 9px; user-select: text; font-family: var(--user-font, Consolas, "Microsoft YaHei UI", monospace); }
.current { font-size: 13px; font-weight: 600; }
.current svg { color: #d57b36; fill: var(--warm); }
.row p { margin: 0; flex: 1; min-width: 0; }
.target { margin-top: 12px; color: var(--muted); }
.target button { color: var(--accent); }
fieldset { border: none; margin: 0; padding: 0; min-width: 0; }
fieldset + fieldset, .apply { border-top: 1px solid var(--line); margin-top: 9px; padding-top: 8px; }
legend { float: left; width: 100%; margin-bottom: 5px; }
legend + * { clear: both; }
label { cursor: pointer; border-radius: 10px; transition: background .14s, border-color .14s; }
fieldset:disabled label { cursor: not-allowed; opacity: .65; }
fieldset:enabled label:hover { background: var(--panel); }
fieldset > label { min-height: 27px; padding: 3px 6px; }
fieldset > label strong { width: 80px; }
fieldset > label span, small { color: var(--muted); }
input { margin: 0; width: 16px; height: 16px; cursor: inherit; }
input:checked + strong { color: var(--accent); }
.choices { display: grid; grid-template-columns: repeat(3, 1fr); gap: 8px; }
.choices label { display: grid; grid-template-columns: 18px 1fr 16px; gap: 3px 6px; padding: 7px 10px; border: 1px solid var(--line); }
.choices label:hover { border-color: #adbee9; }
.choices label.chosen { color: var(--accent); border-color: var(--accent); background: var(--soft); box-shadow: inset 0 0 0 .5px var(--accent); }
.choices label:has(:focus-visible) { outline: 2px solid var(--accent); outline-offset: 2px; }
.choices strong { font-size: 13px; }
small { grid-column: 1 / -1; font-size: 12px; }
button { gap: 5px; border: 1px solid var(--line); border-radius: 8px; background: var(--paper); padding: 0 9px; height: 29px; transition: background .14s, color .14s; }
button:enabled:hover { background: var(--soft); color: var(--accent); }
.primary { background: var(--accent); color: white; border-color: var(--accent); }
.primary:enabled:hover { background: #244ac0; color: white; }
.error { margin-top: 14px; padding: 12px; border-radius: 8px; background: #fff3ef; color: #922e20; overflow-wrap: anywhere; }
dialog { width: min(460px, 94vw); padding: 22px; box-shadow: 0 18px 60px #15223d33; }
dialog::backdrop { background: #15223d66; }
footer { justify-content: flex-end; margin-top: 22px; }
</style>

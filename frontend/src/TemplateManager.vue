<script setup>
import { computed, inject, nextTick, onMounted, ref } from 'vue'
import { Layers, Plus, Search, Trash2, X } from 'lucide-vue-next'

const emit = defineEmits(['close'])
const { state, run, notify } = inject('workspace')
const manager = ref(null)
const prompt = ref(null)
const titleField = ref(null)
const search = ref('')
const templates = computed(() => state.value.templates)
const results = computed(() => {
  const query = search.value.trim().toLowerCase()
  return templates.value.filter(t => !query || t.title.toLowerCase().includes(query) || t.body.toLowerCase().includes(query))
})
const original = ref(null)
const title = ref('')
const body = ref('')
const dirty = computed(() => title.value !== (original.value?.title ?? '') || body.value !== (original.value?.body ?? ''))
const references = computed(() => state.value.nodes.filter(node => node.templateIds?.includes(original.value?.id)).length)
const busy = ref(false)
const deleting = ref(false)
let pendingAction

function edit(item) {
  original.value = item ? { ...item } : null
  title.value = item?.title ?? ''
  body.value = item?.body ?? ''
  if (!item) nextTick(() => titleField.value?.focus())
}

onMounted(() => {
  edit(templates.value[0])
  manager.value.showModal()
})

function confirmAction(action, remove = false) {
  if (busy.value) return
  if (!remove && !dirty.value) return action()
  pendingAction = action
  deleting.value = remove
  prompt.value.showModal()
}

function choose(item) {
  if (item && original.value?.id === item.id) return
  confirmAction(() => edit(item))
}

function close() {
  confirmAction(() => emit('close'))
}

async function save() {
  if (busy.value || !dirty.value || !title.value.trim() || !body.value.trim()) return
  busy.value = true
  try {
    const id = original.value?.id
    const response = await run({ op: 'template', id, title: title.value.trim(), body: body.value })
    search.value = ''
    edit(templates.value.find(t => t.id === (id ?? response.id)))
    notify(id ? '模板已保存' : '模板已创建')
  } catch {
    // run 已提示错误，保留表单供重试。
  } finally {
    busy.value = false
  }
}

async function removeTemplate() {
  busy.value = true
  try {
    await run({ op: 'deleteTemplate', id: original.value.id })
    search.value = ''
    edit(templates.value[0])
    notify('模板已删除')
  } catch {
    // run 已提示错误，保留当前选择。
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <Teleport to="body">
    <dialog ref="manager" class="manager" aria-label="模板管理" @cancel.prevent="close" @keydown.stop>
      <header>
        <Layers :size="19" />
        <h2>模板管理</h2>
        <button class="icon" aria-label="关闭" :disabled="busy" @click="close"><X :size="18" /></button>
      </header>
      <div class="workspace">
        <aside>
          <button class="create" :disabled="busy" @click="choose(null)"><Plus :size="16" />新建模板</button>
          <label class="search">
            <Search :size="15" />
            <input v-model="search" type="search" placeholder="搜索名称或内容" aria-label="搜索模板" />
          </label>
          <div class="list">
            <button v-for="item in results" :key="item.id" :aria-pressed="original?.id === item.id"
              :title="item.title" :disabled="busy" @click="choose(item)">
              <strong>{{ item.title }}</strong>
              <span>{{ item.body }}</span>
            </button>
            <p v-if="!results.length">{{ templates.length ? '未找到匹配的模板' : '暂无模板' }}</p>
          </div>
        </aside>
        <form @submit.prevent="save">
          <div class="heading">
            <h3>{{ original ? '编辑模板' : '新建模板' }}</h3>
            <span v-if="dirty" class="status">未保存</span>
            <span v-else-if="original">{{ references }} 个节点引用</span>
          </div>
          <label for="template-title">模板名称</label>
          <input id="template-title" ref="titleField" v-model="title" :disabled="busy" placeholder="例如：输出格式" required />
          <label for="template-body">模板内容</label>
          <textarea id="template-body" v-model="body" :disabled="busy" placeholder="输入需要重复使用的提示词或约束…" required></textarea>
          <footer>
            <button v-if="original" type="button" class="danger" :disabled="busy" @click="confirmAction(removeTemplate, true)">
              <Trash2 :size="15" />删除
            </button>
            <button type="button" class="cancel" :disabled="busy" @click="close">取消</button>
            <button class="primary" :disabled="busy || !dirty || !title.trim() || !body.trim()">
              {{ original ? '保存修改' : '创建模板' }}
            </button>
          </footer>
        </form>
      </div>
      <dialog ref="prompt" class="confirm" aria-labelledby="confirm-title" @cancel.stop>
        <h3 id="confirm-title">{{ deleting ? '确认删除模板？' : '放弃未保存的修改？' }}</h3>
        <p v-if="deleting">将永久删除「{{ original?.title }}」，并从引用它的 {{ references }} 个节点中移除此模板。此操作无法撤销。</p>
        <p v-else>当前模板的修改尚未保存，放弃后将无法恢复。</p>
        <footer>
          <button autofocus @click="prompt.close()">取消</button>
          <button class="destructive" @click="prompt.close(); pendingAction()">{{ deleting ? '确认删除' : '放弃修改' }}</button>
        </footer>
      </dialog>
    </dialog>
  </Teleport>
</template>

<style scoped>
dialog {
  margin: auto; padding: 0; border: 1px solid var(--line); border-radius: 14px; color: var(--ink);
  background: white; box-shadow: 0 20px 70px #122e2426; font-size: 13px;
}
dialog::backdrop { background: rgb(17 36 30 / 30%); }
.manager[open] { display: flex; flex-direction: column; width: min(840px, 94vw); height: min(580px, 90vh); overflow: hidden; }
header, footer, button, .search, .heading { display: flex; align-items: center; gap: 8px; }
header { padding: 14px 20px; border-bottom: 1px solid var(--line); color: var(--accent); }
h2, h3 { font-size: 16px; font-weight: 600; margin: 0; color: var(--ink); }
button, input, textarea, .search {
  box-sizing: border-box; font: inherit; color: inherit; border: 1px solid var(--line); border-radius: 7px; background: white;
}
button { padding: 0 14px; height: 34px; cursor: pointer; justify-content: center; flex: none; white-space: nowrap; }
button:hover:not(:disabled) { background: var(--soft); color: var(--accent); }
button:disabled { opacity: .5; cursor: default; }
.icon { margin-left: auto; border: 0; width: 30px; height: 30px; padding: 0; color: var(--muted); }
.workspace { display: flex; flex: 1; min-height: 0; }
aside, form { display: flex; flex-direction: column; min-width: 0; }
aside { width: 30%; box-sizing: border-box; background: var(--panel); padding: 16px 12px; border-right: 1px solid var(--line); gap: 12px; }
.create { color: var(--accent); font-weight: 600; }
.search { padding: 0 10px; color: var(--muted); flex: none; }
.search input { flex: 1; min-width: 0; border: 0; padding: 0; height: 32px; color: var(--ink); outline: none; }
.list { overflow: auto; }
.list button { display: block; width: 100%; text-align: left; padding: 10px; height: auto; background: transparent; border: 0; margin-bottom: 3px; }
.list button[aria-pressed=true] { background: var(--soft); color: var(--accent); box-shadow: inset 3px 0 var(--accent); }
.list strong, .list span { display: block; text-overflow: ellipsis; overflow: hidden; }
.list strong { font-weight: 600; }
.list span, .heading span, .list p { color: var(--muted); font-size: 12px; }
.list span { margin-top: 5px; }
.list p { text-align: center; }
form { flex: 1; padding: 22px 24px; overflow: auto; }
.heading { justify-content: space-between; }
.heading .status { color: var(--accent); }
form label { margin: 18px 0 7px; font-weight: 500; }
form input, textarea { padding: 9px 11px; width: 100%; font-size: 14px; }
form input:focus, textarea:focus, .search:focus-within { outline: none; border-color: var(--accent); box-shadow: 0 0 0 3px var(--soft); }
textarea { flex: 1; min-height: 100px; resize: none; line-height: 1.75; }
footer { justify-content: flex-end; margin-top: 20px; }
.cancel { margin-left: auto; }
.primary, .destructive { color: white; background: var(--accent); border: 0; }
.primary:hover:not(:disabled) { color: white; background: var(--accent); filter: brightness(.92); }
.danger { color: #b44038; border: 0; padding: 0 7px; }
.danger:hover:not(:disabled) { color: #a2322b; background: #fff1ef; }
.destructive, .destructive:hover:not(:disabled) { background: #b44038; color: white; }
.confirm { width: min(340px, 76vw); padding: 24px; }
.confirm p { color: var(--muted); line-height: 1.75; overflow-wrap: anywhere; }
@media (max-width: 680px) {
  form, aside { padding: 12px; }
  footer button { padding-inline: 8px; }
}
</style>

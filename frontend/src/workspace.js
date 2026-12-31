import { computed, onMounted, onUnmounted, ref, shallowRef, watch } from 'vue'
import { readSession, storageInfo, writeSession } from './session.js'

const emptyState = () => ({ revision: 0, nodes: [], templates: [], history: [] })
const find = (data, id) => data.nodes.find(node => node.id === id)
const same = (a, b) => JSON.stringify(a) === JSON.stringify(b)

export function useWorkspace(confirmClose) {
  const state = ref(emptyState())
  const current = ref('')
  const tabIds = shallowRef([])
  const tabs = computed(() => {
    const byId = new Map(state.value.nodes.map(node => [node.id, node]))
    return tabIds.value.map(id => byId.get(id)).filter(Boolean)
  })
  const selected = computed(() => find(state.value, current.value) ?? null)
  const ready = ref(false)
  const closing = ref(false)
  const message = ref('')
  const error = ref('')
  const conflict = shallowRef(null)
  let saved = emptyState()
  let draft = null
  let queue = Promise.resolve()
  let dirtyQueue = Promise.resolve()
  let dirty = false
  let polling = false
  let confirming = false
  const switching = ref(false)
  let awaitingReload = false
  let debounce, toast, poll, unsubscribe
  const app = () => window.go.main.App

  watch([current, tabIds], ([active, ids]) => {
    if (ready.value) writeSession('tabs', { active, ids })
  })

  function activate(id) {
    if (id && !tabIds.value.includes(id)) tabIds.value = [...tabIds.value, id]
    current.value = id
  }

  function reconcileTabs(nodes) {
    const session = ready.value ? null : readSession('tabs', null)
    const restore = Array.isArray(session?.ids)
    const ids = restore ? session.ids : tabIds.value
    const active = restore ? session.active : current.value
    const valid = new Set(nodes.map(node => node.id))
    const remaining = [...new Set(ids.filter(id => valid.has(id)))]
    if (restore || remaining.length !== ids.length) tabIds.value = remaining
    if (valid.has(active)) activate(active)
    else if (remaining.length) activate(remaining.at(-1))
    else if (!ready.value && !(restore && !ids.length && active === '')) {
      activate((nodes.find(node => node.kind === 'task') ?? nodes[0])?.id ?? '')
    } else activate('')
  }

  function notify(text) {
    clearTimeout(toast)
    message.value = text
    toast = setTimeout(() => { message.value = '' }, 3200)
  }

  function setDirty(value) {
    if (dirty === value) return
    dirty = value
    dirtyQueue = dirtyQueue.then(() => app().SetDirty(value)).catch(reason => {
      dirty = !value
      notify(`无法同步窗口保存状态：${reason}`)
    })
  }

  function setTemplateDirty(value) {
    if (awaitingReload) return
    dirtyQueue = dirtyQueue.then(() => app().SetTemplateDirty(value)).catch(reason => {
      notify(`无法同步模板保存状态：${reason}`)
    })
  }

  function enqueue(action) {
    // Check at execution time: a refresh may already be queued behind ChangeStorage.
    const result = queue.then(() => {
      if (awaitingReload) throw new Error('数据存储已切换，正在等待重载')
      return action()
    })
    queue = result.catch(reason => {
      if (!awaitingReload) error.value = reason?.message || String(reason)
    })
    return result
  }

  async function request(payload) {
    const json = await app().Run(JSON.stringify(payload))
    return JSON.parse(json)
  }

  // Keep the server snapshot separate from the optimistic node shown to Vue.
  function publish(data) {
    const snapshotChanged = data !== saved
    saved = data
    state.value = draft ? {
      ...data,
      nodes: data.nodes.map(node => node.id === draft.id
        ? { ...node, ...draft.fields } : node),
    } : data
    if (snapshotChanged) reconcileTabs(data.nodes)
    ready.value = true
    error.value = ''
  }

  function merge(data) {
    if (draft) {
      const before = find(saved, draft.id)
      const after = find(data, draft.id)
      const overlaps = !after || Object.entries(draft.fields).some(([key, value]) =>
        !same(after[key], before[key]) && !same(after[key], value))
      if (overlaps) {
        conflict.value = { data, deleted: !after }
        throw new Error(after ? '外部修改与本地草稿冲突' : '当前节点已被外部删除')
      }
    }
    publish(data)
  }

  function patch(fields) {
    if (!selected.value || closing.value || switching.value || awaitingReload) return
    const id = current.value
    // Replace rather than mutate: an in-flight save holds the previous draft.
    draft = { id, fields: { ...draft?.fields, ...JSON.parse(JSON.stringify(fields)) } }
    publish(saved)
    setDirty(true)
    clearTimeout(debounce)
    debounce = setTimeout(() => { flush() }, 450)
  }

  async function drain() {
    let retried = false
    clearTimeout(debounce)
    while (draft) {
      if (conflict.value) throw new Error('请先处理草稿冲突')
      const sent = draft
      let response
      try {
        response = await request({
          op: 'update', id: sent.id, ...sent.fields, revision: saved.revision,
        })
      } catch (reason) {
        // Rebase disjoint external edits, but never retry a conflicting field.
        const remote = await request({ op: 'list' })
        if (remote.state.revision !== saved.revision) {
          merge(remote.state)
          if (!retried) {
            retried = true
            continue
          }
        }
        throw reason
      }
      if (sent === draft) {
        draft = null
      } else {
        const fields = Object.fromEntries(Object.entries(draft.fields)
          .filter(([key, value]) => !same(value, sent.fields[key])))
        draft = Object.keys(fields).length ? { id: sent.id, fields } : null
      }
      publish(response.state)
    }
    setDirty(false)
  }

  const flush = () => enqueue(drain)

  async function changeStorage(mode, dir, copyCurrent, existingOnly = false) {
    if (switching.value || closing.value || conflict.value) throw new Error('当前无法切换工作区')
    document.activeElement?.blur?.()
    switching.value = true
    return enqueue(async () => {
      try {
        await drain()
        await dirtyQueue
        const location = existingOnly
          ? await app().SwitchWorkspace(mode, dir)
          : await app().ChangeStorage(mode, dir, copyCurrent)
        awaitingReload = true
        clearInterval(poll)
        return location
      } finally {
        switching.value = awaitingReload
      }
    })
  }

  function select(id) {
    return enqueue(async () => {
      while (draft) await drain()
      if (find(saved, id)) activate(id)
    })
  }

  function closeTab(id, scope = 'single') {
    return enqueue(async () => {
      while (draft) await drain()
      const ids = tabIds.value
      const index = ids.indexOf(id)
      if (index < 0) return
      let remaining
      switch (scope) {
        case 'single': remaining = ids.filter(item => item !== id); break
        case 'others': remaining = [id]; break
        case 'left': remaining = ids.slice(index); break
        case 'right': remaining = ids.slice(0, index + 1); break
        case 'all': remaining = []; break
        default: return
      }
      if (remaining.length === ids.length) return
      tabIds.value = remaining
      if (!remaining.includes(current.value)) {
        activate(remaining.includes(id) ? id : remaining[index] ?? remaining.at(-1) ?? '')
      }
    })
  }

  function run(payload, expectedRevision) {
    return enqueue(async () => {
      while (draft) await drain()
      const revision = saved.revision
      if (expectedRevision !== undefined && expectedRevision !== revision) {
        throw new Error('数据版本已变化，本次操作未执行。请核对最新内容后重新确认。')
      }
      const response = await request({ ...payload, revision })
      merge(response.state)
      return response
    })
  }

  async function createNode(kind, parentId = '', { title, templateIds, revision } = {}) {
    const created = await run({ op: 'create', kind, parentId, title, templateIds }, revision)
    await select(created.id)
    if (current.value !== created.id) {
      error.value = '新建的节点已不存在'
      throw new Error(error.value)
    }
  }

  function refresh(source = 'manual', checkWindow) {
    return enqueue(async () => {
      checkWindow?.()
      if (closing.value || conflict.value) return
      const { state: data } = await request({ op: 'list' })
      // A dialog may have opened while the list request was in flight.
      checkWindow?.()
      if (!ready.value || saved.revision !== data.revision) merge(data)
      // Window refresh only reconciles the snapshot; leave autosave on its own schedule.
      if (draft && source === 'window') return
      if (draft && (source === 'manual' || error.value)) await drain()
      error.value = ''
    })
  }

  function resolve(keepLocal) {
    return enqueue(async () => {
      if (!conflict.value) return
      const { data, deleted } = conflict.value
      if (keepLocal && deleted) {
        const { kind, title, body, tags, templateIds, templateOverride, params } = selected.value
        const latest = await request({ op: 'list' })
        const result = await request({ op: 'create', kind, title, parentId: '', revision: latest.state.revision })
        current.value = result.id
        const available = new Set(result.state.templates.filter(item => item.kind !== 'folder').map(item => item.id))
        const fields = { title, body, tags, templateIds: (templateIds ?? []).filter(id => available.has(id)) }
        fields.params = params ?? {}
        if (kind === 'task') fields.templateOverride = !!templateOverride
        draft = { id: result.id, fields }
        publish(result.state)
      } else {
        if (!keepLocal) draft = null
        publish(data)
      }
      conflict.value = null
      await drain()
      notify(keepLocal ? '已保存本地草稿' : '已采用外部版本')
    })
  }

  async function close() {
    if (confirming || closing.value || switching.value || awaitingReload) return
    confirming = true
    try {
      if (confirmClose && await confirmClose() !== true) return
      closing.value = true
      await flush()
      await dirtyQueue
      await app().Quit()
    } catch (reason) {
      closing.value = false
      error.value = reason?.message || String(reason)
    } finally {
      confirming = false
    }
  }

  onMounted(() => {
    unsubscribe = window.runtime?.EventsOn('flush-before-close', close)
    enqueue(async () => {
      try { storageInfo.value = await app().StorageInfo() }
      catch { storageInfo.value = null }
    })
    refresh()
    poll = setInterval(() => {
      if (polling || closing.value || conflict.value) return
      polling = true
      const finish = () => { polling = false }
      refresh('poll').then(finish, finish)
    }, 3000)
  })
  onUnmounted(() => {
    clearTimeout(debounce)
    clearTimeout(toast)
    clearInterval(poll)
    unsubscribe?.()
  })

  return {
    workspace: { state, selected, select, run, createNode, patch, flush, notify, changeStorage },
    ready, closing, switching, tabs, closeTab, message, error, conflict, resolve, refresh, setTemplateDirty,
  }
}

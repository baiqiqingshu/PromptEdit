<script setup>
import { nextTick, ref } from 'vue'
import { FileText, Folder, Trash2, TriangleAlert } from 'lucide-vue-next'

const dialog = ref(null)
const details = ref(null)

async function ask(summary) {
  details.value = summary
  await nextTick()
  const el = dialog.value
  if (!el) return false
  el.returnValue = ''
  el.showModal()
  await new Promise(resolve => el.addEventListener('close', resolve, { once: true }))
  details.value = null
  return el.isConnected && el.returnValue === 'delete'
}

defineExpose({ ask })
</script>

<template>
  <dialog v-if="details" ref="dialog" aria-labelledby="delete-title" aria-describedby="delete-summary delete-risk">
    <h3 id="delete-title">
      <Trash2 :size="20" aria-hidden="true" />删除{{ details.label }}？
    </h3>
    <div id="delete-summary">
      <strong>
        <component :is="details.directory ? Folder : FileText" :size="17" aria-hidden="true" />
        <bdi>{{ details.name }}</bdi>
      </strong>
      <p>{{ details.impact }}</p>
      <p v-if="details.draft">{{ details.draft }}</p>
    </div>
    <p id="delete-risk">
      <TriangleAlert :size="16" aria-hidden="true" />
      <span><template v-if="details.discard">当前{{ details.label }}未保存的修改也将丢失。</template>此操作无法撤销。</span>
    </p>
    <footer>
      <button type="button" autofocus @click="dialog.close()">取消</button>
      <button type="button" class="delete" @click="dialog.close('delete')">删除{{ details.label }}</button>
    </footer>
  </dialog>
</template>

<style scoped>
/*! Adapted from DawnUI approval-gate. See DAWNUI-LICENSE.md.
 * Required Notice: Copyright 2026 清晨方白晓 (Fang Baixiao in the morning)
 * PolyForm Noncommercial License 1.0.0. Commercial use requires prior permission.
 */
dialog {
  width: min(420px, 100vw - 32px); max-height: calc(100vh - 32px);
  margin: auto; padding: clamp(16px, 5vw, 24px); border: 0; border-radius: 14px;
  background: var(--paper); color: var(--ink); box-shadow: 0 18px 56px #0c1e4240;
  font-size: 14px; line-height: 1.6; overflow-wrap: anywhere;
}
dialog[open] { display: flex; flex-direction: column; }
dialog::backdrop { background: rgb(14 30 60 / 38%); }
h3, strong, #delete-risk, footer { display: flex; gap: 9px; }
h3 { align-items: center; margin: 0 0 16px; gap: 11px; font-size: 18px; font-weight: 600; }
svg { flex: none; }
h3 svg { box-sizing: content-box; padding: 8px; color: #b82f32; background: #fff0ee; border-radius: 10px; }
#delete-summary {
  overflow: auto; padding: 12px 14px; background: var(--panel); border-radius: 9px;
  color: #485a76; font-size: 13px; font-variant-numeric: tabular-nums;
}
strong { color: var(--ink); font-size: 15px; font-weight: 600; }
strong svg { color: var(--accent); margin-top: 3px; }
p { margin: 6px 0 0; text-wrap: pretty; }
#delete-risk { margin-top: 12px; align-items: flex-start; color: #a2322b; font-size: 13px; }
#delete-risk svg { margin-top: 2px; }
footer { justify-content: flex-end; flex-wrap: wrap; margin-top: 22px; gap: 10px; }
button { min-width: 78px; padding: 0 16px; min-height: 36px; border-radius: 8px; border: 1px solid #cbd5e4; }
button:hover { background: var(--panel); }
.delete { color: white; background: #c33336; border-color: transparent; font-weight: 600; }
.delete:hover { background: #aa262a; }
@media (prefers-reduced-motion: no-preference) {
  dialog[open] { animation: enter 160ms cubic-bezier(.16, 1, .3, 1); }
  @keyframes enter {
    from { opacity: .72; transform: translateY(6px) scale(.985); box-shadow: 0 8px 30px #0c1e4224; }
  }
}
</style>

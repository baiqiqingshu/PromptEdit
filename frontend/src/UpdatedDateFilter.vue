<script setup>
const model = defineModel({ type: Object, required: true })

const presets = [
  ['all', '全部'],
  ['today', '今天'],
  ['3', '近3天'],
  ['7', '近7天'],
  ['custom', '自定义'],
]

function update(key, value) {
  model.value = { ...model.value, [key]: value }
}
</script>

<template>
  <div class="updated-date" role="group" aria-label="更新日期">
    <div class="preset-row">
      <span>更新日期</span>
      <div class="presets">
        <button
          v-for="[value, label] in presets"
          :key="value"
          type="button"
          :aria-pressed="model.preset === value"
          @click="update('preset', value)"
        >{{ label }}</button>
      </div>
    </div>
    <template v-if="model.preset === 'custom'">
      <div class="dates">
        <label v-for="[key, text] in [['start', '开始'], ['end', '结束']]" :key="key">
          {{ text }}
          <input type="date" :value="model[key]" @input="update(key, $event.target.value)" />
        </label>
      </div>
      <span v-if="model.start && model.end && model.start > model.end" role="alert">
        开始日期不能晚于结束日期
      </span>
    </template>
  </div>
</template>

<style scoped>
.updated-date {
  min-width: 0;
  margin: 8px 10px 0;
  color: var(--subtle);
  font-size: var(--compact-size);
}

.preset-row, .dates {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 5px 8px;
}

.presets {
  flex: 1 1 15em;
  color: var(--ink);
  min-width: 0;
  display: grid;
  grid-template-columns: 2fr 2fr 2.6fr 2.6fr 3fr;
  padding: 3px;
  background: var(--panel);
  border-radius: 8px;
  container-type: inline-size;
}

.presets button {
  min-width: 0;
  white-space: nowrap;
  font-size: min(1em, 7.6cqi);
  line-height: 24px;
  border-radius: 6px;
}

.presets button:hover { color: var(--accent); }
.presets button[aria-pressed="true"] {
  color: var(--accent);
  background: var(--paper);
  box-shadow: var(--shadow);
}

.dates { margin-top: 6px; }
.dates label {
  flex: 1 1 125px;
  min-width: 0;
}

.dates input {
  display: block;
  width: 100%;
  min-width: 0;
  margin-top: 2px;
  padding: 4px;
  border: 1px solid var(--line);
  border-radius: 6px;
  background: var(--paper);
  color: var(--ink);
}

[role="alert"] {
  display: block;
  margin-top: 4px;
  color: var(--warm);
}
</style>

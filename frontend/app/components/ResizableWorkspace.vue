<template>
  <nav class="workspace-mobile-tabs" :aria-label="$t('workspace.panels')">
    <button v-for="(label, index) in [$t('workspace.tabSections'), $t('workspace.tabEdit'), $t('workspace.tabPreview')]" :key="label" type="button"
      :aria-controls="panelIds[index]" :aria-pressed="mobilePanel === index"
      @click="mobilePanel = index">{{ label }}</button>
  </nav>
  <div ref="workspace" class="resizable-workspace" :class="{ 'middle-collapsed': collapsed[1], [`mobile-panel-${mobilePanel}`]: true }" :style="columnStyle">
    <div id="workspace-structure" class="workspace-panel" :class="{ 'is-collapsed': collapsed[0] }"><slot name="structure" /></div>
    <div
      v-for="(label, index) in [$t('workspace.divider0'), $t('workspace.divider1')]"
      :key="label"
      class="workspace-divider"
      :class="[`workspace-divider-${index}`, { 'has-collapsed-panel': collapsed[index] || collapsed[index + 1], 'at-left-edge': collapsed.slice(0, index + 1).every(Boolean), 'at-right-edge': collapsed.slice(index + 1).every(Boolean) }]"
    >
      <div v-if="controlSides(index).length" class="workspace-collapse-buttons">
        <button
          v-for="side in controlSides(index)"
          :key="side"
          type="button"
          :aria-label="toggleLabel(index + side)"
          :aria-describedby="`workspace-tooltip-${index}-${side}`"
          :aria-expanded="!collapsed[index + side]"
          :aria-controls="panelIds[index + side]"
          :disabled="!collapsed[index + side] && visibleCount === 1"
          @click="togglePanel(index + side)"
        >
          {{ (side === 0) !== collapsed[index + side] ? '‹' : '›' }}
          <span :id="`workspace-tooltip-${index}-${side}`" class="workspace-tooltip" role="tooltip">{{ toggleLabel(index + side) }}</span>
        </button>
      </div>
      <div
      v-if="!collapsed[index] && !collapsed[index + 1]"
      class="workspace-resize-grip"
      role="separator"
      tabindex="0"
      aria-orientation="vertical"
      :aria-label="$t('workspace.resize', { label })"
      :aria-controls="index === 0 ? 'workspace-structure workspace-editor' : 'workspace-editor workspace-preview'"
      :aria-valuenow="Math.round(widths[index])"
      aria-valuemin="0"
      aria-valuemax="100"
      :title="$t('workspace.resizeHint')"
      @pointerdown="startResize($event, index)"
      @pointermove="moveResize"
      @pointerup="endResize"
      @pointercancel="endResize"
      @lostpointercapture="drag = null"
      @keydown="resizeWithKeyboard($event, index)"
      @dblclick="resetLayout"
    ></div>
    </div>
    <div id="workspace-editor" class="workspace-panel" :class="{ 'is-collapsed': collapsed[1] }"><slot name="editor" /></div>
    <div id="workspace-preview" class="workspace-panel" :class="{ 'is-collapsed': collapsed[2] }"><slot name="preview" /></div>
    <div v-if="drag" class="workspace-resize-overlay" />
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useLocalStorage } from '@vueuse/core'

const mobilePanel = defineModel('mobilePanel', { default: 1 })

const defaultWidths = [18, 41, 41]
const widths = useLocalStorage('otornado-editor-column-widths', [...defaultWidths], { initOnMounted: true })
const collapsed = ref([false, false, false])
const panelIds = ['workspace-structure', 'workspace-editor', 'workspace-preview']
const { t } = useI18n()
const panelNames = ['structure', 'editor', 'preview']
const dividerWidth = 4
const visibleCount = computed(() => collapsed.value.filter(value => !value).length)
const workspace = ref(null)
const drag = ref(null)
const columnStyle = computed(() => ({
  gridTemplateColumns: widths.value.flatMap((width, index) => {
    const column = collapsed.value[index] ? '0px' : `${width}fr`
    if (index === 2) return [column]
    const divider = collapsed.value[index] || collapsed.value[index + 1] ? 0 : dividerWidth
    return [column, `${divider}px`]
  }).join(' '),
}))

const toggleLabel = (index) => t(collapsed.value[index] ? 'workspace.show' : 'workspace.hide', { panel: t(`workspace.panel.${panelNames[index]}`) })

const controlSides = (index) => {
  // Adjacent dividers share one group, with one restore button per hidden panel.
  if (collapsed.value[1]) {
    return index === 0 ? [0, 1, 2].filter(panel => collapsed.value[panel]) : []
  }
  return collapsed.value[index] || collapsed.value[index + 1]
    ? [0, 1].filter(side => collapsed.value[index + side])
    : [0, 1]
}

const togglePanel = (index) => {
  if (!collapsed.value[index] && visibleCount.value === 1) return
  collapsed.value[index] = !collapsed.value[index]
}

const resetLayout = () => {
  collapsed.value = [false, false, false]
  widths.value = [...defaultWidths]
}

const adjustWidths = (index, delta, initialWidths, availableWidth) => {
  if (availableWidth <= 0) return
  const pairTotal = initialWidths[index] + initialWidths[index + 1]
  const leftMinimumPixels = index === 0 ? 160 : 240
  // Saved proportions may be reopened on a narrower screen.
  const minimumScale = Math.min(1, pairTotal / 100 * availableWidth / (leftMinimumPixels + 240))
  const minimumLeft = leftMinimumPixels * minimumScale / availableWidth * 100
  const minimumRight = 240 * minimumScale / availableWidth * 100
  const next = [...initialWidths]
  next[index] = Math.min(pairTotal - minimumRight, Math.max(minimumLeft, initialWidths[index] + delta / availableWidth * 100))
  next[index + 1] = pairTotal - next[index]
  widths.value = next
}

const startResize = (event, index) => {
  if (event.button !== 0) return
  event.preventDefault()
  event.currentTarget.focus()
  event.currentTarget.setPointerCapture(event.pointerId)
  collapsed.value = [false, false, false]
  drag.value = { index, startX: event.clientX, widths: [...widths.value], availableWidth: workspace.value.clientWidth - dividerWidth * 2 }
}

const moveResize = (event) => {
  if (!drag.value) return
  adjustWidths(drag.value.index, event.clientX - drag.value.startX, drag.value.widths, drag.value.availableWidth)
}

const endResize = (event) => {
  drag.value = null
  if (event.currentTarget.hasPointerCapture(event.pointerId)) event.currentTarget.releasePointerCapture(event.pointerId)
}

const resizeWithKeyboard = (event, index) => {
  if (!['ArrowLeft', 'ArrowRight'].includes(event.key)) return
  event.preventDefault()
  collapsed.value = [false, false, false]
  adjustWidths(index, (event.key === 'ArrowLeft' ? -1 : 1) * (event.shiftKey ? 50 : 10), widths.value, workspace.value.clientWidth - dividerWidth * 2)
}
</script>

<style scoped>
.workspace-mobile-tabs { display: flex; flex-shrink: 0; background: white; border-bottom: 1px solid #cbd5e1; }
.workspace-mobile-tabs button { flex: 1; min-height: 44px; color: #475569; font-weight: 700; border-bottom: 3px solid transparent; }
.workspace-mobile-tabs button[aria-pressed="true"] { color: #003366; border-bottom-color: #003366; background: #eff6ff; }
@media (max-width: 767px) {
  .resizable-workspace .workspace-panel { display: none; min-height: 0; flex: 1; overflow: hidden; }
  .mobile-panel-0 #workspace-structure, .mobile-panel-1 #workspace-editor, .mobile-panel-2 #workspace-preview { display: flex; }
}
.resizable-workspace { flex: 1; min-height: 0; display: flex; flex-direction: column; overflow-y: auto; }
.workspace-panel { display: flex; flex-direction: column; min-width: 0; }
.workspace-divider { display: none; }
.workspace-resize-overlay { position: fixed; inset: 0; z-index: 100; cursor: col-resize; user-select: none; }
@media (min-width: 768px) {
  .workspace-mobile-tabs { display: none; }
  .resizable-workspace { display: grid; overflow: hidden; }
  .workspace-panel { grid-row: 1; min-height: 0; overflow: hidden; }
  .workspace-panel.is-collapsed { visibility: hidden; pointer-events: none; }
  #workspace-structure { grid-column: 1; }
  #workspace-editor { grid-column: 3; }
  #workspace-preview { grid-column: 5; }
  .workspace-divider { position: relative; z-index: 10; display: flex; flex-direction: column; grid-row: 1; min-height: 0; width: 4px; background: #e2e8f0; user-select: none; }
  .workspace-divider.has-collapsed-panel { width: 0; background: transparent; }
  .workspace-divider:hover, .workspace-divider:has(:focus-visible) { z-index: 11; }
  .workspace-collapse-buttons { position: absolute; top: 50%; left: 50%; transform: translate(-50%, -50%); z-index: 1; display: flex; width: max-content; gap: 3px; padding: 2px; background: white; border: 1px solid #cbd5e1; border-radius: 5px; box-shadow: 0 1px 4px #0002; opacity: 0; pointer-events: none; transition: opacity 120ms ease; }
  .workspace-divider:hover .workspace-collapse-buttons, .workspace-divider:has(:focus-visible) .workspace-collapse-buttons, .workspace-divider.has-collapsed-panel .workspace-collapse-buttons { opacity: 1; pointer-events: auto; }
  .workspace-divider.at-left-edge .workspace-collapse-buttons { left: 0; transform: translateY(-50%); }
  .workspace-divider.at-right-edge .workspace-collapse-buttons { left: auto; right: 0; transform: translateY(-50%); }
  .workspace-collapse-buttons button { flex: none; width: 16px; height: 20px; padding: 0; border: 0; border-radius: 3px; background: white; color: #003366; font-size: 18px; line-height: 1; cursor: pointer; }
  .workspace-collapse-buttons button:hover, .workspace-collapse-buttons button:focus-visible { background: #2563eb; color: white; }
  .workspace-collapse-buttons button:disabled { opacity: .3; cursor: default; }
  .workspace-resize-grip { flex: 1; display: flex; align-items: center; justify-content: center; cursor: col-resize; touch-action: none; }
  .workspace-divider-0 { grid-column: 2; justify-self: start; }
  .workspace-divider-1 { grid-column: 4; justify-self: end; }
  .workspace-resize-grip:hover, .workspace-resize-grip:focus-visible { background: #2563eb; outline: none; }
  .workspace-tooltip { position: absolute; bottom: calc(100% + 8px); left: 50%; transform: translateX(-50%); padding: 6px 9px; border-radius: 4px; background: #0f172a; color: white; font-size: 12px; font-weight: 500; line-height: 1.4; white-space: nowrap; pointer-events: none; visibility: hidden; }
  .workspace-collapse-buttons button:hover .workspace-tooltip, .workspace-collapse-buttons button:focus-visible .workspace-tooltip { visibility: visible; }
  .workspace-divider.at-left-edge .workspace-tooltip { left: 0; transform: none; }
  .workspace-divider.at-right-edge .workspace-tooltip { left: auto; right: 0; transform: none; }
}
</style>

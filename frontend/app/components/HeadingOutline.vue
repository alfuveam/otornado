<template>
  <div v-if="headings.length" class="space-y-1">
    <div v-for="heading in headings" :key="heading.key" class="space-y-1">
      <div class="flex items-center gap-1 rounded hover:bg-blue-50">
        <button
          v-if="heading.subSections.length"
          type="button"
          :aria-label="$t('outline.toggle', { title: heading.title })"
          :aria-expanded="!collapsed[heading.key]"
          class="p-1 text-xs text-[#003366]"
          @click="collapsed[heading.key] = !collapsed[heading.key]"
        >{{ collapsed[heading.key] ? '+' : '−' }}</button>
        <button type="button" class="flex min-w-0 flex-1 items-center gap-2 rounded px-1.5 py-2 text-left text-xs font-semibold text-[#003366]" :title="heading.title" @click="$emit('select', heading)">
          <span class="shrink-0 text-[10px] text-gray-400">{{ heading.level.toUpperCase() }}</span>
          <span class="truncate flex-1">{{ heading.title }}</span>
          <span class="shrink-0 text-[10px] font-normal text-gray-400">{{ $t('outline.page', { n: heading.pageIndex + 1 }) }}</span>
        </button>
      </div>
      <div v-if="heading.subSections.length && !collapsed[heading.key]" class="ml-3 border-l border-gray-200 pl-2 space-y-1">
        <button v-for="subHeading in heading.subSections" :key="subHeading.key" type="button" class="flex w-full min-w-0 items-center gap-2 rounded px-1.5 py-2 text-left text-xs text-gray-700 hover:bg-blue-50" :title="subHeading.title" @click="$emit('select', subHeading)">
          <span class="shrink-0 text-[10px] text-gray-400">H2</span>
          <span class="truncate flex-1">{{ subHeading.title }}</span>
          <span class="shrink-0 text-[10px] text-gray-400">{{ $t('outline.page', { n: subHeading.pageIndex + 1 }) }}</span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'

defineProps({ headings: { type: Array, default: () => [] } })
defineEmits(['select'])
const collapsed = ref({})
</script>

<template>
  <div class="flex flex-col h-full bg-white">
    <!-- Toolbar (Light/NOAA Theme) -->
    <div v-if="editor" class="flex flex-wrap items-center gap-1 bg-gray-50 p-2 border-b border-gray-200 text-gray-700 shadow-sm">
      <button @click="editor.chain().focus().toggleBold().run()" :class="{ 'bg-[#003366] text-white font-bold': editor.isActive('bold') }" class="px-2 py-1.5 rounded-sm hover:bg-gray-200 transition-colors border border-transparent text-sm">B</button>
      <button @click="editor.chain().focus().toggleItalic().run()" :class="{ 'bg-[#003366] text-white font-bold': editor.isActive('italic') }" class="px-2 py-1.5 rounded-sm hover:bg-gray-200 transition-colors italic border border-transparent text-sm">I</button>
      <button @click="editor.chain().focus().toggleStrike().run()" :class="{ 'bg-[#003366] text-white font-bold': editor.isActive('strike') }" class="px-2 py-1.5 rounded-sm hover:bg-gray-200 transition-colors line-through border border-transparent text-sm">S</button>
      <div class="h-5 w-px bg-gray-300 mx-1"></div>
      <button @click="editor.chain().focus().toggleHeading({ level: 1 }).run()" :class="{ 'bg-[#003366] text-white': editor.isActive('heading', { level: 1 }) }" class="px-2 py-1.5 rounded-sm hover:bg-gray-200 transition-colors font-bold border border-transparent text-sm">H1</button>
      <button @click="editor.chain().focus().toggleHeading({ level: 2 }).run()" :class="{ 'bg-[#003366] text-white': editor.isActive('heading', { level: 2 }) }" class="px-2 py-1.5 rounded-sm hover:bg-gray-200 transition-colors font-bold border border-transparent text-sm">H2</button>
      <div class="h-5 w-px bg-gray-300 mx-1"></div>
      <button @click="editor.chain().focus().toggleBulletList().run()" :class="{ 'bg-[#003366] text-white': editor.isActive('bulletList') }" class="px-2 py-1.5 rounded-sm hover:bg-gray-200 transition-colors border border-transparent text-sm flex items-center gap-1">
        • Lista
      </button>
      <button @click="editor.chain().focus().toggleOrderedList().run()" :class="{ 'bg-[#003366] text-white': editor.isActive('orderedList') }" class="px-2 py-1.5 rounded-sm hover:bg-gray-200 transition-colors border border-transparent text-sm flex items-center gap-1">
        1. Lista
      </button>
      <div class="h-5 w-px bg-gray-300 mx-1"></div>
      <button @click="addImage" class="px-2 py-1.5 rounded-sm hover:bg-gray-200 transition-colors border border-transparent flex items-center gap-1 text-sm font-medium">
        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z"></path></svg>
        Imagem
      </button>
    </div>

    <!-- Editor Content Container (Simulate Paper) -->
    <div class="flex-1 overflow-y-auto bg-gray-200 p-4 sm:p-8 flex justify-center items-start">
      <div 
        class="w-full paginated-bg"
        :style="{ 
          maxWidth: paperDimensions.width,
          minHeight: paperDimensions.height,
          '--page-height': paperDimensions.height 
        }"
      >
        <!-- Editor Content -->
        <editor-content v-if="editor" :editor="editor" class="w-full outline-none text-gray-800 prose max-w-none prose-blue" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { useEditor, EditorContent } from '@tiptap/vue-3'
import StarterKit from '@tiptap/starter-kit'
import Image from '@tiptap/extension-image'
import { watch, onBeforeUnmount } from 'vue'

const props = defineProps({
  modelValue: {
    type: String,
    default: '',
  },
  paperSize: {
    type: String,
    default: 'a4',
  }
})

const emit = defineEmits(['update:modelValue'])

import { computed } from 'vue'

const paperSizesMap = {
  a4: { width: '210mm', height: '297mm' },
  a5: { width: '148mm', height: '210mm' },
  letter: { width: '215.9mm', height: '279.4mm' },
  legal: { width: '215.9mm', height: '355.6mm' }
}

const paperDimensions = computed(() => {
  return paperSizesMap[props.paperSize] || paperSizesMap['a4']
})

const editor = useEditor({
  extensions: [
    StarterKit,
    Image.configure({
      inline: true,
      allowBase64: true,
    })
  ],
  content: props.modelValue,
  onUpdate: () => {
    emit('update:modelValue', editor.value.getHTML())
  },
})

watch(() => props.modelValue, (value) => {
  if (!editor.value) return
  const isSame = editor.value.getHTML() === value
  if (isSame) return
  editor.value.commands.setContent(value, false)
})

onBeforeUnmount(() => {
  if (editor.value) {
    editor.value.destroy()
  }
})

const addImage = () => {
  const url = window.prompt('URL ou Base64 da Imagem:')
  if (url) {
    editor.value.chain().focus().setImage({ src: url }).run()
  }
}
</script>

<style>
/* TipTap ProseMirror default styles overrides */
.ProseMirror {
  outline: none;
  white-space: pre-wrap;
}
.ProseMirror p.is-editor-empty:first-child::before {
  content: attr(data-placeholder);
  float: left;
  color: #a1a1aa;
  pointer-events: none;
  height: 0;
}
.ProseMirror img {
  display: block;
  max-width: 100%;
  height: auto;
  margin: 0;
  border-radius: 0.25rem;
  box-shadow: 0 1px 3px rgba(0,0,0,0.12);
}

.paginated-bg {
  background-color: transparent;
  background-image: repeating-linear-gradient(
    to bottom,
    white 0,
    white calc(var(--page-height) - 2px),
    #d1d5db calc(var(--page-height) - 1px),
    #e5e7eb var(--page-height),
    #e5e7eb calc(var(--page-height) + 19px),
    #d1d5db calc(var(--page-height) + 20px)
  );
  box-shadow: 0 4px 6px rgba(0,0,0,0.1);
}

/* Add padding inside to simulate page margins so text doesn't hit the absolute edges */
.ProseMirror {
  padding: 20mm !important;
}
</style>

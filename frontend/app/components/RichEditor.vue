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

    <!-- Editor Content Container (Simulate Paper Sheet) -->
    <div class="flex-1 overflow-auto bg-gray-200 p-4 sm:p-8 flex justify-center items-start">
      <div 
        class="paper-sheet shrink-0 shadow-md border border-gray-200 box-border bg-white rounded-sm transition-all duration-300 flex flex-col"
        :style="{ 
          width: paperDimensions.width,
          minWidth: paperDimensions.width,
          maxWidth: paperDimensions.width,
          height: paperDimensions.height,
          minHeight: paperDimensions.height,
          maxHeight: paperDimensions.height,
          padding: '20mm'
        }"
      >
        <!-- Paper Running Section Header -->
        <div v-if="sectionTitle || pageTitle" class="border-b border-gray-200 pb-2 mb-4 flex justify-between items-center text-xs font-bold text-[#003366] uppercase tracking-wider select-none shrink-0">
          <div class="flex items-center gap-1.5 min-w-0">
            <span class="bg-blue-100 text-[#003366] px-2 py-0.5 rounded font-extrabold text-[11px] truncate">
              {{ sectionTitle || pageTitle || 'Seção' }}
            </span>
            <span v-if="subSectionTitle" class="text-blue-700 font-bold truncate">
              &rsaquo; {{ subSectionTitle }}
            </span>
            <span v-if="pageTitle && pageTitle !== sectionTitle" class="text-gray-500 font-normal truncate">
              &rsaquo; {{ pageTitle }}
            </span>
          </div>
          <span class="text-gray-400 text-[10px] font-mono shrink-0 ml-2">Página {{ pageIndex + 1 }} de {{ totalPages }}</span>
        </div>

        <!-- Editor Content -->
        <editor-content v-if="editor" :editor="editor" class="w-full outline-none text-gray-800 flex-1" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { useEditor, EditorContent } from '@tiptap/vue-3'
import StarterKit from '@tiptap/starter-kit'
import Image from '@tiptap/extension-image'
import { watch, onBeforeUnmount, computed, ref, nextTick } from 'vue'

const props = defineProps({
  modelValue: {
    type: String,
    default: '',
  },
  paperSize: {
    type: String,
    default: 'a4',
  },
	customPaperDimensions: {
	  type: Object,
	  default: null,
	},
  sectionTitle: {
    type: String,
    default: '',
  },
  subSectionTitle: {
    type: String,
    default: '',
  },
  pageTitle: {
    type: String,
    default: '',
  },
  pageIndex: {
    type: Number,
    default: 0,
  },
  totalPages: {
    type: Number,
    default: 1,
  }
})

const emit = defineEmits(['update:modelValue', 'overflow', 'merge-previous'])

const paperSizesMap = {
  a4: { width: '210mm', height: '297mm' },
  a5: { width: '148mm', height: '210mm' },
  letter: { width: '215.9mm', height: '279.4mm' },
  legal: { width: '215.9mm', height: '355.6mm' }
}

const paperDimensions = computed(() => {
	if (props.customPaperDimensions?.width && props.customPaperDimensions?.height) return props.customPaperDimensions
	return paperSizesMap[props.paperSize] || paperSizesMap['a4']
})

const isSplitting = ref(false)

const checkPageOverflow = () => {
  if (isSplitting.value || !editor.value) return
  const editorEl = document.querySelector('.ProseMirror')
  if (!editorEl) return

  // Medir dinamicamente 100mm em pixels para considerar a resolução do monitor
  const tempEl = document.createElement('div')
  tempEl.style.height = '100mm'
  tempEl.style.position = 'absolute'
  tempEl.style.visibility = 'hidden'
  document.body.appendChild(tempEl)
  const mmToPx = tempEl.getBoundingClientRect().height / 100
  document.body.removeChild(tempEl)

  if (mmToPx === 0) return

  // Use the persisted custom dimensions too; otherwise page splitting would
  // still behave as A4 after opening a template-derived document.
  const totalHeightMm = parseFloat(paperDimensions.value.height)
  
  // Altura útil do papel descontando margem superior (20mm), margem inferior (20mm) e cabeçalho (~15mm)
  const marginOffsetMm = 55 // 40mm padding + 15mm header/spacing
  const availableContentHeightPx = Math.max(100, (totalHeightMm - marginOffsetMm) * mmToPx)

  const children = Array.from(editorEl.children)
  if (children.length <= 1) return

  const editorRect = editorEl.getBoundingClientRect()
  const editorTop = editorRect.top

  let splitIndex = -1
  for (let i = 0; i < children.length; i++) {
    const child = children[i]
    if (!(child instanceof HTMLElement)) continue

    const childRect = child.getBoundingClientRect()
    const childBottom = childRect.bottom - editorTop

    if (childBottom > availableContentHeightPx) {
      splitIndex = i
      break
    }
  }

  // Se houver estouro a partir de algum elemento após o primeiro
  if (splitIndex > 0) {
    isSplitting.value = true

    const keepChildren = children.slice(0, splitIndex)
    const overflowChildren = children.slice(splitIndex)

    const keepHtml = keepChildren.map(el => el.outerHTML).join('')
    const overflowHtml = overflowChildren.map(el => el.outerHTML).join('')

    emit('overflow', {
      keepHtml,
      overflowHtml
    })

    setTimeout(() => {
      isSplitting.value = false
    }, 400)
  }
}

const editor = useEditor({
  extensions: [
    StarterKit,
    Image.configure({
      inline: true,
      allowBase64: true,
    })
  ],
  content: props.modelValue,
  editorProps: {
    handleKeyDown: (view, event) => {
      if (event.key === 'Backspace') {
        const { selection } = view.state
        if (selection.empty && selection.from === 1) {
          emit('merge-previous')
          return true
        }
      }
      return false
    }
  },
  onUpdate: () => {
    emit('update:modelValue', editor.value.getHTML())
    nextTick(checkPageOverflow)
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
  padding: 0 !important;
  color: #1f2937 !important;
  font-family: ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif !important;
  font-size: 1.05rem !important;
  line-height: 1.75 !important;
  word-wrap: break-word !important;
  overflow-wrap: break-word !important;
  box-sizing: border-box !important;
}

.ProseMirror p {
  margin-top: 0.5em !important;
  margin-bottom: 0.8em !important;
}
.ProseMirror h1 {
  font-size: 2em !important;
  font-weight: 800 !important;
  color: #003366 !important;
  margin-top: 0.8em !important;
  margin-bottom: 0.4em !important;
  line-height: 1.2 !important;
}
.ProseMirror h2 {
  font-size: 1.5em !important;
  font-weight: 700 !important;
  color: #003366 !important;
  margin-top: 1em !important;
  margin-bottom: 0.5em !important;
  line-height: 1.3 !important;
}
.ProseMirror h3 {
  font-size: 1.25em !important;
  font-weight: 600 !important;
  color: #003366 !important;
  margin-top: 1em !important;
  margin-bottom: 0.5em !important;
}
.ProseMirror ul {
  list-style-type: disc !important;
  padding-left: 1.5em !important;
  margin-top: 0.5em !important;
  margin-bottom: 0.8em !important;
}
.ProseMirror ol {
  list-style-type: decimal !important;
  padding-left: 1.5em !important;
  margin-top: 0.5em !important;
  margin-bottom: 0.8em !important;
}
.ProseMirror li {
  margin-bottom: 0.25em !important;
}
.ProseMirror strong {
  font-weight: 700 !important;
  color: #111827 !important;
}
.ProseMirror em {
  font-style: italic !important;
}
.ProseMirror blockquote {
  border-left: 4px solid #003366 !important;
  padding-left: 1rem !important;
  margin-top: 1rem !important;
  margin-bottom: 1rem !important;
  font-style: italic !important;
  color: #4b5563 !important;
  background-color: #f8fafc !important;
  padding-top: 0.5rem !important;
  padding-bottom: 0.5rem !important;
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

.paper-sheet {
  background-color: #ffffff;
}
</style>

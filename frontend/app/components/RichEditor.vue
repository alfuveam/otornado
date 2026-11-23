<template>
  <div class="rich-editor flex flex-col h-full min-h-0 bg-white">
    <input ref="imagePicker" class="hidden" type="file" accept="image/*" multiple @change="pickImages" />
    <!-- Toolbar (Light/NOAA Theme) -->
    <div v-if="editor" class="editor-toolbar shrink-0 flex flex-wrap items-center gap-1 bg-gray-50 p-2 border-b border-gray-200 text-gray-700 shadow-sm">
      <div role="group" :aria-label="$t('richEditor.fontFormatting')" class="font-toolbar-group">
        <label class="font-size-control">
          <span class="text-xs font-medium text-gray-500">{{ $t('richEditor.size') }}</span>
          <select :aria-label="$t('richEditor.fontSize')" :value="selectedFontSize" class="font-size-select" @change="changeFontSize($event.target.value)">
            <option value="">{{ $t('richEditor.default') }}</option>
            <option v-if="selectedFontSize && !fontSizes.includes(selectedFontSize)" :value="selectedFontSize">{{ selectedFontSize }}</option>
            <option v-for="size in fontSizes" :key="size" :value="size">{{ size }}</option>
          </select>
        </label>
        <div class="h-5 w-px bg-gray-200" aria-hidden="true"></div>
        <label class="font-color-control" :title="$t('richEditor.fontColor')">
          <span class="text-xs font-medium text-gray-500">{{ $t('richEditor.color') }}</span>
          <span class="font-color-swatch" :style="{ backgroundColor: selectedFontColor }" aria-hidden="true"></span>
          <input type="color" :aria-label="$t('richEditor.fontColor')" :value="selectedFontColor" @input="editor.chain().focus().setColor($event.target.value).run()" />
        </label>
        <button type="button" :title="$t('richEditor.resetColor')" :aria-label="$t('richEditor.resetColor')" class="font-color-reset" @click="editor.chain().focus().unsetColor().run()">
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M3 10a9 9 0 111.8 7.4M3 4v6h6" /></svg>
        </button>
      </div>
      <button @click="editor.chain().focus().toggleBold().run()" :class="{ 'bg-[#003366] text-white font-bold': editor.isActive('bold') }" class="px-2 py-1.5 rounded-sm hover:bg-gray-200 transition-colors border border-transparent text-sm">B</button>
      <button @click="editor.chain().focus().toggleItalic().run()" :class="{ 'bg-[#003366] text-white font-bold': editor.isActive('italic') }" class="px-2 py-1.5 rounded-sm hover:bg-gray-200 transition-colors italic border border-transparent text-sm">I</button>
      <div class="extra-editor-tools" :class="{ 'tools-open': moreToolsOpen }">
      <button @click="editor.chain().focus().toggleStrike().run()" :class="{ 'bg-[#003366] text-white font-bold': editor.isActive('strike') }" class="px-2 py-1.5 rounded-sm hover:bg-gray-200 transition-colors line-through border border-transparent text-sm">S</button>
      <div class="h-5 w-px bg-gray-300 mx-1"></div>
      <button type="button" :title="$t('richEditor.h1')" :aria-label="$t('richEditor.h1')" @click="editor.chain().focus().toggleHeading({ level: 1 }).run()" :class="{ 'bg-[#003366] text-white': editor.isActive('heading', { level: 1 }) }" class="px-2 py-1.5 rounded-sm hover:bg-gray-200 transition-colors font-bold border border-transparent text-sm">H1</button>
      <button type="button" :title="$t('richEditor.h2')" :aria-label="$t('richEditor.h2')" @click="editor.chain().focus().toggleHeading({ level: 2 }).run()" :class="{ 'bg-[#003366] text-white': editor.isActive('heading', { level: 2 }) }" class="px-2 py-1.5 rounded-sm hover:bg-gray-200 transition-colors font-bold border border-transparent text-sm">H2</button>
      <div class="h-5 w-px bg-gray-300 mx-1"></div>
      <button @click="editor.chain().focus().toggleBulletList().run()" :class="{ 'bg-[#003366] text-white': editor.isActive('bulletList') }" class="px-2 py-1.5 rounded-sm hover:bg-gray-200 transition-colors border border-transparent text-sm flex items-center gap-1">
        • {{ $t('richEditor.list') }}
      </button>
      <button @click="editor.chain().focus().toggleOrderedList().run()" :class="{ 'bg-[#003366] text-white': editor.isActive('orderedList') }" class="px-2 py-1.5 rounded-sm hover:bg-gray-200 transition-colors border border-transparent text-sm flex items-center gap-1">
        1. {{ $t('richEditor.list') }}
      </button>
      <div class="h-5 w-px bg-gray-300 mx-1"></div>
      </div>
      <button @click="addImage" class="px-2 py-1.5 rounded-sm hover:bg-gray-200 transition-colors border border-transparent flex items-center gap-1 text-sm font-medium">
        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z"></path></svg>
        {{ $t('richEditor.image') }}
      </button>
      <button type="button" class="md:hidden px-2 text-sm" :aria-expanded="moreToolsOpen" @click="moreToolsOpen = !moreToolsOpen">{{ moreToolsOpen ? $t('richEditor.less') : $t('richEditor.more') }}</button>
      <span class="hidden md:inline ml-2 text-xs text-gray-500">{{ $t('richEditor.imageHint') }}</span>
    </div>
    <div v-if="editor?.isActive('image')" class="flex flex-wrap items-center gap-2 border-b border-gray-200 bg-blue-50 px-3 py-2 text-sm text-gray-700">
      <label class="flex items-center gap-2">
        {{ $t('richEditor.imageWidth') }}
        <input
          type="number"
          min="24"
          :max="imageMaxWidth"
          :value="selectedImageWidth"
          step="1"
          class="w-20 rounded border border-gray-300 bg-white px-2 py-1"
          @change="resizeImage($event.target.value)"
          @keydown.enter.prevent="$event.target.blur()"
        />
        px
      </label>
      <button v-for="percent in [25, 50, 75, 100]" :key="percent" type="button" class="rounded border border-blue-200 bg-white px-2 py-1 hover:bg-blue-100" @click="resizeImage(imageMaxWidth * percent / 100)">{{ percent }}%</button>
      <span class="text-xs text-gray-500">{{ $t('richEditor.imageRatio') }}</span>
    </div>
    <p v-if="imageError" role="alert" class="px-4 py-2 text-sm text-red-700 bg-red-50">{{ imageError }}</p>

    <!-- Editor Content Container (Simulate Paper Sheet) -->
    <div class="editor-scroll min-h-0 flex-1 overflow-auto bg-gray-200 p-4 sm:p-8 flex justify-center items-start">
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
              {{ sectionTitle || pageTitle || $t('report.section') }}
            </span>
            <span v-if="subSectionTitle" class="text-blue-700 font-bold truncate">
              &rsaquo; {{ subSectionTitle }}
            </span>
            <span v-if="pageTitle && pageTitle !== sectionTitle" class="text-gray-500 font-normal truncate">
              &rsaquo; {{ pageTitle }}
            </span>
          </div>
          <span class="text-gray-400 text-[10px] font-mono shrink-0 ml-2">{{ $t('report.pageOf', { n: pageIndex + 1, total: totalPages }) }}</span>
        </div>

        <!-- Editor Content -->
        <editor-content v-if="editor" :editor="editor" class="w-full outline-none text-gray-800 flex-1" @load.capture="checkPageOverflow" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { useEditor, EditorContent } from '@tiptap/vue-3'
import StarterKit from '@tiptap/starter-kit'
import Image from '@tiptap/extension-image'
import { TextStyle, Color, FontSize } from '@tiptap/extension-text-style'
import { DOMSerializer } from '@tiptap/pm/model'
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
const { t } = useI18n()

// Synchronize the resize view after toolbar changes and undo/redo too.
const ResizableImage = Image.extend({
  addNodeView() {
    const createView = this.parent?.()
    if (!createView) return null
    return (props) => {
      const view = createView(props)
      const update = view.update.bind(view)
      view.update = (node, ...args) => {
        if (!update(node, ...args)) return false
        const image = view.dom.querySelector('img')
        // O node view do TipTap aceita qualquer imagem sem trocar o src; ao
        // mudar de página (setContent) ele reaproveita o <img> anterior e a
        // foto da página nova aparece igual à da antiga.
        for (const attr of ['src', 'alt', 'title']) {
          const value = node.attrs[attr]
          if (value == null) image.removeAttribute(attr)
          else if (image.getAttribute(attr) !== value) image.setAttribute(attr, value)
        }
        image.style.width = node.attrs.width ? `${node.attrs.width}px` : ''
        image.style.height = 'auto'
        return true
      }
      return view
    }
  },
})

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
const imageError = ref('')
let contentVersion = 0

const getImageFiles = (transfer) => Array.from(transfer?.files || [])
  .filter(file => file.type.startsWith('image/'))

const insertImageFiles = async (files, range) => {
  const targetEditor = editor.value
  const version = contentVersion
  const pageIndex = props.pageIndex
  imageError.value = ''

  // Keep the insertion point attached to the document while files are read.
  const mapRange = ({ transaction }) => {
    range = {
      from: transaction.mapping.map(range.from),
      to: transaction.mapping.map(range.to),
    }
  }
  targetEditor.on('transaction', mapRange)

  try {
    const images = await Promise.all(files.map(file => new Promise((resolve, reject) => {
      const reader = new FileReader()
      reader.onload = () => resolve({ type: 'image', attrs: { src: reader.result, alt: file.name } })
      reader.onerror = () => reject(reader.error)
      reader.onabort = () => reject(new Error('Leitura cancelada'))
      reader.readAsDataURL(file)
    })))

    if (targetEditor.isDestroyed || version !== contentVersion || pageIndex !== props.pageIndex) return
    targetEditor.chain().focus().insertContentAt(range, images).run()
  } catch {
    if (!targetEditor.isDestroyed && version === contentVersion && pageIndex === props.pageIndex) {
      imageError.value = t('richEditor.imageError')
    }
  } finally {
    targetEditor.off('transaction', mapRange)
  }
}

const checkPageOverflow = () => {
  if (isSplitting.value || !editor.value) return
  let editorEl = editor.value.view.dom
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

  // Measure at the paper width even when mobile editing reflows the text.
  let measurementClone = null
  if (window.matchMedia('(max-width: 767px)').matches) {
    measurementClone = editorEl.cloneNode(true)
    measurementClone.removeAttribute('contenteditable')
    measurementClone.setAttribute('aria-hidden', 'true')
    Object.assign(measurementClone.style, {
      position: 'absolute', left: '-100000px', top: '0', visibility: 'hidden',
      width: `${Math.max(1, parseFloat(paperDimensions.value.width) - 40) * mmToPx}px`,
      minHeight: '0', height: 'auto', pointerEvents: 'none',
    })
    document.body.appendChild(measurementClone)
    editorEl = measurementClone
  }
  const children = Array.from(editorEl.children)
  if (children.length <= 1) { measurementClone?.remove(); return }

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

  measurementClone?.remove()

  // Se houver estouro a partir de algum elemento após o primeiro
  if (splitIndex > 0) {
    isSplitting.value = true

    // Serialize document nodes, never the resize handles or view wrappers.
    const doc = editor.value.state.doc
    let splitPosition = 0
    for (let i = 0; i < splitIndex; i++) splitPosition += doc.child(i).nodeSize
    const serializer = DOMSerializer.fromSchema(editor.value.schema)
    const serialize = (fragment) => {
      const container = document.createElement('div')
      container.appendChild(serializer.serializeFragment(fragment))
      return container.innerHTML
    }
    const keepHtml = serialize(doc.content.cut(0, splitPosition))
    const overflowHtml = serialize(doc.content.cut(splitPosition))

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
    TextStyle,
    Color,
    FontSize,
    ResizableImage.configure({
      inline: true,
      allowBase64: true,
      resize: {
        enabled: true,
        directions: ['top', 'bottom', 'left', 'right', 'top-left', 'top-right', 'bottom-left', 'bottom-right'],
        minWidth: 24,
        minHeight: 24,
        alwaysPreserveAspectRatio: true,
      },
    })
  ],
  content: props.modelValue,
  editorProps: {
    handlePaste: (view, event) => {
      const files = getImageFiles(event.clipboardData)
      if (!files.length) return false
      event.preventDefault()
      const { from, to } = view.state.selection
      void insertImageFiles(files, { from, to })
      return true
    },
    handleDrop: (view, event, _slice, moved) => {
      if (moved) return false
      const files = getImageFiles(event.dataTransfer)
      if (!files.length) return false
      event.preventDefault()
      const position = view.posAtCoords({ left: event.clientX, top: event.clientY })?.pos
        ?? view.state.selection.from
      void insertImageFiles(files, { from: position, to: position })
      return true
    },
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

const fontSizes = [8, 9, 10, 11, 12, 14, 16, 18, 20, 24, 28, 32, 36, 48, 72].map(size => `${size}pt`)
const selectedFontSize = computed(() => editor.value?.getAttributes('textStyle').fontSize || '')
const selectedFontColor = computed(() => {
  const color = editor.value?.getAttributes('textStyle').color || '#1f2937'
  // Native color inputs require hex, while pasted HTML may contain rgb().
  const rgb = color.match(/^rgb\(\s*(\d+)[, ]+\s*(\d+)[, ]+\s*(\d+)\s*\)$/)
  return rgb ? `#${rgb.slice(1).map(value => Number(value).toString(16).padStart(2, '0')).join('')}` : color
})
const changeFontSize = (size) => {
  const chain = editor.value.chain().focus()
  if (size) chain.setFontSize(size).run()
  else chain.unsetFontSize().run()
}

const imageMaxWidth = computed(() => Math.max(24, editor.value?.view.dom.clientWidth || 640))

const selectedImageWidth = computed(() => {
  if (!editor.value?.isActive('image')) return ''
  const { selection } = editor.value.state
  const node = editor.value.view.nodeDOM(selection.from)
  const image = node?.querySelector?.('img') || node
  const width = Number(editor.value.getAttributes('image').width) || image?.getBoundingClientRect?.().width || imageMaxWidth.value
  return Math.round(Math.min(width, imageMaxWidth.value))
})

const resizeImage = (value) => {
  if (!editor.value?.isActive('image')) return
  const width = Number(value)
  if (!Number.isFinite(width) || width <= 0) return
  editor.value.chain().focus().updateAttributes('image', {
    width: Math.round(Math.min(imageMaxWidth.value, Math.max(24, width))),
    height: null,
  }).run()
}

watch(() => props.modelValue, (value) => {
  if (!editor.value) return
  const isSame = editor.value.getHTML() === value
  if (isSame) return
  contentVersion++
  imageError.value = ''
  editor.value.commands.setContent(value, { emitUpdate: false })
})

watch(() => props.pageIndex, () => {
  contentVersion++
  imageError.value = ''
})

onBeforeUnmount(() => {
  if (editor.value) {
    editor.value.destroy()
  }
})

const moreToolsOpen = ref(false)
const imagePicker = ref(null)
const pickImages = async (event) => {
  const files = getImageFiles(event.target)
  if (files.length && editor.value) {
    const { from, to } = editor.value.state.selection
    await insertImageFiles(files, { from, to })
  }
  event.target.value = ''
}
const addImage = () => {
  if (window.matchMedia('(max-width: 767px)').matches) {
    imagePicker.value?.click()
    return
  }
  const url = window.prompt('URL ou Base64 da Imagem:')
  if (url) {
    editor.value.chain().focus().setImage({ src: url }).run()
  }
}
// Use document positions rather than heading text: duplicate titles remain distinct.
const focusHeading = (headingIndex) => {
  const targetEditor = editor.value
  if (!targetEditor || targetEditor.isDestroyed) return
  let index = 0
  let position = null
  targetEditor.state.doc.descendants((node, pos) => {
    if (node.type.name !== 'heading' || ![1, 2].includes(node.attrs.level)) return
    if (index++ === headingIndex) position = pos
  })
  if (position === null) return
  targetEditor.chain().focus().setTextSelection(position + 1).scrollIntoView().run()
  targetEditor.view.nodeDOM(position)?.scrollIntoView({ block: 'nearest' })
}

defineExpose({ focusHeading })

</script>

<style>
.font-toolbar-group { display: flex; align-items: center; gap: 8px; padding: 0 4px 0 10px; margin-right: 6px; border: 1px solid #d1d5db; border-radius: 6px; background: white; min-height: 36px; }
.font-size-control { display: flex; align-items: center; gap: 6px; }
.font-size-select { width: 84px; min-height: 34px; border: 0; background: transparent; font-size: 13px; color: #1f2937; cursor: pointer; }
.font-color-control { position: relative; display: flex; align-items: center; gap: 6px; min-height: 34px; padding: 0 4px; cursor: pointer; }
.font-color-swatch { width: 18px; height: 18px; border: 1px solid #d1d5db; border-radius: 4px; }
.font-color-control input { position: absolute; inset: 0; width: 100%; height: 100%; opacity: 0; cursor: pointer; }
.font-color-control:focus-within { outline: 2px solid #003366; outline-offset: 2px; border-radius: 3px; }
.font-color-reset { display: flex; align-items: center; justify-content: center; width: 30px; min-height: 30px; border-radius: 4px; color: #6b7280; }
.font-color-reset:hover { background: #f3f4f6; color: #003366; }
.extra-editor-tools { display: contents; }
@media (max-width: 767px) {
  .rich-editor .extra-editor-tools { display: none; }
  .rich-editor .extra-editor-tools.tools-open { display: flex; flex-wrap: wrap; gap: 4px; width: 100%; order: 2; }
  .rich-editor .editor-toolbar { flex-wrap: wrap; overflow-x: auto; padding: 4px; }
  .rich-editor .editor-toolbar > * { flex-shrink: 0; }
  .rich-editor .font-toolbar-group { order: 1; width: 100%; margin: 2px 0 0; justify-content: space-between; }
  .rich-editor .font-size-select { min-height: 44px; font-size: 16px; }
  .rich-editor .font-color-control { min-height: 44px; }
  .rich-editor .editor-toolbar button { min-width: 44px; min-height: 44px; }
  .rich-editor .editor-scroll { padding: 8px; }
  .rich-editor .paper-sheet { width: 100% !important; min-width: 0 !important; max-width: 100% !important; height: auto !important; min-height: 100% !important; max-height: none !important; padding: 16px !important; transition: none; }
  .rich-editor .ProseMirror { font-size: 16px; overflow-wrap: anywhere; }
}

/* TipTap ProseMirror default styles overrides */
.ProseMirror {
  min-height: 100%;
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

.ProseMirror img.ProseMirror-selectednode {
  outline: 2px solid #2563eb;
  outline-offset: 2px;
}

.ProseMirror [data-resize-container] {
  display: block !important;
  width: fit-content;
  max-width: 100%;
}

.ProseMirror [data-resize-wrapper] {
  max-width: 100%;
}

.ProseMirror [data-resize-container] img {
  height: auto !important;
}

.ProseMirror [data-resize-handle] {
  z-index: 2;
  background: #2563eb;
  opacity: 0;
  touch-action: none;
}

.ProseMirror [data-resize-container]:hover [data-resize-handle],
.ProseMirror [data-resize-container].ProseMirror-selectednode [data-resize-handle],
.ProseMirror [data-resize-state="true"] [data-resize-handle] {
  opacity: 1;
}

.ProseMirror [data-resize-handle="top"],
.ProseMirror [data-resize-handle="bottom"] {
  height: 6px;
  cursor: ns-resize;
}

.ProseMirror [data-resize-handle="left"],
.ProseMirror [data-resize-handle="right"] {
  width: 6px;
  cursor: ew-resize;
}

.ProseMirror [data-resize-handle*="-"] {
  width: 12px;
  height: 12px;
  border: 2px solid white;
  border-radius: 2px;
  z-index: 3;
}

.ProseMirror [data-resize-handle="top-left"],
.ProseMirror [data-resize-handle="bottom-right"] {
  cursor: nwse-resize;
}

.ProseMirror [data-resize-handle="top-right"],
.ProseMirror [data-resize-handle="bottom-left"] {
  cursor: nesw-resize;
}

@media (hover: none) {
  .ProseMirror [data-resize-handle] { opacity: 1; }
}

.paper-sheet {
  background-color: #ffffff;
}
</style>

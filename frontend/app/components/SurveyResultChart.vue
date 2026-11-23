<script setup>
const props = defineProps({ title: { type: String, required: true }, subtitle: { type: String, default: '' }, rows: { type: Array, default: () => [] }, note: { type: String, default: '' }, source: { type: String, default: '' }, filename: { type: String, default: 'grafico' }, percent: Boolean })
const { t, locale } = useI18n()
const svg = ref(null), exporting = ref(false), error = ref('')
function wrap(text, width) {
 const lines = []; let line = ''
 for (const word of String(text).split(/\s+/)) {
  if (!word) continue
  if (line && line.length + word.length + 1 > width) { lines.push(line); line = '' }
  if (word.length > width) { if (line) { lines.push(line); line = '' }; for (let i = 0; i < word.length; i += width) lines.push(word.slice(i, i + width)) }
  else line += (line ? ' ' : '') + word
 }
 if (line) lines.push(line)
 return lines.length ? lines : ['']
}
const titleLines = computed(() => wrap(props.title, 78))
const subtitleLines = computed(() => wrap(props.subtitle, 120))
const top = computed(() => 50 + titleLines.value.length * 29 + subtitleLines.value.length * 21 + 35)
const chartRows = computed(() => {
 let y = top.value
 return props.rows.map(row => { const lines = wrap(row.label, 35), height = Math.max(56, lines.length * 22 + 16); const item = { ...row, lines, y, height }; y += height; return item })
})
const bottom = computed(() => top.value + chartRows.value.reduce((sum, row) => sum + row.height, 0))
const notes = computed(() => [...wrap(props.note, 132), ...wrap(props.source, 132)])
const height = computed(() => bottom.value + 70 + notes.value.length * 20)
const maximum = computed(() => props.percent ? 100 : Math.max(1, ...props.rows.map(row => row.count)))
const formatted = value => Number(value).toLocaleString(locale.value, { maximumFractionDigits: 1 })
const barWidth = row => Math.max(0, (props.percent ? row.percent : row.count) / maximum.value * 590)
function download(blob, extension) {
 const url = URL.createObjectURL(blob), link = document.createElement('a')
 link.href = url; link.download = `${props.filename}.${extension}`; link.click()
 setTimeout(() => URL.revokeObjectURL(url), 1000)
}
async function exportImage(format) {
 exporting.value = true; error.value = ''
 let url
 try {
  const standalone = svg.value.cloneNode(true)
  standalone.setAttribute('style', 'font-family:Arial,Helvetica,sans-serif')
  const markup = new XMLSerializer().serializeToString(standalone)
  const blob = new Blob([markup], { type: 'image/svg+xml;charset=utf-8' })
  if (format === 'svg') { download(blob, 'svg'); return }
  url = URL.createObjectURL(blob)
  const image = new Image()
  await new Promise((resolve, reject) => { image.onload = resolve; image.onerror = reject; image.src = url })
  const scale = Math.min(3, 16000 / height.value, Math.sqrt(24000000 / (1200 * height.value)))
  const canvas = document.createElement('canvas'); canvas.width = Math.round(1200 * scale); canvas.height = Math.round(height.value * scale)
  const context = canvas.getContext('2d'); if (!context) throw new Error('Canvas indisponível')
  context.fillStyle = '#ffffff'; context.fillRect(0, 0, canvas.width, canvas.height)
  context.drawImage(image, 0, 0, canvas.width, canvas.height)
  const png = await new Promise(resolve => canvas.toBlob(resolve, 'image/png'))
  if (!png) throw new Error('Falha ao gerar imagem')
  download(png, 'png')
 } catch { error.value = t('chart.exportError') }
 finally { if (url) URL.revokeObjectURL(url); exporting.value = false }
}
</script>

<template>
 <article class="rounded-xl border bg-white p-4 sm:p-6 space-y-4">
  <div class="flex flex-wrap items-center justify-between gap-3"><h2 class="font-semibold text-[#003366]">{{ title }}</h2><div class="flex gap-3 text-sm"><button type="button" :disabled="exporting" class="bg-[#003366] text-white rounded px-3 py-2 disabled:opacity-50" @click="exportImage('png')">{{ $t('chart.downloadPng') }}</button><button type="button" :disabled="exporting" class="border rounded px-3 py-2 disabled:opacity-50" @click="exportImage('svg')">{{ $t('chart.downloadSvg') }}</button></div></div>
  <p v-if="error" role="alert" class="text-red-700">{{ error }}</p>
  <div class="overflow-x-auto">
   <svg ref="svg" xmlns="http://www.w3.org/2000/svg" :width="1200" :height="height" :viewBox="`0 0 1200 ${height}`" role="img" :aria-label="`${title}. ${note}`" style="width:100%;min-width:640px;height:auto;font-family:Arial,Helvetica,sans-serif">
    <title>{{ title }}</title><desc>{{ subtitle }}. {{ note }}</desc>
    <rect width="1200" :height="height" fill="#ffffff" />
    <text v-for="(line, i) in titleLines" :key="`title${i}`" x="40" :y="48 + i * 29" font-size="24" font-weight="700" fill="#12304a">{{ line }}</text>
    <text v-for="(line, i) in subtitleLines" :key="`subtitle${i}`" x="40" :y="58 + titleLines.length * 29 + i * 21" font-size="16" fill="#425466">{{ line }}</text>
    <text x="430" :y="top - 12" font-size="14" fill="#425466">{{ percent ? $t('chart.axisPercent') : $t('chart.axisCount') }}</text>
    <template v-for="tick in [0, 0.25, 0.5, 0.75, 1]" :key="tick">
     <line :x1="430 + tick * 590" :x2="430 + tick * 590" :y1="top" :y2="bottom" stroke="#dce4eb" />
     <text :x="430 + tick * 590" :y="bottom + 23" text-anchor="middle" font-size="13" fill="#425466">{{ formatted(tick * maximum) }}{{ percent ? '%' : '' }}</text>
    </template>
    <g v-for="(row, index) in chartRows" :key="index">
     <text v-for="(line, i) in row.lines" :key="i" x="40" :y="row.y + 25 + i * 22" font-size="17" fill="#182b3a">{{ line }}</text>
     <rect x="430" :y="row.y + 10" :width="barWidth(row)" height="28" rx="3" fill="#24618c" />
     <text x="1155" :y="row.y + 30" text-anchor="end" font-size="16" font-weight="700" fill="#182b3a">{{ row.count }}{{ percent ? ` (${formatted(row.percent)}%)` : '' }}</text>
    </g>
    <text v-for="(line, i) in notes" :key="`note${i}`" x="40" :y="bottom + 62 + i * 20" font-size="14" fill="#425466">{{ line }}</text>
   </svg>
  </div>
  <details class="text-sm"><summary class="cursor-pointer text-blue-700">{{ $t('chart.viewTable') }}</summary><table class="w-full mt-3 text-left"><caption class="sr-only">{{ title }}</caption><thead><tr class="border-b"><th scope="col" class="py-2">{{ $t('chart.category') }}</th><th scope="col">{{ $t('chart.count') }}</th><th v-if="percent" scope="col">{{ $t('chart.percent') }}</th></tr></thead><tbody><tr v-for="(row, i) in rows" :key="i" class="border-b"><th scope="row" class="py-2 font-normal">{{ row.label }}</th><td>{{ row.count }}</td><td v-if="percent">{{ formatted(row.percent) }}%</td></tr></tbody></table></details>
 </article>
</template>

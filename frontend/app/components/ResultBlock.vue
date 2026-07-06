<template>
  <div class="space-y-6">
    <!-- Título -->
    <div class="flex flex-col gap-1.5">
      <label class="text-xs font-bold text-[#003366] uppercase tracking-wide">Título Oficial</label>
      <div class="flex gap-2">
        <input readonly :value="title" placeholder="Aguardando geração..." class="flex-1 bg-white p-2.5 rounded-sm border border-gray-300 text-gray-800 outline-none shadow-sm focus:border-[#003366] focus:ring-1 focus:ring-[#003366]" />
        <button @click="copyText(title)" class="bg-[#003366] hover:bg-[#002244] text-white px-4 rounded-sm font-semibold transition-colors shadow-sm text-sm">Copiar</button>
      </div>
    </div>
    
    <!-- Descrição -->
    <div class="flex flex-col gap-1.5">
      <label class="text-xs font-bold text-[#003366] uppercase tracking-wide">Síntese Meteorológica</label>
      <div class="flex gap-2">
        <textarea readonly :value="description" placeholder="Aguardando geração..." class="flex-1 bg-white p-2.5 rounded-sm border border-gray-300 text-gray-800 outline-none resize-none h-32 shadow-sm focus:border-[#003366] focus:ring-1 focus:ring-[#003366] leading-relaxed"></textarea>
        <button @click="copyText(description)" class="bg-[#003366] hover:bg-[#002244] text-white px-4 rounded-sm font-semibold transition-colors shadow-sm text-sm">Copiar</button>
      </div>
    </div>

    <!-- Publicação -->
    <div class="flex flex-col gap-1.5">
      <label class="text-xs font-bold text-[#003366] uppercase tracking-wide">Aviso ao Público (Press Release)</label>
      <div class="flex gap-2">
        <textarea readonly :value="publishText" placeholder="Aguardando geração..." class="flex-1 bg-white p-2.5 rounded-sm border border-gray-300 text-gray-800 outline-none resize-none h-48 shadow-sm focus:border-[#003366] focus:ring-1 focus:ring-[#003366] leading-relaxed font-serif"></textarea>
        <button @click="copyText(publishText)" class="bg-[#003366] hover:bg-[#002244] text-white px-4 rounded-sm font-semibold transition-colors shadow-sm text-sm">Copiar</button>
      </div>
    </div>
  </div>
</template>

<script setup>
defineProps({
  title: String,
  description: String,
  publishText: String
})

const copyText = (text) => {
  if (!text) return
  navigator.clipboard.writeText(text)
  alert('Texto copiado para a área de transferência!')
}
</script>

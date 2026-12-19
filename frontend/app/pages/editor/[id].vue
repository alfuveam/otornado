<template>
  <div :style="{ '--editor-viewport-height': viewportHeight }" class="editor-page h-screen flex flex-col bg-gray-100 overflow-hidden">
    <!-- Header -->
    <header class="bg-[#003366] text-white px-4 py-3 flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4 shrink-0">
      <div class="flex items-center gap-2 sm:gap-4 flex-wrap w-full sm:w-auto">
        <NuxtLink to="/dashboard" class="text-gray-300 hover:text-white flex items-center gap-1 font-bold text-sm shrink-0">
          &larr; {{ $t('editor.back') }}
        </NuxtLink>
        <div class="h-6 w-px bg-blue-800 hidden sm:block"></div>
        <input 
          v-model="report.title" 
          :placeholder="sourceTemplate ? $t('editor.templateName') : $t('editor.reportTitle')" 
          class="bg-transparent border-none text-base sm:text-lg font-bold placeholder-gray-400 focus:outline-none focus:ring-1 focus:ring-blue-500 px-2 w-full sm:w-80 md:w-96"
        />
        <!-- Versão do documento em edição: cada idioma tem título e páginas próprios -->
        <label class="doc-language flex items-center gap-1 shrink-0" :title="$t('docLanguage.hint')">
          <svg class="w-4 h-4 text-blue-200" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="9" stroke-width="2"/><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 12h18M12 3c2.5 2.6 3.8 5.6 3.8 9s-1.3 6.4-3.8 9M12 3c-2.5 2.6-3.8 5.6-3.8 9s1.3 6.4 3.8 9"/></svg>
          <select :value="editingLanguage" @change="switchLanguage($event)" :aria-label="$t('docLanguage.label')" class="bg-blue-900/60 hover:bg-blue-900 border border-blue-700 text-white text-xs font-bold rounded px-2 py-1 focus:outline-none focus:ring-1 focus:ring-blue-400 cursor-pointer">
            <option v-for="lang in DOCUMENT_LANGUAGES" :key="lang.code" :value="lang.code" class="text-gray-900 bg-white">{{ $t(`docLanguage.names.${lang.key}`) }}{{ hasVersion(lang.code) ? '' : ` (${$t('docLanguage.newVersion')})` }}</option>
          </select>
        </label>
        <div class="flex items-center gap-2 mt-2 sm:mt-0 w-full sm:w-auto justify-end">
          <span v-if="saving" class="text-xs text-blue-300 animate-pulse">{{ $t('editor.saving') }}</span>
          <span v-else class="text-xs text-blue-300">{{ $t('editor.saved') }}</span>
        </div>
      </div>
      <button class="mobile-actions-toggle md:hidden" type="button" :aria-expanded="mobileActionsOpen" aria-controls="editor-actions" @click="mobileActionsOpen = !mobileActionsOpen">{{ mobileActionsOpen ? $t('editor.closeActions') : $t('editor.actions') }}</button>
      <div id="editor-actions" :class="{ 'mobile-actions-open': mobileActionsOpen }" class="editor-actions flex items-center gap-2 sm:gap-3 w-full sm:w-auto justify-end">
        <button @click="isSkillsModalOpen = true" class="bg-indigo-600 hover:bg-indigo-700 text-white px-3 py-2 rounded text-xs sm:text-sm font-bold uppercase transition-colors shadow-sm flex items-center gap-1.5 w-full sm:w-auto justify-center" :title="$t('editor.manageSkills')">
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z"></path></svg>
          {{ sourceTemplate ? $t('editor.detailsSkills') : $t('editor.aiSkills') }} ({{ availableSkills.length }})
        </button>
		<template v-if="sourceTemplate">
		  <button @click="isHistoryOpen = true" class="bg-white/10 hover:bg-white/20 px-3 py-2 rounded text-xs sm:text-sm font-bold uppercase w-full sm:w-auto justify-center" :title="$t('editor.historyHint')">
		    {{ $t('dashboard.history') }}
		  </button>
		  <button @click="publishTemplateVersion" :disabled="creatingTemplate" class="bg-violet-600 hover:bg-violet-700 disabled:opacity-50 px-3 sm:px-4 py-2 rounded text-xs sm:text-sm font-bold uppercase w-full sm:w-auto justify-center">
		    {{ creatingTemplate ? $t('editor.publishing') : $t('editor.publishVersion', { version: sourceTemplate.version + 1 }) }}
		  </button>
		</template>
		<button v-else @click="createTemplate" :disabled="creatingTemplate || !report.id" class="bg-violet-600 hover:bg-violet-700 disabled:opacity-50 px-3 sm:px-4 py-2 rounded text-xs sm:text-sm font-bold uppercase w-full sm:w-auto justify-center">
		  {{ creatingTemplate ? $t('editor.publishing') : $t('editor.publishAsTemplate') }}
		</button>
        <button @click="generatePDF" :disabled="compiling" class="bg-green-600 hover:bg-green-700 text-white px-3 sm:px-4 py-2 rounded text-xs sm:text-sm font-bold uppercase transition-colors shadow-sm flex items-center gap-2 w-full sm:w-auto justify-center">
          <svg v-if="compiling" class="animate-spin h-4 w-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path></svg>
          <svg v-else class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"></path>
          </svg>
          <span class="hidden sm:inline">{{ compiling ? $t('editor.compiling') : $t('editor.compilePdf') }}</span>
          <span class="sm:hidden">PDF</span>
        </button>
        <button @click="forceSave" class="bg-blue-600 hover:bg-blue-700 px-3 sm:px-4 py-2 rounded text-xs sm:text-sm font-bold uppercase w-full sm:w-auto justify-center">
          {{ $t('editor.saveFinal') }}
        </button>
      </div>
    </header>

    <div v-if="sourceTemplate" class="bg-violet-50 border-b border-violet-200 text-violet-900 px-4 py-1.5 text-xs shrink-0">
      <i18n-t keypath="editor.editingTemplate" scope="global">
        <template #title><strong>“{{ sourceTemplate.title }}”</strong></template>
        <template #version><strong>v{{ sourceTemplate.version }}</strong></template>
      </i18n-t>
      {{ $t('editor.editingTemplateNote') }}
    </div>

    <div v-if="pending" class="flex-1 flex items-center justify-center">
      <div class="animate-spin h-8 w-8 border-4 border-[#003366] border-t-transparent rounded-full"></div>
    </div>

    <!-- Main Workspace -->
    <ResizableWorkspace v-else v-model:mobile-panel="mobilePanel">
      <template #structure>
            <!-- Left Sidebar (Pages Tree View: Seções, Sub-seções & Páginas) -->
      <aside class="w-full h-full bg-white border-b md:border-b-0 border-gray-200 flex flex-col min-h-0">
        <div class="p-3 border-b border-gray-200 bg-gray-50 flex justify-between items-center shrink-0">
          <div class="flex items-center gap-2">
            <svg class="w-4 h-4 text-[#003366]" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h7"></path></svg>
            <h3 class="font-bold text-gray-700 text-xs uppercase tracking-wider">{{ $t('editor.structure') }}</h3>
          </div>
          <button @click="addMainSection" class="bg-[#003366] hover:bg-blue-900 text-white px-2 py-1 rounded text-xs font-bold transition-colors shadow-sm flex items-center gap-1" :title="$t('editor.newSection')">
            <span>+ {{ $t('editor.section') }}</span>
          </button>
        </div>

        <!-- Filter / Search Pages -->
        <div class="p-2 border-b border-gray-100 bg-white shrink-0">
          <div class="relative">
            <input 
              v-model="pageSearchQuery" 
              type="text" 
              :placeholder="$t('editor.searchSections')" 
              class="w-full text-xs bg-gray-50 border border-gray-200 rounded pl-7 pr-2 py-1 text-gray-700 focus:outline-none focus:bg-white focus:ring-1 focus:ring-blue-500"
            />
            <svg class="w-3.5 h-3.5 text-gray-400 absolute left-2 top-1.5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"></path></svg>
          </div>
        </div>

        <!-- Tree View Scroll Container -->
        <div 
          @dragover.prevent="onDragOver($event, { type: 'bottom' })"
          @drop.prevent="onDrop($event, { type: 'bottom' })"
          class="flex-1 overflow-y-auto p-3 space-y-3 select-none"
        >
          <div 
            v-for="(sec, sIdx) in sectionTree" 
            :key="sIdx"
            class="tree-node relative"
          >
            <!-- Level 1: Main Section Node -->
            <div 
              draggable="true"
              @dragstart="onDragStart($event, { type: 'section', sectionIndex: sIdx })"
              @dragover.prevent="onDragOver($event, { type: 'section', sectionIndex: sIdx })"
              @drop.prevent="onDrop($event, { type: 'section', sectionIndex: sIdx })"
              @dragend="onDragEnd"
              class="flex items-center justify-between p-1.5 rounded bg-gray-100/90 border border-gray-200 hover:bg-gray-200/80 cursor-grab active:cursor-grabbing font-bold text-xs text-[#003366] group transition-all"
              :class="{
                'opacity-40': isDraggingThis('section', sIdx),
                'border-t-2 border-t-blue-600 bg-blue-50': isDropTargetThis('section', sIdx) === 'before',
                'border-b-2 border-b-blue-600 bg-blue-50': isDropTargetThis('section', sIdx) === 'after',
                'border-2 border-dashed border-blue-600 bg-blue-100/80 shadow-md': isDropTargetThis('section', sIdx) === 'inside'
              }"
            >
              <div class="flex items-center gap-2 min-w-0 flex-1">
                <!-- Drag Grip Icon -->
                <span class="text-gray-400 cursor-grab active:cursor-grabbing font-mono text-[10px] hover:text-gray-700 shrink-0">::</span>

                <!-- Circular Green (+) / (-) Button -->
                <button 
                  @click.stop="toggleExpand(`sec-${sIdx}`)" 
                  class="w-4 h-4 rounded-full bg-[#659e6c] hover:bg-[#528558] text-white flex items-center justify-center font-bold text-[12px] leading-none shrink-0 shadow-sm transition-colors"
                >
                  {{ expandedNodes[`sec-${sIdx}`] !== false ? '-' : '+' }}
                </button>

                <!-- Section Title Input -->
                <input 
                  v-model="sec.title" 
                  @change="updateMainSectionTitle(sec, sec.title)"
                  @mousedown.stop
                  @dragstart.stop
                  class="bg-transparent border-none text-xs font-bold text-[#003366] focus:outline-none focus:bg-white focus:ring-1 focus:ring-blue-400 px-1 rounded truncate w-full"
                  @click.stop
                />
              </div>

              <!-- Buttons: + Sub-seção | + Página -->
              <div class="flex items-center gap-1 shrink-0">
                <button 
                  @click.stop="addSubSectionToSection(sec)" 
                  class="px-1.5 py-0.5 text-[10px] bg-blue-100 hover:bg-blue-200 text-[#003366] rounded font-bold transition-colors"
                  :title="$t('editor.addSubsection')"
                >
                  + {{ $t('editor.sub') }}
                </button>
                <button 
                  @click.stop="addPageToSection(sec)" 
                  class="px-1.5 py-0.5 text-[10px] bg-emerald-100 hover:bg-emerald-200 text-emerald-800 rounded font-bold transition-colors"
                  :title="$t('editor.addPage')"
                >
                  + {{ $t('editor.pageShort') }}
                </button>
              </div>
            </div>

            <!-- Children of Main Section (Sub-sections and Direct Pages) -->
            <div 
              v-if="expandedNodes[`sec-${sIdx}`] !== false"
              class="tree-children ml-[7px] pl-4 border-l border-gray-300 my-1 space-y-2 relative"
            >
              <HeadingOutline :headings="sec.headings" @select="selectHeading" />
              <!-- Filhos na ordem do documento: sub-seções e páginas soltas intercaladas -->
              <template v-for="{ key, subSec, subIdx, page } in sec.items" :key="key">
              <!-- Level 2: Sub-sections -->
              <div 
                v-if="subSec"
                class="tree-sub-node relative"
              >
                <!-- Horizontal connector from main section -->
                <span class="absolute -left-4 top-3.5 w-3.5 h-px bg-gray-300"></span>

                <div 
                  draggable="true"
                  @dragstart.stop="onDragStart($event, { type: 'subsection', sectionIndex: sIdx, subIndex: subIdx })"
                  @dragover.prevent.stop="onDragOver($event, { type: 'subsection', sectionIndex: sIdx, subIndex: subIdx })"
                  @drop.prevent.stop="onDrop($event, { type: 'subsection', sectionIndex: sIdx, subIndex: subIdx })"
                  @dragend="onDragEnd"
                  class="flex items-center justify-between p-1 rounded bg-gray-50 border border-gray-200 hover:bg-gray-100 cursor-grab active:cursor-grabbing font-semibold text-xs text-gray-800 group transition-all"
                  :class="{
                    'opacity-40': isDraggingThis('subsection', sIdx, subIdx),
                    'border-t-2 border-t-blue-600 bg-blue-50': isDropTargetThis('subsection', sIdx, subIdx) === 'before',
                    'border-b-2 border-b-blue-600 bg-blue-50': isDropTargetThis('subsection', sIdx, subIdx) === 'after',
                    'border-2 border-dashed border-blue-600 bg-blue-100/80 shadow-md': isDropTargetThis('subsection', sIdx, subIdx) === 'inside'
                  }"
                >
                  <div class="flex items-center gap-1.5 min-w-0 flex-1">
                    <span class="text-gray-400 font-mono text-[9px] hover:text-gray-700 shrink-0">::</span>

                    <button 
                      @click.stop="toggleExpand(`sub-${sIdx}-${subIdx}`)" 
                      class="w-3.5 h-3.5 rounded-full bg-[#659e6c] hover:bg-[#528558] text-white flex items-center justify-center font-bold text-[10px] leading-none shrink-0 shadow-sm"
                    >
                      {{ expandedNodes[`sub-${sIdx}-${subIdx}`] !== false ? '-' : '+' }}
                    </button>
                    
                    <input 
                      v-model="subSec.title" 
                      @change="updateSubSectionTitle(subSec, subSec.title)"
                      @mousedown.stop
                      @dragstart.stop
                      class="bg-transparent border-none text-xs font-semibold text-gray-800 focus:outline-none focus:bg-white focus:ring-1 focus:ring-blue-400 px-1 rounded truncate w-full"
                      @click.stop
                    />
                  </div>

                  <button 
                    @click.stop="addPageToSubSection(sec, subSec)" 
                    class="px-1.5 py-0.5 text-[9px] bg-emerald-100 hover:bg-emerald-200 text-emerald-800 rounded font-bold transition-colors shrink-0"
                    :title="$t('editor.addPageToSub')"
                  >
                    + {{ $t('editor.pageShort') }}
                  </button>
                </div>

                <!-- Level 3: Pages under Sub-section -->
                <div 
                  v-if="expandedNodes[`sub-${sIdx}-${subIdx}`] !== false"
                  class="tree-sub-children ml-[7px] pl-4 border-l border-gray-300 my-1 space-y-1 relative"
                >
                  <HeadingOutline :headings="subSec.headings" @select="selectHeading" />
                  <div 
                    v-for="page in subSec.pages" 
                    :key="page.originalIndex"
                    draggable="true"
                    @dragstart.stop="onDragStart($event, { type: 'page', pageIndex: page.originalIndex })"
                    @dragover.prevent.stop="onDragOver($event, { type: 'page', pageIndex: page.originalIndex })"
                    @drop.prevent.stop="onDrop($event, { type: 'page', pageIndex: page.originalIndex })"
                    @dragend="onDragEnd"
                    @click="selectPage(page.originalIndex)"
                    class="tree-child-item relative flex items-center justify-between py-1 px-1.5 rounded cursor-grab active:cursor-grabbing transition-all text-xs group"
                    :class="[
                      selectedPageIndex === page.originalIndex ? 'bg-blue-50 border border-blue-200 text-[#003366] font-bold shadow-sm' : 'hover:bg-gray-100 text-gray-700',
                      isDraggingThis('page', null, null, page.originalIndex) ? 'opacity-40' : '',
                      isDropTargetThis('page', null, null, page.originalIndex) === 'before' ? 'border-t-2 border-t-blue-600 bg-blue-100/70 font-bold' : '',
                      isDropTargetThis('page', null, null, page.originalIndex) === 'after' ? 'border-b-2 border-b-blue-600 bg-blue-100/70 font-bold' : ''
                    ]"
                  >
                    <span class="absolute -left-4 top-1/2 w-3.5 h-px bg-gray-300"></span>
                    <span class="w-3.5 h-3.5 rounded-full bg-[#659e6c] text-white flex items-center justify-center font-bold text-[9px] shrink-0">+</span>
                    
                    <div class="flex items-center gap-1.5 min-w-0 flex-1 ml-1">
                      <input
                    v-model="report.pages[page.originalIndex].title"
                    :placeholder="$t('common.pageN', { n: page.originalIndex + 1 })"
                    :aria-label="$t('editor.pageTitle')"
                    @mousedown.stop
                    @dragstart.stop
                    class="bg-transparent border-none text-xs focus:outline-none focus:bg-white focus:ring-1 focus:ring-blue-400 px-1 rounded truncate w-full"
                  />
                    </div>

                    <div class="flex items-center gap-0.5 page-actions opacity-100 md:opacity-0 md:group-hover:opacity-100 md:focus-within:opacity-100 transition-opacity shrink-0 text-xs">
                      <button :aria-label="$t('editor.moveUp')" @click.stop="movePageUp(page.originalIndex)" :disabled="page.originalIndex === 0" class="p-0.5 text-gray-400 hover:text-blue-600 disabled:opacity-20">▲</button>
                      <button :aria-label="$t('editor.moveDown')" @click.stop="movePageDown(page.originalIndex)" :disabled="page.originalIndex === report.pages.length - 1" class="p-0.5 text-gray-400 hover:text-blue-600 disabled:opacity-20">▼</button>
                      <button :aria-label="$t('editor.deletePage')" @click.stop="removePage(page.originalIndex)" class="p-0.5 text-red-400 hover:text-red-600 font-bold">&times;</button>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Pages directly under Main Section -->
              <div 
                v-else
                draggable="true"
                @dragstart.stop="onDragStart($event, { type: 'page', pageIndex: page.originalIndex })"
                @dragover.prevent.stop="onDragOver($event, { type: 'page', pageIndex: page.originalIndex })"
                @drop.prevent.stop="onDrop($event, { type: 'page', pageIndex: page.originalIndex })"
                @dragend="onDragEnd"
                @click="selectPage(page.originalIndex)"
                class="tree-child-item relative flex items-center justify-between py-1 px-1.5 rounded cursor-grab active:cursor-grabbing transition-all text-xs group"
                :class="[
                  selectedPageIndex === page.originalIndex ? 'bg-blue-50 border border-blue-200 text-[#003366] font-bold shadow-sm' : 'hover:bg-gray-100 text-gray-700',
                  isDraggingThis('page', null, null, page.originalIndex) ? 'opacity-40' : '',
                  isDropTargetThis('page', null, null, page.originalIndex) === 'before' ? 'border-t-2 border-t-blue-600 bg-blue-100/70 font-bold' : '',
                  isDropTargetThis('page', null, null, page.originalIndex) === 'after' ? 'border-b-2 border-b-blue-600 bg-blue-100/70 font-bold' : ''
                ]"
              >
                <span class="absolute -left-4 top-1/2 w-3.5 h-px bg-gray-300"></span>
                <span class="w-3.5 h-3.5 rounded-full bg-[#659e6c] text-white flex items-center justify-center font-bold text-[9px] shrink-0">+</span>
                
                <div class="flex items-center gap-1.5 min-w-0 flex-1 ml-1">
                  <input
                    v-model="report.pages[page.originalIndex].title"
                    :placeholder="$t('common.pageN', { n: page.originalIndex + 1 })"
                    :aria-label="$t('editor.pageTitle')"
                    @mousedown.stop
                    @dragstart.stop
                    class="bg-transparent border-none text-xs focus:outline-none focus:bg-white focus:ring-1 focus:ring-blue-400 px-1 rounded truncate w-full"
                  />
                </div>

                <div class="flex items-center gap-0.5 page-actions opacity-100 md:opacity-0 md:group-hover:opacity-100 md:focus-within:opacity-100 transition-opacity shrink-0 text-xs">
                  <button :aria-label="$t('editor.moveUp')" @click.stop="movePageUp(page.originalIndex)" :disabled="page.originalIndex === 0" class="p-0.5 text-gray-400 hover:text-blue-600 disabled:opacity-20">▲</button>
                  <button :aria-label="$t('editor.moveDown')" @click.stop="movePageDown(page.originalIndex)" :disabled="page.originalIndex === report.pages.length - 1" class="p-0.5 text-gray-400 hover:text-blue-600 disabled:opacity-20">▼</button>
                  <button :aria-label="$t('editor.deletePage')" @click.stop="removePage(page.originalIndex)" class="p-0.5 text-red-400 hover:text-red-600 font-bold">&times;</button>
                </div>
              </div>
              </template>
            </div>
          </div>

          <!-- Bottom Drop Zone Indicator -->
          <div 
            v-if="dropTarget && dropTarget.type === 'bottom'"
            class="h-10 border-2 border-dashed border-blue-600 bg-blue-100/80 rounded flex items-center justify-center text-xs font-bold text-blue-700 animate-pulse my-2"
          >
            {{ $t('editor.moveToEnd') }}
          </div>
        </div>
      </aside>
      </template>
      <template #editor>
      <!-- Middle (Editor) -->
      <main :lang="editingLanguage" class="flex-1 flex flex-col min-w-0 border-b md:border-b-0 border-gray-200 bg-white shadow-inner relative min-h-0">
        <div v-if="report.pages.length === 0" class="flex-1 flex items-center justify-center text-gray-400">
          {{ $t('editor.createPageHint') }}
        </div>
        <div v-else class="flex-1 flex flex-col h-full overflow-hidden">
          <div class="bg-gray-50 px-4 py-2 border-b border-gray-200 flex justify-between items-center shrink-0">
            <h2 class="text-sm font-bold text-gray-600 uppercase">
              <span v-if="report.pages[selectedPageIndex].sectionTitle" class="text-[#003366] font-extrabold mr-1">
                {{ report.pages[selectedPageIndex].sectionTitle }}
                <span v-if="report.pages[selectedPageIndex].subSectionTitle" class="text-blue-700 font-bold ml-1">
                  &rsaquo; {{ report.pages[selectedPageIndex].subSectionTitle }}
                </span>
                &rsaquo;
              </span>
              <input
                v-model="report.pages[selectedPageIndex].title"
                :placeholder="$t('common.untitled')"
                :aria-label="$t('editor.pageTitle')"
                class="bg-transparent border-none uppercase font-bold text-gray-600 focus:outline-none focus:bg-white focus:ring-1 focus:ring-blue-400 px-1 rounded min-w-0"
              />
            </h2>
            <button @click="generateIA" :disabled="loadingIA" class="bg-[#B30000] hover:bg-red-800 text-white px-3 py-1.5 rounded-sm text-xs font-bold disabled:opacity-50 transition-colors shadow flex items-center gap-2 uppercase">
              <svg v-if="loadingIA" class="animate-spin h-3 w-3" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path></svg>
              {{ loadingIA ? $t('editor.processingAi') : $t('editor.generateAi') }}
            </button>
          </div>
          <RichEditor 
            ref="richEditor"
            v-model="report.pages[selectedPageIndex].content" 
            :paper-size="selectedPaperSize" 
			:custom-paper-dimensions="currentPaperDimensions"
            :section-title="report.pages[selectedPageIndex].sectionTitle"
            :sub-section-title="report.pages[selectedPageIndex].subSectionTitle"
            :page-title="report.pages[selectedPageIndex].title"
            :page-index="selectedPageIndex"
            :total-pages="report.pages.length"
            @overflow="handlePageOverflow"
            @merge-previous="handleMergePrevious"
            class="flex-1 h-full" 
          />

          <!-- Bottom Quick Navigation Bar -->
          <div class="bg-gray-50 border-t border-gray-200 px-4 py-2 flex items-center justify-between text-xs text-gray-600 shrink-0">
            <button 
              @click="selectPage(selectedPageIndex - 1)" 
              :disabled="selectedPageIndex <= 0"
              class="px-2.5 py-1 rounded bg-white border border-gray-300 hover:bg-blue-50 text-gray-700 disabled:opacity-30 font-semibold flex items-center gap-1 transition-colors shadow-sm"
            >
              &larr; {{ $t('survey.previous') }}
            </button>

            <div class="flex items-center gap-2 font-bold text-gray-700">
              <span>{{ $t('report.pageOf', { n: selectedPageIndex + 1, total: report.pages.length }) }}</span>
            </div>

            <button 
              @click="selectPage(selectedPageIndex + 1)" 
              :disabled="selectedPageIndex >= report.pages.length - 1"
              class="px-2.5 py-1 rounded bg-white border border-gray-300 hover:bg-blue-50 text-gray-700 disabled:opacity-30 font-semibold flex items-center gap-1 transition-colors shadow-sm"
            >
              {{ $t('editor.next') }} &rarr;
            </button>
          </div>
        </div>
      </main>
      </template>
      <template #preview>
      <!-- Right (Preview Panel - HTML & PDF) -->
      <aside class="w-full h-full min-w-0 bg-gray-50 flex flex-col min-h-0">
        <div class="p-3 border-b border-gray-200 bg-gray-100 flex flex-col items-stretch shrink-0 gap-2">
          <div class="flex items-center gap-1 bg-gray-200 p-0.5 rounded text-xs font-bold uppercase">
            <button 
              @click="previewMode = 'html'" 
              :class="['px-3 py-1 rounded transition-colors', previewMode === 'html' ? 'bg-[#003366] text-white shadow-sm' : 'text-gray-600 hover:text-gray-900']"
            >
              🌐 {{ $t('editor.htmlLive') }}
            </button>
            <button 
              @click="previewMode = 'pdf'" 
              :class="['px-3 py-1 rounded transition-colors', previewMode === 'pdf' ? 'bg-[#003366] text-white shadow-sm' : 'text-gray-600 hover:text-gray-900']"
            >
              📄 PDF
            </button>
          </div>
          
          <div class="flex items-center gap-2 flex-wrap">
            <select v-model="report.documentType" :title="$t('editor.docType')" class="text-xs border-gray-300 rounded text-gray-700 px-2 py-1 bg-white">
			  <option value="boletim">{{ $t('editor.typeBulletin') }}</option><option value="relatorio">{{ $t('editor.typeReport') }}</option><option value="alerta">{{ $t('editor.typeAlert') }}</option>
			</select>
            <select v-model="selectedPaperSize" @change="applyPaperPreset" :title="$t('editor.paperFormat')" class="text-xs border-gray-300 rounded text-gray-700 px-2 py-1 bg-white focus:outline-none focus:ring-1 focus:ring-blue-500">
              <option value="a4">A4 — 210 × 297 mm</option>
              <option value="a5">A5 — 148 × 210 mm</option>
              <option value="letter">{{ $t('editor.paperLetter') }}</option>
              <option value="legal">{{ $t('editor.paperLegal') }}</option>
			  <option value="custom">{{ $t('editor.paperCustom') }}</option>
            </select>
			<label class="flex items-center gap-1 text-xs text-gray-600">{{ $t('editor.width') }}
			  <input v-model.number="report.paperWidthMm" @input="selectedPaperSize = 'custom'" type="number" min="50" max="1000" step="0.1" :title="$t('editor.widthMm')" class="w-20 text-xs border-gray-300 rounded px-2 py-1 bg-white" /> mm
			</label>
			<label class="flex items-center gap-1 text-xs text-gray-600">{{ $t('editor.height') }}
			  <input v-model.number="report.paperHeightMm" @input="selectedPaperSize = 'custom'" type="number" min="50" max="1000" step="0.1" :title="$t('editor.heightMm')" class="w-20 text-xs border-gray-300 rounded px-2 py-1 bg-white" /> mm
			</label>

            <div class="flex items-center gap-2">
              <input type="checkbox" id="isPublic" v-model="report.isPublic" class="w-4 h-4 text-[#003366] rounded border-gray-300">
              <label for="isPublic" class="text-xs font-bold text-gray-700 uppercase">{{ $t('dashboard.colPublic') }}</label>
            </div>
          </div>
        </div>
        
        <label v-if="previewMode === 'html'" class="mobile-preview-zoom md:hidden">
          {{ $t('editor.zoom') }}
          <select v-model="mobilePreviewZoom" :aria-label="$t('editor.zoom')">
            <option value="fit">{{ $t('editor.zoomFit') }}</option><option value="0.75">75%</option><option value="1">100%</option><option value="1.5">150%</option>
          </select>
        </label>
        <!-- Live HTML Preview Mode -->
        <div v-if="previewMode === 'html'" ref="previewContainer" :lang="editingLanguage" class="preview-scroll flex-1 min-h-0 p-4 overflow-auto bg-gray-200/80 space-y-6 flex flex-col items-center">
          <div class="text-xs font-semibold text-gray-500 uppercase tracking-wider flex justify-between items-center px-1 w-full max-w-[210mm] shrink-0">
            <span>{{ $t('editor.nativePreview') }}</span>
            <span class="text-emerald-600 flex items-center gap-1 font-bold">
              <span class="w-2 h-2 rounded-full bg-emerald-500 animate-pulse"></span>
              {{ $t('editor.realtime') }}
            </span>
          </div>

          <div 
            v-for="(page, idx) in report.pages" 
            :key="idx"
            class="paper-sheet-preview bg-white rounded-sm shadow-md border border-gray-200 relative flex flex-col box-border shrink-0 transition-all"
            :style="{ 
              width: currentPaperDimensions.width,
              minWidth: currentPaperDimensions.width,
              maxWidth: currentPaperDimensions.width,
              height: currentPaperDimensions.height,
              minHeight: currentPaperDimensions.height,
              maxHeight: currentPaperDimensions.height,
              padding: '20mm',
              zoom: previewScale
            }"
          >
            <!-- Running Section Header (Identical to Editor) -->
            <div class="border-b border-gray-200 pb-2 mb-4 flex justify-between items-center text-xs font-bold text-[#003366] uppercase tracking-wider select-none shrink-0">
              <div class="flex items-center gap-1.5 min-w-0">
                <span class="bg-blue-100 text-[#003366] px-2 py-0.5 rounded font-extrabold text-[11px] truncate">
                  {{ page.sectionTitle || page.title || $t('report.section') }}
                </span>
                <span v-if="page.subSectionTitle" class="text-blue-700 font-bold truncate">
                  &rsaquo; {{ page.subSectionTitle }}
                </span>
                <span v-if="page.title && page.title !== page.sectionTitle" class="text-gray-500 font-normal truncate">
                  &rsaquo; {{ page.title }}
                </span>
              </div>
              <span class="text-gray-400 text-[10px] font-mono shrink-0 ml-2">{{ $t('report.pageOf', { n: idx + 1, total: report.pages.length }) }}</span>
            </div>

            <!-- Page Content (Rich HTML) -->
            <div class="report-html-content flex-1 overflow-hidden" v-html="sanitizeHtml(page.content)"></div>
          </div>
        </div>

        <!-- PDF Mode -->
        <div v-else class="flex-1 p-4 overflow-hidden flex flex-col relative">
          <!-- O PDF Blob Viewer -->
          <iframe 
            v-if="pdfDataUrl && !isNative" 
            :src="pdfDataUrl" 
            class="w-full h-full border border-gray-300 shadow-lg rounded bg-white"
            :title="$t('editor.pdfPreview')"
          ></iframe>
          <!-- No app o WebView não exibe PDF: abre pelo menu de compartilhar -->
          <div v-else-if="pdfDataUrl && isNative" class="flex-1 flex flex-col items-center justify-center text-gray-500 bg-white border border-gray-300 rounded m-4 p-6 text-center">
            <p class="font-medium text-sm">{{ $t('editor.pdfCompiled') }}</p>
            <button @click="openPdfNative" :disabled="sharingPdf" class="mt-3 bg-[#003366] text-white px-4 py-2 rounded text-xs font-bold uppercase shadow hover:bg-blue-900 transition-colors disabled:opacity-50">
              {{ sharingPdf ? $t('dashboard.opening') : $t('editor.sharePdf') }}
            </button>
            <button @click="generatePDF" class="mt-2 text-xs text-[#003366] hover:underline">{{ $t('editor.compileAgain') }}</button>
          </div>
          <div v-else class="flex-1 flex flex-col items-center justify-center text-gray-400 bg-white border border-dashed border-gray-300 rounded m-4">
            <svg class="w-16 h-16 mb-4 text-gray-300" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"></path></svg>
            <p class="font-medium text-sm">{{ $t('editor.noPdf') }}</p>
            <button @click="generatePDF" class="mt-3 bg-[#003366] text-white px-4 py-2 rounded text-xs font-bold uppercase shadow hover:bg-blue-900 transition-colors">
              {{ $t('editor.compileNow') }}
            </button>
          </div>
        </div>
      </aside>
      </template>
    </ResizableWorkspace>

    <ClientOnly>
      <AiSelectionHelper :skills="availableSkills" :language="editingLanguage" />
    </ClientOnly>

    <TemplateHistoryModal
      :isOpen="isHistoryOpen"
      :templateId="sourceTemplate?.id"
      :templateTitle="sourceTemplate?.title"
      @close="isHistoryOpen = false"
      @restored="onTemplateRestored"
    />

    <!-- Modal de Gerenciamento de Skills do Boletim -->
    <div v-if="isSkillsModalOpen" class="fixed inset-0 z-50 flex items-center justify-center bg-black bg-opacity-50">
      <div class="bg-white rounded-lg shadow-xl w-full max-w-lg mx-4 flex flex-col max-h-[90vh]">
        <div class="flex justify-between items-center p-4 border-b">
          <div class="flex items-center gap-2">
            <svg class="w-5 h-5 text-violet-700" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z"></path></svg>
            <h3 class="text-lg font-bold text-[#003366]">{{ sourceTemplate ? $t('editor.skillsTitleTemplate') : $t('editor.skillsTitle') }}</h3>
          </div>
          <button @click="isSkillsModalOpen = false" class="text-gray-500 hover:text-gray-700" :aria-label="$t('common.close')">
            <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"></path></svg>
          </button>
        </div>
        
        <div class="p-4 flex-1 overflow-y-auto space-y-4">
          <template v-if="sourceTemplate">
            <label class="block text-xs font-bold text-[#003366] uppercase tracking-wider">{{ $t('editor.templateName') }}
              <input v-model="report.title" class="mt-1 w-full border border-gray-300 rounded px-2 py-1.5 text-sm font-normal normal-case tracking-normal text-gray-900 bg-white" />
            </label>
            <label class="block text-xs font-bold text-[#003366] uppercase tracking-wider">{{ $t('editor.description') }}
              <textarea v-model="report.description" rows="3" class="mt-1 w-full border border-gray-300 rounded px-2 py-1.5 text-sm font-normal normal-case tracking-normal text-gray-900 bg-white" :placeholder="$t('editor.descriptionPlaceholder')"></textarea>
            </label>
          </template>
          <p v-else class="text-xs text-gray-600">
            {{ $t('editor.skillsIntro') }}
          </p>
          
          <!-- Skills herdadas do Modelo (somente leitura) -->
          <div v-if="report.template && report.template.skills && report.template.skills.length > 0" class="space-y-2">
            <h4 class="text-xs font-bold text-violet-900 uppercase tracking-wider">{{ $t('editor.inheritedSkills', { title: report.template.title }) }}</h4>
            <div v-for="(sk, sIdx) in report.template.skills" :key="`tpl-${sIdx}`" class="bg-gray-50 border border-gray-200 rounded p-2.5 text-xs space-y-1">
              <div class="flex justify-between items-center">
                <span class="font-bold text-gray-800">⚡ {{ sk.name || `Skill #${sIdx + 1}` }}</span>
                <span class="px-1.5 py-0.5 bg-violet-100 text-violet-800 rounded text-[10px] font-bold">{{ $t('editor.fromTemplate') }}</span>
              </div>
              <p class="text-gray-600 italic whitespace-pre-line text-[11px]">{{ sk.promptText }}</p>
            </div>
          </div>

          <!-- Skills Adicionais do Boletim (editáveis) -->
          <div class="space-y-2">
            <h4 class="text-xs font-bold text-[#003366] uppercase tracking-wider">{{ sourceTemplate ? $t('editor.templateSkills') : $t('editor.extraSkills') }}</h4>
            <div v-if="!report.customSkills || report.customSkills.length === 0" class="text-center py-4 bg-gray-50 border border-dashed border-gray-300 rounded text-xs text-gray-500">
              {{ sourceTemplate ? $t('editor.noTemplateSkills') : $t('editor.noExtraSkills') }}
            </div>
            
            <div v-for="(sk, sIdx) in (report.customSkills || [])" :key="`custom-${sIdx}`" class="bg-violet-50/60 border border-violet-200 rounded p-3 text-xs space-y-1.5">
              <div class="flex justify-between items-center gap-2">
                <input v-model="sk.name" class="flex-1 font-bold border border-gray-300 rounded px-2 py-1 text-xs text-violet-950 bg-white" :placeholder="$t('editor.skillName')" />
                <button @click="removeReportSkill(sIdx)" class="text-red-600 hover:text-red-800 text-xs font-bold px-1.5 py-0.5 bg-white border border-gray-200 rounded">{{ $t('adminSurvey.remove') }}</button>
              </div>
              <textarea v-model="sk.promptText" rows="3" class="w-full border border-gray-300 rounded px-2 py-1 text-xs bg-white text-gray-800" :placeholder="$t('editor.skillPrompt')"></textarea>
            </div>
            
            <button @click="addReportSkill" class="w-full py-2 bg-violet-100 hover:bg-violet-200 text-violet-800 rounded font-bold text-xs border border-violet-300 border-dashed flex items-center justify-center gap-1">
              + {{ sourceTemplate ? $t('editor.newTemplateSkill') : $t('editor.addExtraSkill') }}
            </button>
          </div>
        </div>

        <div class="p-4 border-t bg-gray-50 flex justify-end gap-2 rounded-b-lg">
          <button @click="saveSkillsAndClose" class="px-4 py-2 bg-[#003366] text-white rounded font-bold text-sm hover:bg-blue-900">
            {{ $t('editor.saveChanges') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, watch, onMounted, onBeforeUnmount, computed, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { watchDebounced, useElementSize, useMediaQuery } from '@vueuse/core'
import RichEditor from '~/components/RichEditor.vue'
import HeadingOutline from '~/components/HeadingOutline.vue'
import { getDocumentOutline } from '~/utils/documentOutline'
import ResizableWorkspace from '~/components/ResizableWorkspace.vue'
import TemplateHistoryModal from '~/components/TemplateHistoryModal.vue'
import { DOCUMENT_LANGUAGES, documentLanguageInfo, normalizeDocumentLanguage } from '~/utils/documentLanguages'

const { t, locale, availableLocales, loadLocaleMessages } = useI18n()
// Títulos-padrão gerados pelo editor ficam no idioma de quem criou; para
// reconhecê-los depois, compara com a tradução de todos os idiomas.
const inAllLocales = (key) => availableLocales.map(l => t(key, {}, { locale: l }))
const untitledTitles = computed(() => inAllLocales('home.untitled'))
const continuationRe = computed(() => new RegExp(`\\s*\\((?:${inAllLocales('editor.continuation').join('|')})\\)$`, 'i'))
const genericPageRe = computed(() => new RegExp(`^(?:${inAllLocales('editor.pageWord').join('|')})\\s+\\d+`, 'i'))

definePageMeta({
  middleware: [
    function () {
      const { isAuthenticated } = useAuth()
      if (!isAuthenticated.value) return navigateTo('/')
    }
  ],
  layout: false // Hide default navbar/footer for Overleaf style
})

const route = useRoute()
const router = useRouter()
const config = useRuntimeConfig()
const { token } = useAuth()
const apiBase = config.public.apiBaseUrl

const reportId = route.params.id
const isNew = reportId === 'new'

const pending = ref(false)
const saving = ref(false)
const compiling = ref(false)
const pdfDataUrl = ref(null)
const { isNative, sharePdf } = useNativeApp()
const lastPdfBlob = ref(null)
const sharingPdf = ref(false)
const previewMode = ref('html')
const creatingTemplate = ref(false)
// Preenchido quando este documento é o rascunho de edição de um modelo.
const sourceTemplate = ref(null)
const isHistoryOpen = ref(false)

const viewportHeight = ref('100dvh')
const updateViewportHeight = () => {
  viewportHeight.value = `${window.visualViewport?.height || window.innerHeight}px`
}
onMounted(() => {
  updateViewportHeight()
  window.visualViewport?.addEventListener('resize', updateViewportHeight)
  window.addEventListener('resize', updateViewportHeight)
})
onBeforeUnmount(() => {
  window.visualViewport?.removeEventListener('resize', updateViewportHeight)
  window.removeEventListener('resize', updateViewportHeight)
})
const mobilePanel = ref(1)
const mobileActionsOpen = ref(false)
const mobilePreviewZoom = ref('fit')
const previewContainer = ref(null)
const { width: previewWidth } = useElementSize(previewContainer)
const isMobileEditor = useMediaQuery('(max-width: 767px)')
const previewScale = computed(() => {
  if (!isMobileEditor.value) return 1
  if (mobilePreviewZoom.value !== 'fit') return Number(mobilePreviewZoom.value)
  const paperPixels = (Number(report.value.paperWidthMm) || 210) * 96 / 25.4
  return Math.min(1, Math.max(0.05, previewWidth.value / paperPixels))
})
const selectedPageIndex = ref(0)
const loadingIA = ref(false)
const selectedPaperSize = ref('a4')

const paperSizesMap = {
	  a4: { width: 210, height: 297 }, a5: { width: 148, height: 210 }, letter: { width: 215.9, height: 279.4 }, legal: { width: 215.9, height: 355.6 }
}

const syncPaperPreset = () => {
	const width = Number(report.value.paperWidthMm)
	const height = Number(report.value.paperHeightMm)
	const preset = Object.entries(paperSizesMap).find(([, size]) => size.width === width && size.height === height)
	selectedPaperSize.value = preset ? preset[0] : 'custom'
}

const currentPaperDimensions = computed(() => {
	return { width: `${report.value.paperWidthMm || 210}mm`, height: `${report.value.paperHeightMm || 297}mm` }
})

const pageSearchQuery = ref('')
const outlineOptions = computed(() => ({ locale: locale.value, untitled: t('admin.noTitle') }))
const richEditor = ref(null)

const movePageUp = (index) => {
  if (index <= 0) return
  const pages = report.value.pages
  const temp = pages[index]
  pages[index] = pages[index - 1]
  pages[index - 1] = temp
  pages.forEach((p, idx) => p.pageOrder = idx)
  if (selectedPageIndex.value === index) selectedPageIndex.value = index - 1
  else if (selectedPageIndex.value === index - 1) selectedPageIndex.value = index
}

const movePageDown = (index) => {
  if (index >= report.value.pages.length - 1) return
  const pages = report.value.pages
  const temp = pages[index]
  pages[index] = pages[index + 1]
  pages[index + 1] = temp
  pages.forEach((p, idx) => p.pageOrder = idx)
  if (selectedPageIndex.value === index) selectedPageIndex.value = index + 1
  else if (selectedPageIndex.value === index + 1) selectedPageIndex.value = index
}

const duplicatePage = (index) => {
  const sourcePage = report.value.pages[index]
  const newPage = {
    title: `${sourcePage.title} (${t('editor.copy')})`,
    content: sourcePage.content,
    pageOrder: index + 1
  }
  report.value.pages.splice(index + 1, 0, newPage)
  report.value.pages.forEach((p, idx) => p.pageOrder = idx)
  selectedPageIndex.value = index + 1
}

const selectHeading = async (heading) => {
  selectPage(heading.pageIndex)
  await nextTick()
  richEditor.value?.focusHeading(heading.headingIndex)
}

const report = ref({
  id: null,
  title: t('home.untitled'),
  description: '',
  publishText: '',
  isPublic: false,
	  documentType: 'boletim', paperWidthMm: 210, paperHeightMm: 297,
	  // Documento novo começa no idioma da interface; o autor pode trocar.
	  language: normalizeDocumentLanguage(locale.value),
	  templateId: '',
  pages: [
    { title: t('editor.introTitle'), content: `<p>${t('editor.startWriting')}</p>`, pageOrder: 0 }
  ]
})

// --- Versões por idioma ---
// report.language é o idioma principal do documento. Cada idioma tem título,
// descrição e páginas próprios: a versão em edição fica em report.title/
// description/pages (o resto do editor só enxerga ela) e as demais ficam em
// otherVersions até serem salvas juntas.
const editingLanguage = ref(normalizeDocumentLanguage(locale.value))
const otherVersions = ref({})
const hasVersion = (code) => code === editingLanguage.value || !!otherVersions.value[code]
const languageName = (code) => t(`docLanguage.names.${documentLanguageInfo(code).key}`)

// Textos que vão para dentro do documento (títulos de seção/página gerados)
// usam o idioma do documento, não o da interface. As mensagens desse idioma
// são carregadas sob demanda.
const docT = (key, params = {}) => t(key, params, { locale: editingLanguage.value })
watch(editingLanguage, async (code) => {
  try { await loadLocaleMessages(code) } catch (e) { /* usa o idioma padrão */ }
}, { immediate: true })

// Separa as páginas vindas do servidor por idioma e abre a versão no idioma da
// interface (se existir) ou a principal.
const loadVersions = (data) => {
  const main = normalizeDocumentLanguage(data.language)
  const versions = {}
  for (const page of data.pages || []) {
    const lang = normalizeDocumentLanguage(page.language || main)
    page.language = lang
    ;(versions[lang] ||= { pages: [] }).pages.push(page)
  }
  versions[main] ||= { pages: [] }
  for (const [lang, version] of Object.entries(versions)) {
    const text = lang === main ? { title: data.title, description: data.description } : (data.translations?.[lang] || {})
    version.title = text.title || data.title || ''
    version.description = text.description || ''
  }
  const current = normalizeDocumentLanguage(locale.value)
  const open = versions[current] ? current : main
  editingLanguage.value = open
  data.language = main
  data.title = versions[open].title
  data.description = versions[open].description
  data.pages = versions[open].pages
  delete versions[open]
  otherVersions.value = versions
  return data
}

const switchLanguage = async (event) => {
  const code = normalizeDocumentLanguage(event.target.value)
  const from = editingLanguage.value
  if (code === from) return
  let next = otherVersions.value[code]
  if (!next) {
    // Versão nova: copia o texto atual para traduzir, ou começa em branco.
    const copy = window.confirm(t('docLanguage.createVersion', { language: languageName(code), from: languageName(from) }))
    next = copy
      ? { title: report.value.title, description: report.value.description, pages: report.value.pages.map(p => ({ title: p.title, sectionTitle: p.sectionTitle, subSectionTitle: p.subSectionTitle, content: p.content })) }
      : await blankVersion(code)
  }
  otherVersions.value[from] = { title: report.value.title, description: report.value.description, pages: report.value.pages }
  delete otherVersions.value[code]
  editingLanguage.value = code
  selectedPageIndex.value = 0
  report.value.title = next.title
  report.value.description = next.description
  report.value.pages = next.pages
  if (pdfDataUrl.value) nextTick(() => generatePDF())
}

// Versão em branco com os textos padrão no idioma dela (não no da interface).
// As mensagens de cada idioma são carregadas sob demanda.
const blankVersion = async (code) => {
  try { await loadLocaleMessages(code) } catch (e) { /* usa o idioma padrão */ }
  const tr = (key) => t(key, {}, { locale: code })
  return { title: '', description: '', pages: [{ title: tr('editor.introTitle'), content: `<p>${tr('editor.startWriting')}</p>` }] }
}

// Corpo enviado ao servidor: todas as versões juntas. Título e descrição do
// documento são os do idioma principal; os demais vão em translations.
const allVersions = () => ({ ...otherVersions.value, [editingLanguage.value]: { title: report.value.title, description: report.value.description, pages: report.value.pages } })
const buildPayload = () => {
  const versions = allVersions()
  const main = versions[report.value.language] || versions[editingLanguage.value]
  const translations = {}
  const pages = []
  for (const [lang, version] of Object.entries(versions)) {
    translations[lang] = { title: version.title || '', description: version.description || '' }
    version.pages.forEach((page, idx) => {
      page.pageOrder = idx
      page.language = lang
      pages.push(page)
    })
  }
  return { ...report.value, title: main.title, description: main.description, translations, pages }
}

// IA config
const { apiKey, requestAuth: aiRequestAuth } = useAiSettings()

const html2pdfReady = ref(false)

// Inject html2pdf script
onMounted(() => {
  if (window.html2pdf) {
    html2pdfReady.value = true
  } else {
    const script = document.createElement('script')
    script.src = 'https://cdnjs.cloudflare.com/ajax/libs/html2pdf.js/0.10.1/html2pdf.bundle.min.js'
    script.onload = () => {
      console.log('[PDF] html2pdf loaded successfully')
      html2pdfReady.value = true
    }
    script.onerror = (e) => {
      console.error('[PDF] Failed to load html2pdf from CDN', e)
    }
    document.head.appendChild(script)
  }
  
  if (!isNew) {
    fetchReport()
  }
})

// Auto-gerar o PDF inicial quando o relatório terminar de carregar e a biblioteca estiver pronta
watch([html2pdfReady, pending], ([isReady, isPending]) => {
  if (isReady && !isPending && !isNew && report.value.id && !pdfDataUrl.value) {
    setTimeout(() => {
      generatePDF()
    }, 500)
  }
})

const fetchReport = async () => {
  pending.value = true
  try {
    // We get the reports from /reports/me and find this one.
    // In a real app we'd have GET /reports/:id, but we can just filter it.
    const allReports = await $fetch(`${apiBase}/reports/me`, {
      headers: { Authorization: `Bearer ${token.value}` }
    })
    const found = allReports.find(r => r.id === reportId)
    if (found) {
      delete found.sourceTemplate
      delete found.isTemplate
      await loadSourceTemplate(found.editingTemplateId)
      report.value = loadVersions(found)
		  report.value.documentType ||= 'boletim'
		  report.value.paperWidthMm ||= 210
		  report.value.paperHeightMm ||= 297
		  syncPaperPreset()
      if (!report.value.pages || report.value.pages.length === 0) {
        report.value.pages = [{ title: t('common.pageN', { n: 1 }), content: report.value.publishText || '', pageOrder: 0 }]
      }
    } else {
      alert(t('editor.errNotFound'))
      router.push('/dashboard')
    }
  } catch (e) {
    alert(t('editor.errLoad'))
  } finally {
    pending.value = false
  }
}

const applyPaperPreset = () => {
	const preset = paperSizesMap[selectedPaperSize.value]
	if (!preset) return
	report.value.paperWidthMm = preset.width
	report.value.paperHeightMm = preset.height
}

// Auto-save: Watch for deep changes in report and debounce 3 seconds
watchDebounced(report, async (newVal, oldVal) => {
  // If it's new and has no ID, don't auto-save until manual first save.
  // Actually, we can auto-create it immediately on first auto-save.
  if (pending.value) return // Don't save while loading
  await forceSave()
}, { debounce: 3001, deep: true })

const forceSave = async () => {
  saving.value = true
  try {
    const url = report.value.id ? `${apiBase}/reports/${report.value.id}` : `${apiBase}/reports`
    const method = report.value.id ? 'PUT' : 'POST'
    
    const versions = allVersions()
    const res = await $fetch(url, {
      method,
      headers: { Authorization: `Bearer ${token.value}` },
      body: buildPayload()
    })
    
    if (!report.value.id && res.id) {
      report.value.id = res.id
      // Update URL without reloading page
      window.history.replaceState({}, '', `/editor/${res.id}`)
    }

    // Sync pages from response so we have the server-generated UUIDs
    // (per language, preserving the content being edited).
    for (const [lang, version] of Object.entries(versions)) {
      const saved = (res.pages || []).filter(p => normalizeDocumentLanguage(p.language) === lang)
      for (let i = 0; i < saved.length && i < version.pages.length; i++) {
        version.pages[i].id = saved[i].id
        version.pages[i].reportId = saved[i].reportId
      }
    }
  } catch (e) {
    console.error("Auto-save failed", e)
  } finally {
    saving.value = false
  }
}

const isSkillsModalOpen = ref(false)

const availableSkills = computed(() => {
  const templateSkills = report.value?.template?.skills || []
  const customSkills = report.value?.customSkills || []
  // Skills com idioma só aparecem na versão desse idioma.
  return [...templateSkills, ...customSkills].filter(s => !s.language || s.language === editingLanguage.value)
})

const addReportSkill = () => {
  if (!report.value.customSkills) {
    report.value.customSkills = []
  }
  report.value.customSkills.push({
    id: Date.now().toString(),
    name: '',
    promptText: ''
  })
}

const removeReportSkill = (idx) => {
  if (report.value.customSkills) {
    report.value.customSkills.splice(idx, 1)
  }
}

const saveSkillsAndClose = async () => {
  isSkillsModalOpen.value = false
  await forceSave()
}

const createTemplate = async () => {
  if (!report.value.id) return
  // O nome e a descrição pedidos são os do idioma principal; as outras versões
  // levam os títulos que já têm.
  const main = buildPayload()
  const languages = Object.keys(allVersions()).map(languageName).join(', ')
  const title = window.prompt(`${t('editor.promptTemplateName')} (${languageName(report.value.language)})\n\n${t('docLanguage.templateHint', { languages })}`, main.title)
  if (title === null || !title.trim()) return
  const description = window.prompt(t('editor.promptTemplateDescription'), main.description || '')
  if (description === null) return

  creatingTemplate.value = true
  try {
    await forceSave()
    await $fetch(`${apiBase}/templates`, {
      method: 'POST',
      headers: { Authorization: `Bearer ${token.value}` },
      body: { 
        reportId: report.value.id, 
        title: title.trim(), 
        description: description.trim(),
        skills: availableSkills.value,
        language: report.value.language
      }
    })
    alert(t('editor.templatePublished'))
  } catch (e) {
    alert(e?.data?.error || t('editor.errPublishTemplate'))
  } finally {
    creatingTemplate.value = false
  }
}

// Rascunho de um modelo: busca nome e versão publicada para o cabeçalho.
const loadSourceTemplate = async (templateId) => {
  if (!templateId) {
    sourceTemplate.value = null
    return
  }
  try {
    const tpl = await $fetch(`${apiBase}/templates/${templateId}`)
    sourceTemplate.value = { id: tpl.id, title: tpl.title, version: tpl.version || 1 }
  } catch (e) {
    sourceTemplate.value = null
  }
}

// Publica o rascunho (nome, descrição, skills e páginas) como nova versão do modelo.
const publishTemplateVersion = async () => {
  if (!sourceTemplate.value || !report.value.id) return
  const note = window.prompt(t('editor.promptVersionNote', { version: sourceTemplate.value.version + 1 }), '')
  if (note === null) return
  creatingTemplate.value = true
  try {
    await forceSave()
    const res = await $fetch(`${apiBase}/templates/${sourceTemplate.value.id}`, {
      method: 'PUT',
      headers: { Authorization: `Bearer ${token.value}` },
      body: {
        reportId: report.value.id,
        title: buildPayload().title,
        description: buildPayload().description || '',
        skills: report.value.customSkills || [],
        language: report.value.language,
        note: note.trim()
      }
    })
    sourceTemplate.value = { ...sourceTemplate.value, title: res.template.title, version: res.template.version }
    alert(res.changed ? t('editor.versionPublished', { version: res.template.version }) : t('editor.noChanges'))
  } catch (e) {
    alert(e?.data?.error || t('editor.errPublishVersion'))
  } finally {
    creatingTemplate.value = false
  }
}

const onTemplateRestored = async (template) => {
  // O rascunho foi substituído no servidor; recarrega para não sobrescrevê-lo.
  await fetchReport()
}

// --- Drag and Drop State & Handlers ---
const draggedItem = ref(null)
const dropTarget = ref(null)

const onDragStart = (event, item) => {
  draggedItem.value = item
  if (event.dataTransfer) {
    event.dataTransfer.effectAllowed = 'move'
    try {
      event.dataTransfer.setData('text/plain', JSON.stringify(item))
    } catch (e) {}
  }
}

const onDragOver = (event, target) => {
  event.preventDefault()
  if (event.dataTransfer) {
    event.dataTransfer.dropEffect = 'move'
  }

  let pos = 'after'
  if (event.currentTarget && target.type !== 'bottom') {
    const rect = event.currentTarget.getBoundingClientRect()
    const relativeY = event.clientY - rect.top
    const height = rect.height

    if (target.type === 'page') {
      pos = relativeY < height * 0.5 ? 'before' : 'after'
    } else {
      if (relativeY < height * 0.25) pos = 'before'
      else if (relativeY > height * 0.75) pos = 'after'
      else pos = 'inside'
    }
  }

  dropTarget.value = {
    ...target,
    pos
  }
}

const isDraggingThis = (type, sectionIndex = null, subIndex = null, pageIndex = null) => {
  if (!draggedItem.value) return false
  if (draggedItem.value.type !== type) return false
  if (type === 'section') return draggedItem.value.sectionIndex === sectionIndex
  if (type === 'subsection') return draggedItem.value.sectionIndex === sectionIndex && draggedItem.value.subIndex === subIndex
  if (type === 'page') return draggedItem.value.pageIndex === pageIndex
  return false
}

const isDropTargetThis = (type, sectionIndex = null, subIndex = null, pageIndex = null) => {
  if (!dropTarget.value) return false
  if (dropTarget.value.type !== type) return false
  if (type === 'section' && dropTarget.value.sectionIndex !== sectionIndex) return false
  if (type === 'subsection' && (dropTarget.value.sectionIndex !== sectionIndex || dropTarget.value.subIndex !== subIndex)) return false
  if (type === 'page' && dropTarget.value.pageIndex !== pageIndex) return false

  return dropTarget.value.pos || 'after'
}

const onDragEnd = () => {
  draggedItem.value = null
  dropTarget.value = null
}

const onDrop = (event, target) => {
  event.preventDefault()
  event.stopPropagation()

  const src = draggedItem.value
  if (!src || !target) {
    onDragEnd()
    return
  }

  const pages = [...report.value.pages]

  // 1. Moving a PAGE
  if (src.type === 'page') {
    const srcIndex = src.pageIndex
    let targetIndex = -1
    let targetSecTitle = ''
    let targetSubTitle = ''
    const pos = dropTarget.value?.pos || 'after'

    if (target.type === 'page') {
      targetIndex = target.pageIndex
      const targetPage = pages[targetIndex]
      if (targetPage) {
        targetSecTitle = targetPage.sectionTitle || targetPage.title
        targetSubTitle = targetPage.subSectionTitle || ''
      }
      if (pos === 'after') {
        targetIndex = targetIndex + 1
      }
    } else if (target.type === 'section') {
      const targetSec = sectionTree.value[target.sectionIndex]
      if (targetSec) {
        targetSecTitle = targetSec.title
        targetSubTitle = ''
        if (targetSec.directPages.length > 0) {
          targetIndex = targetSec.directPages[0].originalIndex
        } else if (targetSec.subSections.length > 0) {
          targetIndex = targetSec.subSections[0].pages[0].originalIndex
        } else {
          targetIndex = pages.length
        }
        if (pos === 'after') {
          targetIndex = targetIndex + 1
        }
      }
    } else if (target.type === 'subsection') {
      const targetSec = sectionTree.value[target.sectionIndex]
      if (targetSec && targetSec.subSections[target.subIndex]) {
        const targetSub = targetSec.subSections[target.subIndex]
        targetSecTitle = targetSec.title
        targetSubTitle = targetSub.title
        if (targetSub.pages.length > 0) {
          targetIndex = targetSub.pages[0].originalIndex
        } else {
          targetIndex = pages.length
        }
        if (pos === 'after') {
          targetIndex = targetIndex + 1
        }
      }
    } else if (target.type === 'bottom') {
      targetIndex = pages.length
      const lastPage = pages[pages.length - 1]
      targetSecTitle = lastPage ? (lastPage.sectionTitle || lastPage.title) : docT('editor.mainSection')
      targetSubTitle = lastPage ? (lastPage.subSectionTitle || '') : ''
    }

    if (srcIndex >= 0 && srcIndex < pages.length && targetIndex >= 0 && targetIndex <= pages.length) {
      const [movedPage] = pages.splice(srcIndex, 1)

      let finalIndex = targetIndex
      if (srcIndex < targetIndex) {
        finalIndex = targetIndex - 1
      }

      finalIndex = Math.max(0, Math.min(finalIndex, pages.length))

      if (targetSecTitle) movedPage.sectionTitle = targetSecTitle
      movedPage.subSectionTitle = targetSubTitle

      pages.splice(finalIndex, 0, movedPage)
      pages.forEach((p, idx) => p.pageOrder = idx)

      report.value.pages = pages
      selectedPageIndex.value = Math.max(0, Math.min(finalIndex, pages.length - 1))
    }
  }

  // 2. Moving a SUB-SECTION
  else if (src.type === 'subsection' && (target.type === 'section' || target.type === 'subsection')) {
    const targetSec = sectionTree.value[target.sectionIndex]
    const srcSec = sectionTree.value[src.sectionIndex]
    if (targetSec && srcSec && srcSec.subSections[src.subIndex]) {
      const srcSub = srcSec.subSections[src.subIndex]
      srcSub.pages.forEach(p => {
        const origPage = pages[p.originalIndex]
        if (origPage) {
          origPage.sectionTitle = targetSec.title
        }
      })
      pages.forEach((p, idx) => p.pageOrder = idx)
      report.value.pages = pages
    }
  }

  // 3. Moving a MAIN SECTION
  else if (src.type === 'section' && target.type === 'section') {
    if (src.sectionIndex !== target.sectionIndex) {
      const srcSec = sectionTree.value[src.sectionIndex]
      const targetSec = sectionTree.value[target.sectionIndex]

      if (srcSec && targetSec) {
        const srcPageIndices = []
        srcSec.directPages.forEach(p => srcPageIndices.push(p.originalIndex))
        srcSec.subSections.forEach(sub => sub.pages.forEach(p => srcPageIndices.push(p.originalIndex)))

        const movedPages = srcPageIndices.map(idx => pages[idx])
        const remainingPages = pages.filter((_, idx) => !srcPageIndices.includes(idx))

        let insertPoint = remainingPages.findIndex(p => (p.sectionTitle || p.title) === targetSec.title)
        if (insertPoint === -1) insertPoint = remainingPages.length

        if (target.pos === 'after') {
          const targetPages = remainingPages.filter(p => (p.sectionTitle || p.title) === targetSec.title)
          if (targetPages.length > 0) {
            const lastTargetPage = targetPages[targetPages.length - 1]
            insertPoint = remainingPages.indexOf(lastTargetPage) + 1
          }
        }

        remainingPages.splice(insertPoint, 0, ...movedPages)
        remainingPages.forEach((p, idx) => p.pageOrder = idx)
        report.value.pages = remainingPages
      }
    }
  }

  onDragEnd()
}

const expandedNodes = ref({})

const toggleExpand = (nodeKey) => {
  expandedNodes.value[nodeKey] = expandedNodes.value[nodeKey] === false ? true : false
}

const sectionTree = computed(() => {
  if (!report.value.pages || report.value.pages.length === 0) return []

  const tree = []
  let currentSection = null

  report.value.pages.forEach((page, index) => {
    // 1. Resolver nome da Seção
    let secName = page.sectionTitle

    if (!secName) {
      // Se for página de continuação ou página genérica ("Página 2", "Página 3"), herda a seção atual
      const isGenericOrContinuation = genericPageRe.value.test(page.title || '') || continuationRe.value.test(page.title || '')
      if (isGenericOrContinuation && currentSection) {
        secName = currentSection.title
      } else {
        secName = (page.title || '').replace(continuationRe.value, '').trim()
      }
    }

    if (!secName) {
      secName = currentSection ? currentSection.title : docT('editor.sectionN', { n: tree.length + 1 })
    }

    // Persistir o nome da seção no objeto da página
    page.sectionTitle = secName

    if (!currentSection || currentSection.title !== secName) {
      currentSection = {
        title: secName,
        subSectionsMap: new Map(),
        subSections: [],
        directPages: []
      }
      tree.push(currentSection)
    }

    // 2. Resolver nome da Sub-seção
    let subName = page.subSectionTitle
    if (!subName && page.title && continuationRe.value.test(page.title) && index > 0) {
      const prevPage = report.value.pages[index - 1]
      if (prevPage && (prevPage.sectionTitle === secName || (prevPage.title || '').replace(continuationRe.value, '').trim() === secName)) {
        subName = prevPage.subSectionTitle
      }
    }

    if (subName) {
      page.subSectionTitle = subName
      if (!currentSection.subSectionsMap.has(subName)) {
        const subObj = {
          title: subName,
          pages: []
        }
        currentSection.subSectionsMap.set(subName, subObj)
        currentSection.subSections.push(subObj)
      }
      currentSection.subSectionsMap.get(subName).pages.push({
        ...page,
        originalIndex: index
      })
    } else {
      currentSection.directPages.push({
        ...page,
        originalIndex: index
      })
    }
  })

  // Derive titles inside their actual section/subsection, preserving page destinations.
  for (const section of tree) {
    // A barra lateral segue a ordem real das páginas (a mesma do PDF), em vez
    // de listar sempre as sub-seções antes das páginas soltas da seção.
    section.items = [
      ...section.subSections.map((subSec, subIdx) => ({ key: `sub-${subIdx}`, subSec, subIdx, order: subSec.pages[0].originalIndex })),
      ...section.directPages.map(page => ({ key: `page-${page.originalIndex}`, page, order: page.originalIndex }))
    ].sort((a, b) => a.order - b.order)
    section.headings = getDocumentOutline(section.directPages, pageSearchQuery.value, outlineOptions.value)
    for (const subSection of section.subSections) {
      subSection.headings = getDocumentOutline(subSection.pages, pageSearchQuery.value, outlineOptions.value)
    }
  }

  return tree
})

const updateMainSectionTitle = (section, newTitle) => {
  if (!section) return
  section.directPages.forEach(p => {
    const orig = report.value.pages[p.originalIndex]
    if (orig) orig.sectionTitle = newTitle
  })
  section.subSections.forEach(sub => {
    sub.pages.forEach(p => {
      const orig = report.value.pages[p.originalIndex]
      if (orig) orig.sectionTitle = newTitle
    })
  })
}

const updateSubSectionTitle = (subSec, newTitle) => {
  if (!subSec || !subSec.pages) return
  subSec.pages.forEach(p => {
    const orig = report.value.pages[p.originalIndex]
    if (orig) orig.subSectionTitle = newTitle
  })
}

const addMainSection = () => {
  const secName = docT('editor.sectionN', { n: sectionTree.value.length + 1 })
  const insertIndex = report.value.pages.length
  report.value.pages.push({
    title: `${secName} - ${docT('editor.pageShort')} 1`,
    sectionTitle: secName,
    subSectionTitle: '',
    content: '<p></p>',
    pageOrder: insertIndex
  })
  selectedPageIndex.value = insertIndex
}

const addSubSectionToSection = (sec) => {
  const subName = docT('editor.subsectionN', { n: sec.subSections.length + 1 })
  
  let lastIndex = -1
  if (sec.subSections.length > 0) {
    const lastSub = sec.subSections[sec.subSections.length - 1]
    lastIndex = lastSub.pages[lastSub.pages.length - 1].originalIndex
  } else if (sec.directPages.length > 0) {
    lastIndex = sec.directPages[sec.directPages.length - 1].originalIndex
  } else {
    lastIndex = report.value.pages.length - 1
  }

  const insertIndex = lastIndex + 1

  report.value.pages.splice(insertIndex, 0, {
    title: `${subName} - ${docT('editor.pageShort')} 1`,
    sectionTitle: sec.title,
    subSectionTitle: subName,
    content: '<p></p>',
    pageOrder: insertIndex
  })

  report.value.pages.forEach((p, idx) => p.pageOrder = idx)
  selectedPageIndex.value = insertIndex
}

const addPageToSection = (sec) => {
  let lastIndex = -1
  if (sec.subSections.length > 0) {
    const lastSub = sec.subSections[sec.subSections.length - 1]
    lastIndex = lastSub.pages[lastSub.pages.length - 1].originalIndex
  } else if (sec.directPages.length > 0) {
    lastIndex = sec.directPages[sec.directPages.length - 1].originalIndex
  } else {
    lastIndex = report.value.pages.length - 1
  }

  const insertIndex = lastIndex + 1
  const totalPagesInSec = sec.directPages.length + sec.subSections.reduce((acc, s) => acc + s.pages.length, 0)

  report.value.pages.splice(insertIndex, 0, {
    title: `${sec.title} - ${docT('editor.pageShort')} ${totalPagesInSec + 1}`,
    sectionTitle: sec.title,
    subSectionTitle: '',
    content: '<p></p>',
    pageOrder: insertIndex
  })

  report.value.pages.forEach((p, idx) => p.pageOrder = idx)
  selectedPageIndex.value = insertIndex
}

const addPageToSubSection = (sec, subSec) => {
  const lastPage = subSec.pages[subSec.pages.length - 1]
  const insertIndex = lastPage.originalIndex + 1

  report.value.pages.splice(insertIndex, 0, {
    title: `${subSec.title} - ${docT('editor.pageShort')} ${subSec.pages.length + 1}`,
    sectionTitle: sec.title,
    subSectionTitle: subSec.title,
    content: '<p></p>',
    pageOrder: insertIndex
  })

  report.value.pages.forEach((p, idx) => p.pageOrder = idx)
  selectedPageIndex.value = insertIndex
}

const addPage = () => {
  addMainSection()
}

const removePage = (index) => {
  if (report.value.pages.length <= 1) {
    alert(t('editor.needOnePage'))
    return
  }
  if (confirm(t('editor.confirmDeletePage'))) {
    report.value.pages.splice(index, 1)
    if (selectedPageIndex.value >= report.value.pages.length) {
      selectedPageIndex.value = report.value.pages.length - 1
    }
  }
}

const selectPage = (index) => {
  mobilePanel.value = 1
  selectedPageIndex.value = index
}

const handlePageOverflow = ({ keepHtml, overflowHtml }) => {
  if (!report.value.pages || selectedPageIndex.value < 0 || selectedPageIndex.value >= report.value.pages.length) return

  const currentPage = report.value.pages[selectedPageIndex.value]
  currentPage.content = keepHtml

  const secTitle = currentPage.sectionTitle || currentPage.title || docT('editor.mainSection')
  const subSecTitle = currentPage.subSectionTitle || ''
  const newPageIndex = selectedPageIndex.value + 1
  const newPageTitle = `${currentPage.title || docT('editor.pageWord')} (${docT('editor.continuation')})`

  report.value.pages.splice(newPageIndex, 0, {
    title: newPageTitle,
    sectionTitle: secTitle,
    subSectionTitle: subSecTitle,
    content: overflowHtml,
    pageOrder: newPageIndex
  })

  report.value.pages.forEach((p, idx) => p.pageOrder = idx)
  selectedPageIndex.value = newPageIndex
}

const handleMergePrevious = () => {
  if (selectedPageIndex.value <= 0 || !report.value.pages) return

  const prevIndex = selectedPageIndex.value - 1
  const currIndex = selectedPageIndex.value

  const currContent = report.value.pages[currIndex].content || ''

  if (currContent && currContent !== '<p></p>') {
    report.value.pages[prevIndex].content += currContent
  }

  report.value.pages.splice(currIndex, 1)

  report.value.pages.forEach((p, idx) => p.pageOrder = idx)

  selectedPageIndex.value = prevIndex
}

const generatePDF = async () => {
  console.log('[PDF] generatePDF called')
  
  if (!window.html2pdf) {
    alert(t('editor.pdfLibNotLoaded'))
    return
  }
  compiling.value = true
  
  let container = null
  try {
    // ---- WYSIWYG: copiar estilos computados reais do editor ----
    // Em vez de adivinhar fontes/tamanhos, lemos os estilos que o navegador
    // realmente aplicou no .ProseMirror. Isso garante paridade visual perfeita.
    const editorEl = document.querySelector('.ProseMirror')
    const cs = editorEl ? window.getComputedStyle(editorEl) : null
    
    // Largura real do texto no editor (em pixels), descontando padding
    const editorContentWidth = !isMobileEditor.value && editorEl?.clientWidth
      ? editorEl.clientWidth - parseFloat(cs.paddingLeft) - parseFloat(cs.paddingRight)
      : Math.max(1, (Number(report.value.paperWidthMm) || 210) - 40) * 96 / 25.4

    container = document.createElement('div')
    container.className = 'pdf-compiled-container'
    
    // Usar a largura real em pixels do editor — mesma unidade, mesma métrica de fonte
    container.style.width = `${editorContentWidth}px`

    for (let i = 0; i < report.value.pages.length; i++) {
      const page = report.value.pages[i]
      console.log(`[PDF] Page ${i}: title="${page.title}", content length=${(page.content || '').length}`)
      
      const pageDiv = document.createElement('div')
      pageDiv.className = 'pdf-page-div'
      
      if (i < report.value.pages.length - 1) {
        pageDiv.style.pageBreakAfter = 'always'
      }

      const content = document.createElement('div')
      // Copiar os estilos computados reais do editor para garantir mesma renderização
      if (cs) {
        content.style.fontFamily = cs.fontFamily
        content.style.fontSize = cs.fontSize
        content.style.lineHeight = cs.lineHeight
        content.style.color = cs.color
        content.style.letterSpacing = cs.letterSpacing
        content.style.wordSpacing = cs.wordSpacing
        content.style.fontFeatureSettings = cs.fontFeatureSettings
        content.style.textRendering = cs.textRendering
        content.style.webkitFontSmoothing = cs.webkitFontSmoothing
      } else {
        // Fallback se o editor não estiver disponível
        content.style.fontSize = '1rem'
        content.style.lineHeight = '1.75'
        content.style.color = '#1f2937'
      }
      content.style.maxWidth = 'none'
      content.style.wordWrap = 'break-word'
      content.style.overflowWrap = 'break-word'
      // O ProseMirror usa pre-wrap: sem esta regra, o navegador comprime
      // espaços consecutivos ao remontar o HTML para o html2canvas.
      content.style.whiteSpace = 'pre-wrap'
      content.innerHTML = page.content || ''

      // O TipTap pode salvar uma imagem dentro de um parágrafo exclusivo:
      // <p>texto</p><p><img></p>. Nesse caso, remova a margem do parágrafo
      // anterior e do contêiner da imagem para que ambos fiquem encostados.
      content.querySelectorAll('img').forEach(img => {
        img.style.display = 'block'
        img.style.margin = '0'

        const imageParagraph = img.parentElement?.tagName === 'P'
          ? img.parentElement
          : null

        if (imageParagraph && imageParagraph.textContent.trim() === '') {
          imageParagraph.style.marginTop = '0'
          imageParagraph.style.marginBottom = '0'

          if (imageParagraph.previousElementSibling) {
            imageParagraph.previousElementSibling.style.marginBottom = '0'
          }
        } else if (imageParagraph) {
          // Com Image.inline, o TipTap também pode gerar <p>texto<img></p>.
          // Se a imagem estiver no fim do parágrafo, torne-a irmã do parágrafo;
          // assim nenhuma caixa de linha vazia é criada antes dela.
          const hasContentAfterImage = Array.from(img.nextSibling ? imageParagraph.childNodes : [])
            .slice(Array.from(imageParagraph.childNodes).indexOf(img) + 1)
            .some(node => node.nodeType === Node.ELEMENT_NODE || node.textContent.trim() !== '')

          if (!hasContentAfterImage) {
            imageParagraph.style.marginBottom = '0'
            imageParagraph.after(img)
          }
        } else if (img.previousElementSibling) {
          img.previousElementSibling.style.marginBottom = '0'
        } else if (img.parentElement?.previousElementSibling) {
          img.parentElement.previousElementSibling.style.marginBottom = '0'
        }
      })

      // Cabeçalho impresso com Nome das Seções e Badge Azul igual ao /report
      const secHeader = document.createElement('div')
      secHeader.className = 'pdf-section-header'
      secHeader.style.fontSize = '11px'
      secHeader.style.fontWeight = 'bold'
      secHeader.style.color = '#003366'
      secHeader.style.textTransform = 'uppercase'
      secHeader.style.letterSpacing = '0.05em'
      secHeader.style.borderBottom = '1px solid #cbd5e1'
      secHeader.style.paddingBottom = '8px'
      secHeader.style.marginBottom = '16px'
      secHeader.style.display = 'flex'
      secHeader.style.justifyContent = 'space-between'
      secHeader.style.alignItems = 'center'
      secHeader.style.fontFamily = 'ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, sans-serif'

      const sTitle = page.sectionTitle || page.title || t('report.section')

      secHeader.innerHTML = `
        <div style="display: flex; align-items: center; gap: 6px; min-width: 0;">
          <span style="background-color: #dbeafe; color: #003366; padding: 2px 8px; border-radius: 4px; font-weight: 800; font-size: 11px;">
            ${sTitle}
          </span>
          ${page.subSectionTitle ? `<span style="color: #1d4ed8; font-weight: 700;">&rsaquo; ${page.subSectionTitle}</span>` : ''}
          ${page.title && page.title !== sTitle ? `<span style="color: #6b7280; font-weight: 400;">&rsaquo; ${page.title}</span>` : ''}
        </div>
        <span style="color: #9ca3af; font-size: 10px; font-family: monospace; flex-shrink: 0; margin-left: 8px;">
          ${t('report.pageOf', { n: i + 1, total: report.value.pages.length })}
        </span>
      `

      pageDiv.appendChild(secHeader)
      pageDiv.appendChild(content)
      container.appendChild(pageDiv)
    }

    // Injetar estilos no <head> do documento idênticos ao /report
    const pdfStyleId = 'pdf-compiled-styles'
    let pdfStyle = document.getElementById(pdfStyleId)
    if (!pdfStyle) {
      pdfStyle = document.createElement('style')
      pdfStyle.id = pdfStyleId
      document.head.appendChild(pdfStyle)
    }
    pdfStyle.textContent = `
      .pdf-compiled-container {
        font-family: ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif !important;
        color: #1f2937 !important;
        font-size: 1.05rem !important;
        line-height: 1.75 !important;
        word-wrap: break-word !important;
        overflow-wrap: break-word !important;
        box-sizing: border-box !important;
      }
      .pdf-compiled-container p {
        margin-top: 0.5em !important;
        margin-bottom: 0.8em !important;
        white-space: pre-wrap !important;
      }
      .pdf-compiled-container h1 {
        font-size: 2em !important;
        font-weight: 800 !important;
        color: #003366 !important;
        margin-top: 0.8em !important;
        margin-bottom: 0.4em !important;
        line-height: 1.2 !important;
      }
      .pdf-compiled-container h2 {
        font-size: 1.5em !important;
        font-weight: 700 !important;
        color: #003366 !important;
        margin-top: 1em !important;
        margin-bottom: 0.5em !important;
        line-height: 1.3 !important;
      }
      .pdf-compiled-container h3 {
        font-size: 1.25em !important;
        font-weight: 600 !important;
        color: #003366 !important;
        margin-top: 1em !important;
        margin-bottom: 0.5em !important;
      }
      .pdf-compiled-container ul {
        list-style-type: disc !important;
        padding-left: 1.5em !important;
        margin-top: 0.5em !important;
        margin-bottom: 0.8em !important;
      }
      .pdf-compiled-container ol {
        list-style-type: decimal !important;
        padding-left: 1.5em !important;
        margin-top: 0.5em !important;
        margin-bottom: 0.8em !important;
      }
      .pdf-compiled-container li {
        margin-bottom: 0.25em !important;
      }
      .pdf-compiled-container strong {
        font-weight: 700 !important;
        color: #111827 !important;
      }
      .pdf-compiled-container em {
        font-style: italic !important;
      }
      .pdf-compiled-container blockquote {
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
      .pdf-compiled-container img {
        max-width: 100% !important;
        height: auto !important;
        border-radius: 0.375rem !important;
        margin-top: 0.8em !important;
        margin-bottom: 0.8em !important;
        display: block !important;
      }
      .pdf-compiled-container a {
        color: #2563eb !important;
        text-decoration: underline !important;
      }
    `

    // Anexar ao DOM temporariamente para carregar imagens
    container.style.position = 'absolute'
    container.style.top = '0'
    container.style.left = '0'
    container.style.zIndex = '-9999'
    document.body.appendChild(container)

    // Processar imagens para evitar problemas de CORS no html2canvas
    const images = container.querySelectorAll('img')
    images.forEach(img => {
      if (img.src && img.src.startsWith('http') && !img.src.includes('/api/proxy') && !img.src.includes(window.location.origin)) {
        img.crossOrigin = 'anonymous'
        img.src = `${config.public.siteUrl}/api/proxy?url=` + encodeURIComponent(img.src)
      }
    })

    // Limpar imagens vazias ou inválidas
    images.forEach(img => {
      if (!img.getAttribute('src') || img.getAttribute('src').trim() === '') {
        img.parentNode.removeChild(img)
      }
    })

    // Recoletar imagens válidas
    const validImages = container.querySelectorAll('img')

    // Aguardar o carregamento com limite de tempo
    await Promise.all(Array.from(validImages).map(img => {
      if (img.complete) return Promise.resolve()
      return new Promise(resolve => {
        const timeout = setTimeout(resolve, 3001)
        img.onload = () => { clearTimeout(timeout); resolve() }
        img.onerror = () => { clearTimeout(timeout); resolve() }
      })
    }))

    // Remover do DOM antes de passar ao html2pdf
    document.body.removeChild(container)
    container.style.position = ''
    container.style.top = ''
    container.style.left = ''
    container.style.zIndex = ''

    const opt = {
      margin:       20, // 20mm — mesma margem que o padding de 20mm do editor
      filename:     `${report.value.title || 'relatorio'}.pdf`,
      image:        { type: 'jpeg', quality: 0.98 },
      html2canvas:  {
        scale: 2,
        useCORS: true
      },
		jsPDF:        { unit: 'mm', format: [report.value.paperWidthMm, report.value.paperHeightMm], orientation: 'portrait' },
      // Não usar "avoid-all": ele impede a quebra de parágrafos longos e
      // produz grandes áreas em branco antes de enviá-los à página seguinte.
      pagebreak:    { mode: ['css', 'legacy'], avoid: ['img', 'h1', 'h2', 'h3'] }
    };
    
    console.log('[PDF] Calling html2pdf...')
    const pdfBlob = await window.html2pdf().set(opt).from(container).output('blob')
    console.log('[PDF] PDF generated, blob size:', pdfBlob.size)
    
    // Revoke old URL if it exists
    if (pdfDataUrl.value && pdfDataUrl.value.startsWith('blob:')) {
      URL.revokeObjectURL(pdfDataUrl.value)
    }
    
    const blobUrl = URL.createObjectURL(pdfBlob)
    pdfDataUrl.value = blobUrl
    lastPdfBlob.value = pdfBlob
    console.log('[PDF] Done!')
    
  } catch (err) {
    alert(t('editor.errCompile', { error: err.message }))
    console.error('[PDF] Error:', err)
  } finally {
    compiling.value = false
    
    // Limpar o DOM independentemente de sucesso ou erro
    if (container && document.body.contains(container)) {
      document.body.removeChild(container)
    }
    // Remover o style tag injetado no head
    const pdfStyle = document.getElementById('pdf-compiled-styles')
    if (pdfStyle) pdfStyle.remove()
  }
}

const openPdfNative = async () => {
  if (!lastPdfBlob.value) return
  sharingPdf.value = true
  try {
    const name = (report.value.title || 'relatorio').replace(/[\\/:*?"<>|]+/g, '-').trim() || 'relatorio'
    await sharePdf(lastPdfBlob.value, `${name}.pdf`)
  } catch (err) {
    // Fechar o menu de compartilhar sem escolher nada também cai aqui.
    if (!/cancel/i.test(String(err?.message || err))) {
      alert(t('editor.errOpenPdf', { error: err?.message || err }))
    }
  } finally {
    sharingPdf.value = false
  }
}

const generateIA = async () => {
  if (!apiKey.value) {
    alert(t('editor.configureKey'))
    return
  }
  
  loadingIA.value = true
  try {
    const currentPageContent = report.value.pages[selectedPageIndex.value].content
    
    // Envia o conteúdo atual para a IA revisar ou gerar oficial
    const res = await $fetch(`${apiBase}/generate`, {
      method: 'POST',
      headers: { Authorization: `Bearer ${token.value}` },
      body: {
        ...aiRequestAuth(),
        language: editingLanguage.value,
        text: currentPageContent, 
        image: '' 
      }
    })
    
    // Substitui o texto pelo gerado
    report.value.pages[selectedPageIndex.value].content = res.publishText
    
    // Atualiza o título do relatório e a descrição caso a IA tenha retornado algo útil
    if (res.title && untitledTitles.value.includes(report.value.title)) {
       report.value.title = res.title
    }
    
  } catch (err) {
    alert(t('editor.errAi', { error: err.message }))
  } finally {
    loadingIA.value = false
  }
}
</script>

<style>
.editor-page { height: 100dvh; padding-top: env(safe-area-inset-top); padding-bottom: env(safe-area-inset-bottom); }
@media (max-width: 767px) {
  .editor-page { height: var(--editor-viewport-height, 100dvh); }
  .editor-page #workspace-editor h2 { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .editor-page #workspace-editor main > div > div > button { flex-shrink: 0; min-height: 44px; }
  .editor-page > header { padding: 8px 12px; gap: 6px; flex-direction: column; align-items: stretch; }
  .editor-page > header > div:first-child { display: grid; grid-template-columns: auto minmax(0, 1fr); gap: 4px 8px; width: 100%; }
  .editor-page > header > div:first-child > .doc-language { grid-column: 1; }
  .editor-page > header > div:first-child > div:last-child { grid-column: 2; margin: 0; align-self: center; }
  .editor-page > header input { width: 100%; min-width: 0; font-size: 16px; }
  .mobile-actions-toggle { min-height: 36px; text-align: right; font-size: 13px; }
  .editor-page .editor-actions { display: none; }
  .editor-page .editor-actions.mobile-actions-open { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); width: 100%; }
  .editor-actions button { min-height: 44px; width: 100%; }
  .editor-page .workspace-panel > * { min-height: 0; height: 100%; }
  .editor-page .page-actions button { min-width: 36px; min-height: 44px; }
  .editor-page .tree-node input { font-size: 16px; min-height: 36px; }
  .editor-page #workspace-structure button { min-height: 36px; min-width: 36px; }
  .mobile-preview-zoom { display: flex; justify-content: space-between; align-items: center; gap: 8px; padding: 8px 12px; font-size: 14px; background: white; color: #475569; }
  .mobile-preview-zoom select { min-height: 36px; font-size: 16px; color: #334155; background: #f1f5f9; border: 1px solid #cbd5e1; border-radius: 4px; }
  .editor-page .preview-scroll { align-items: flex-start; }
  .editor-page .paper-sheet-preview { margin-left: auto; margin-right: auto; transition: none; }
}

.pdf-compiled-container {
  background: #ffffff !important;
}
.pdf-page-div {
  background: #ffffff !important;
}
.pdf-compiled-container h1,
.pdf-compiled-container h2,
.pdf-compiled-container h3,
.pdf-compiled-container p,
.pdf-compiled-container span,
.pdf-compiled-container div,
.pdf-compiled-container li,
.pdf-compiled-container strong,
.pdf-compiled-container em {
  color: #000000 !important;
  background-color: transparent !important;
}

.report-html-content {
  font-family: ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif !important;
  color: #1f2937 !important;
  font-size: 1.05rem !important;
  line-height: 1.75 !important;
  word-wrap: break-word !important;
  overflow-wrap: break-word !important;
  box-sizing: border-box !important;
}
.report-html-content h1 {
  font-size: 2em !important;
  font-weight: 800 !important;
  color: #003366 !important;
  margin-top: 0.8em !important;
  margin-bottom: 0.4em !important;
  line-height: 1.2 !important;
}
.report-html-content h2 {
  font-size: 1.5em !important;
  font-weight: 700 !important;
  color: #003366 !important;
  margin-top: 1em !important;
  margin-bottom: 0.5em !important;
  line-height: 1.3 !important;
}
.report-html-content h3 {
  font-size: 1.25em !important;
  font-weight: 600 !important;
  color: #003366 !important;
  margin-top: 1em !important;
  margin-bottom: 0.5em !important;
}
.report-html-content p {
  margin-top: 0.5em !important;
  margin-bottom: 0.8em !important;
}
.report-html-content ul {
  list-style-type: disc !important;
  padding-left: 1.5em !important;
  margin-top: 0.5em !important;
  margin-bottom: 0.8em !important;
}
.report-html-content ol {
  list-style-type: decimal !important;
  padding-left: 1.5em !important;
  margin-top: 0.5em !important;
  margin-bottom: 0.8em !important;
}
.report-html-content li {
  margin-bottom: 0.25em !important;
}
.report-html-content strong {
  font-weight: 700 !important;
  color: #111827 !important;
}
.report-html-content em {
  font-style: italic !important;
}
.report-html-content blockquote {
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
.report-html-content img {
  max-width: 100% !important;
  height: auto !important;
  border-radius: 0.375rem !important;
  margin-top: 0.8em !important;
  margin-bottom: 0.8em !important;
  display: block !important;
}
.report-html-content a {
  color: #2563eb !important;
  text-decoration: underline !important;
}
</style>

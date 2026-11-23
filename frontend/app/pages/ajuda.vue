<template>
  <div>
    <div class="mb-8 border-b border-gray-200 pb-4">
      <h2 class="text-2xl font-bold text-[#003366] uppercase tracking-wide">{{ $t('help.title') }}</h2>
      <p class="text-gray-600 mt-1">{{ $t('help.subtitle') }}</p>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-[220px_minmax(0,1fr)] gap-8">
      <!-- Sumário -->
      <nav class="lg:sticky lg:top-6 self-start bg-white border border-gray-200 rounded shadow-sm p-4 text-sm" :aria-label="$t('help.toc')">
        <p class="text-xs font-bold text-gray-500 uppercase tracking-wider mb-2">{{ $t('help.onThisPage') }}</p>
        <ol class="space-y-1.5 list-decimal list-inside text-[#003366]">
          <li v-for="s in sections" :key="s.id"><a :href="`#${s.id}`" class="hover:underline">{{ $t(`help.sections.${s.key}`) }}</a></li>
        </ol>
      </nav>

      <div class="space-y-10 min-w-0">
        <!-- 1. Conta -->
        <section id="conta" class="help-section">
          <h3>1. {{ $t('help.sections.account') }}</h3>
          <p>{{ $t('help.account.intro') }}</p>
          <ul>
            <li v-html="$t('help.account.li1')"></li>
            <i18n-t keypath="help.account.li2" tag="li" scope="global">
              <template #link><NuxtLink to="/auth/cadastro">{{ $t('help.account.signUpLink') }}</NuxtLink></template>
            </i18n-t>
            <li v-html="$t('help.account.li3')"></li>
          </ul>
        </section>

        <!-- 2. Painel -->
        <section id="painel" class="help-section">
          <h3>2. {{ $t('help.sections.dashboard') }}</h3>
          <p>{{ $t('help.dashboard.intro') }}</p>
          <ul>
            <li v-html="$t('help.dashboard.li1')"></li>
            <li v-html="$t('help.dashboard.li2')"></li>
          </ul>
          <p v-html="$t('help.dashboard.fromScratch')"></p>
        </section>

        <!-- 3. Chave da IA -->
        <section id="chave-ia" class="help-section">
          <h3>3. {{ $t('help.sections.aiKeyLong') }}</h3>
          <p v-html="$t('help.aiKey.intro')"></p>

          <div class="grid grid-cols-1 md:grid-cols-3 gap-4 my-5">
            <article v-for="p in providers" :key="p.id" class="bg-white border border-gray-200 rounded-lg shadow-sm p-4 flex flex-col">
              <div class="flex items-center justify-between gap-2 mb-1">
                <h4 class="font-bold text-[#003366]">{{ p.name }}</h4>
                <span :class="['text-[10px] font-bold uppercase px-2 py-0.5 rounded border', p.free ? 'bg-green-50 text-green-800 border-green-200' : 'bg-amber-50 text-amber-800 border-amber-200']">
                  {{ p.free ? $t('help.aiKey.freePlan') : $t('help.aiKey.prepaid') }}
                </span>
              </div>
              <p class="text-xs text-gray-500 mb-3">{{ p.company }}</p>
              <ol class="list-decimal list-inside space-y-1.5 text-sm text-gray-700 flex-1">
                <li v-for="i in 3" :key="i" v-html="$t(`help.providers.${p.id}.step${i}`)"></li>
              </ol>
              <i18n-t keypath="help.aiKey.prefix" tag="p" class="text-xs text-gray-600 mt-3" scope="global">
                <template #prefix><code>{{ p.prefix }}</code></template>
              </i18n-t>
              <p class="text-xs text-gray-600 mt-1">{{ $t(`help.providers.${p.id}.note`) }}</p>
              <a :href="p.url" target="_blank" rel="noopener noreferrer" class="mt-4 text-center bg-[#003366] hover:bg-[#002244] text-white px-3 py-2 rounded font-bold text-xs uppercase">
                {{ $t('help.aiKey.openKeyPage') }} &nearr;
              </a>
            </article>
          </div>

          <h4 class="sub">{{ $t('help.aiKey.pasteTitle') }}</h4>
          <ol>
            <i18n-t keypath="help.aiKey.paste1" tag="li" scope="global">
              <template #link><NuxtLink to="/dashboard">{{ $t('help.sections.dashboard') }}</NuxtLink></template>
              <template #button><b>{{ $t('dashboard.aiSettings') }}</b></template>
            </i18n-t>
            <li v-html="$t('help.aiKey.paste2')"></li>
            <li v-html="$t('help.aiKey.paste3')"></li>
          </ol>

          <div class="callout">
            <p class="font-bold mb-1">{{ $t('help.aiKey.careTitle') }}</p>
            <ul>
              <li v-for="i in 5" :key="i" v-html="$t(`help.aiKey.care${i}`)"></li>
            </ul>
          </div>
        </section>

        <!-- 4. Editor -->
        <section id="editor" class="help-section">
          <h3>4. {{ $t('help.sections.editor') }}</h3>
          <p>{{ $t('help.editor.intro') }}</p>
          <ul>
            <li v-for="i in 3" :key="i" v-html="$t(`help.editor.li${i}`)"></li>
          </ul>
          <p v-html="$t('help.editor.mobile')"></p>
          <p v-html="$t('help.editor.autosave')"></p>
        </section>

        <!-- 5. IA no editor -->
        <section id="ia-editor" class="help-section">
          <h3>5. {{ $t('help.sections.aiEditor') }}</h3>
          <p>{{ $t('help.aiEditor.intro') }}</p>
          <ul>
            <li v-html="$t('help.aiEditor.li1')"></li>
            <li v-html="$t('help.aiEditor.li2')"></li>
          </ul>
          <h4 class="sub">Skills</h4>
          <p v-html="$t('help.aiEditor.skills')"></p>
        </section>

        <!-- 6. Publicar -->
        <section id="publicar" class="help-section">
          <h3>6. {{ $t('help.sections.publish') }}</h3>
          <ul>
            <li v-for="i in 4" :key="i" v-html="$t(`help.publish.li${i}`)"></li>
          </ul>
        </section>

        <!-- 7. Problemas -->
        <section id="problemas" class="help-section">
          <h3>7. {{ $t('help.sections.problems') }}</h3>
          <dl class="space-y-3">
            <div v-for="i in 5" :key="i" class="bg-white border border-gray-200 rounded p-3">
              <dt class="font-bold text-gray-800 text-sm">{{ $t(`help.faq.q${i}`) }}</dt>
              <dd class="text-sm text-gray-600 mt-1">{{ $t(`help.faq.a${i}`) }}</dd>
            </div>
          </dl>
        </section>
      </div>
    </div>
  </div>
</template>

<script setup>
const { t } = useI18n()
useHead({ title: () => `${t('help.pageTitle')} | O tornado` })

const sections = [
  { id: 'conta', key: 'account' },
  { id: 'painel', key: 'dashboard' },
  { id: 'chave-ia', key: 'aiKey' },
  { id: 'editor', key: 'editor' },
  { id: 'ia-editor', key: 'aiEditor' },
  { id: 'publicar', key: 'publish' },
  { id: 'problemas', key: 'problems' }
]

// Os passos e observações de cada provedor estão em help.providers.<id>.
const providers = [
  { id: 'gemini', name: 'Google Gemini', company: 'Google AI Studio', free: true, url: 'https://aistudio.google.com/apikey', prefix: 'AIza' },
  { id: 'anthropic', name: 'Anthropic Claude', company: 'Claude Console', free: false, url: 'https://console.anthropic.com/settings/keys', prefix: 'sk-ant-' },
  { id: 'openai', name: 'OpenAI ChatGPT', company: 'OpenAI Platform', free: false, url: 'https://platform.openai.com/api-keys', prefix: 'sk-' }
]
</script>

<style scoped>
.help-section { scroll-margin-top: 1.5rem; }
.help-section h3 { font-size: 1.25rem; font-weight: 700; color: #003366; text-transform: uppercase; letter-spacing: 0.025em; margin-bottom: 0.75rem; padding-bottom: 0.4rem; border-bottom: 2px solid #eab308; display: inline-block; }
.help-section h4.sub { font-weight: 700; color: #003366; margin: 1.25rem 0 0.5rem; }
.help-section > p { color: #374151; margin-bottom: 0.75rem; line-height: 1.6; }
.help-section > ul, .help-section > ol, .callout ul { color: #374151; line-height: 1.6; padding-left: 1.25rem; margin-bottom: 0.75rem; }
.help-section > ul, .callout ul { list-style: disc; }
.help-section > ol { list-style: decimal; }
.help-section > ul li, .help-section > ol li, .callout li { margin-bottom: 0.35rem; }
.help-section a:not([class]) { color: #003366; font-weight: 600; text-decoration: underline; }
.callout { background: #fffbeb; border-left: 4px solid #eab308; border-radius: 4px; padding: 0.9rem 1rem; margin-top: 1rem; color: #374151; }
code { background: #f3f4f6; border: 1px solid #e5e7eb; border-radius: 3px; padding: 0 4px; font-size: 0.85em; }
</style>

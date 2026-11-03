<template>
  <div>
    <div class="mb-8 border-b border-gray-200 pb-4">
      <h2 class="text-2xl font-bold text-[#003366] uppercase tracking-wide">Como usar o sistema</h2>
      <p class="text-gray-600 mt-1">Guia rápido do O tornado: da conta ao boletim publicado, incluindo como conseguir a chave da IA.</p>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-[220px_minmax(0,1fr)] gap-8">
      <!-- Sumário -->
      <nav class="lg:sticky lg:top-6 self-start bg-white border border-gray-200 rounded shadow-sm p-4 text-sm" aria-label="Sumário">
        <p class="text-xs font-bold text-gray-500 uppercase tracking-wider mb-2">Nesta página</p>
        <ol class="space-y-1.5 list-decimal list-inside text-[#003366]">
          <li v-for="s in sections" :key="s.id"><a :href="`#${s.id}`" class="hover:underline">{{ s.title }}</a></li>
        </ol>
      </nav>

      <div class="space-y-10 min-w-0">
        <!-- 1. Conta -->
        <section id="conta" class="help-section">
          <h3>1. Entrar no sistema</h3>
          <p>Qualquer pessoa pode ler os boletins públicos na página inicial, sem conta. Para escrever boletins, entre com sua conta:</p>
          <ul>
            <li>Clique em <b>Entrar</b> no topo da página e use sua conta Google, ou entre com e-mail e senha.</li>
            <li>Ainda não tem conta? Use <NuxtLink to="/auth/cadastro">Cadastro</NuxtLink>.</li>
            <li>Depois de entrar, o link <b>Meu Painel</b> aparece no topo.</li>
          </ul>
        </section>

        <!-- 2. Painel -->
        <section id="painel" class="help-section">
          <h3>2. Painel do Analista</h3>
          <p>O painel é o ponto de partida. Ele tem duas abas:</p>
          <ul>
            <li><b>Meus boletins</b> lista o que você escreveu. Em cada linha você pode <b>Editar</b>, <b>Publicar</b>/<b>Ocultar</b> (deixar visível ou não na página inicial) e <b>Excluir</b>.</li>
            <li><b>Modelos da comunidade</b> traz boletins prontos para servir de base. Busque pelo assunto e clique em <b>Usar este modelo</b>. O sistema cria uma cópia só sua para editar.</li>
          </ul>
          <p>Para começar do zero, clique em <b>+ Novo Boletim Oficial</b>.</p>
        </section>

        <!-- 3. Chave da IA -->
        <section id="chave-ia" class="help-section">
          <h3>3. Configurar a IA (chave de API)</h3>
          <p>
            Os recursos de IA do editor usam a <b>sua</b> conta em um destes provedores: Google Gemini, Anthropic Claude ou OpenAI ChatGPT.
            Você precisa de uma <b>chave de API</b> de um deles. Escolha um, siga os passos e depois cole a chave no sistema.
          </p>

          <div class="grid grid-cols-1 md:grid-cols-3 gap-4 my-5">
            <article v-for="p in providers" :key="p.id" class="bg-white border border-gray-200 rounded-lg shadow-sm p-4 flex flex-col">
              <div class="flex items-center justify-between gap-2 mb-1">
                <h4 class="font-bold text-[#003366]">{{ p.name }}</h4>
                <span :class="['text-[10px] font-bold uppercase px-2 py-0.5 rounded border', p.free ? 'bg-green-50 text-green-800 border-green-200' : 'bg-amber-50 text-amber-800 border-amber-200']">
                  {{ p.free ? 'Tem plano grátis' : 'Pré-pago' }}
                </span>
              </div>
              <p class="text-xs text-gray-500 mb-3">{{ p.company }}</p>
              <ol class="list-decimal list-inside space-y-1.5 text-sm text-gray-700 flex-1">
                <li v-for="(step, i) in p.steps" :key="i" v-html="step"></li>
              </ol>
              <p class="text-xs text-gray-600 mt-3">A chave começa com <code>{{ p.prefix }}</code></p>
              <p v-if="p.note" class="text-xs text-gray-600 mt-1">{{ p.note }}</p>
              <a :href="p.url" target="_blank" rel="noopener noreferrer" class="mt-4 text-center bg-[#003366] hover:bg-[#002244] text-white px-3 py-2 rounded font-bold text-xs uppercase">
                Abrir página da chave &nearr;
              </a>
            </article>
          </div>

          <h4 class="sub">Colar a chave no O tornado</h4>
          <ol>
            <li>No <NuxtLink to="/dashboard">Painel do Analista</NuxtLink>, clique em <b>Configurações IA</b>.</li>
            <li>Em <b>Provedor de Inteligência</b>, escolha o mesmo provedor de onde veio a chave.</li>
            <li>Cole a chave em <b>Chave de Acesso (API Key)</b> e clique em <b>Salvar Configuração</b>.</li>
          </ol>

          <div class="callout">
            <p class="font-bold mb-1">Cuidados com a chave</p>
            <ul>
              <li><b>Copie a chave assim que ela aparecer.</b> A Anthropic e a OpenAI só mostram a chave uma vez. Se perder, crie outra.</li>
              <li>A chave fica salva <b>só neste navegador</b>. Em outro computador, celular ou navegador, cole de novo. Ao limpar os dados do navegador, ela é apagada.</li>
              <li><b>Não compartilhe a chave.</b> Quem tiver a chave pode gastar os seus créditos.</li>
              <li>Coloque um <b>limite de gasto mensal</b> no site do provedor. Se a chave vazar, o prejuízo fica limitado.</li>
              <li>As assinaturas do ChatGPT Plus e do Claude Pro <b>não</b> incluem a API. A API é cobrada à parte.</li>
            </ul>
          </div>
        </section>

        <!-- 4. Editor -->
        <section id="editor" class="help-section">
          <h3>4. Escrever um boletim</h3>
          <p>O editor tem três painéis, que você pode redimensionar arrastando a divisória:</p>
          <ul>
            <li><b>Estrutura de Seções</b> (esquerda): organize o boletim em seções, sub-seções e páginas. Use <b>+ Seção</b>, <b>+ Sub</b> e <b>+ Pág</b>. Arraste os itens para reordenar.</li>
            <li><b>Editor</b> (centro): escreva o conteúdo da página selecionada. Quando o texto passa do tamanho da folha, o resto vai para a página seguinte.</li>
            <li><b>Prévia</b> (direita): <b>HTML (Ao Vivo)</b> mostra o resultado enquanto você digita. <b>PDF</b> mostra o arquivo final. Aqui você escolhe também o tipo de documento (boletim, relatório ou alerta) e o tamanho do papel.</li>
          </ul>
          <p>No celular, os painéis viram abas, e os botões ficam em <b>Ações do boletim</b>.</p>
          <p>O título fica no topo. O sistema salva sozinho (aparece <b>Salvo (Auto-save)</b>). <b>Salvar texto final</b> força o salvamento na hora.</p>
        </section>

        <!-- 5. IA no editor -->
        <section id="ia-editor" class="help-section">
          <h3>5. Usar a IA no editor</h3>
          <p>Com a chave configurada (passo 3), você tem duas formas de usar a IA:</p>
          <ul>
            <li><b>Gerar Oficial (IA)</b>, o botão vermelho acima do texto: a IA reescreve a página atual em linguagem de boletim oficial. O texto da página é <b>substituído</b>, então revise o resultado.</li>
            <li><b>Melhorar uma parte do texto</b>: selecione um trecho e clique no botão redondo com um raio que aparece em cima da seleção. Escreva o que quer (por exemplo "corrigir gramática", "resumir", "deixar mais formal") e clique em <b>Processar</b>. Depois escolha <b>Substituir</b>, <b>Copiar</b> ou <b>↻ Gerar</b> de novo.</li>
          </ul>
          <h4 class="sub">Skills</h4>
          <p>
            Skills são instruções fixas enviadas à IA antes do seu pedido, como "use tom formal" ou "cite sempre a fonte dos dados".
            O botão <b>Skills IA</b> no topo do editor mostra as skills herdadas do modelo e permite criar skills só para este boletim.
            Ao melhorar um trecho, você escolhe quais skills ficam ativas.
          </p>
        </section>

        <!-- 6. Publicar -->
        <section id="publicar" class="help-section">
          <h3>6. Publicar e compartilhar</h3>
          <ul>
            <li><b>Compilar PDF</b> gera o arquivo final. No aplicativo do celular, use <b>Abrir / Compartilhar PDF</b>.</li>
            <li>Marque <b>Público</b> na prévia (ou clique em <b>Publicar</b> no painel) para o boletim aparecer na página inicial para todos.</li>
            <li><b>Publicar como modelo</b> coloca o boletim, com as skills dele, em <b>Modelos da comunidade</b> para outras pessoas usarem como base.</li>
            <li>Na página de leitura de um boletim, <b>Imprimir / Salvar PDF</b> usa a impressão do navegador.</li>
          </ul>
        </section>

        <!-- 7. Problemas -->
        <section id="problemas" class="help-section">
          <h3>7. Problemas comuns</h3>
          <dl class="space-y-3">
            <div v-for="(f, i) in faq" :key="i" class="bg-white border border-gray-200 rounded p-3">
              <dt class="font-bold text-gray-800 text-sm">{{ f.q }}</dt>
              <dd class="text-sm text-gray-600 mt-1">{{ f.a }}</dd>
            </div>
          </dl>
        </section>
      </div>
    </div>
  </div>
</template>

<script setup>
useHead({ title: 'Como usar | O tornado' })

const sections = [
  { id: 'conta', title: 'Entrar no sistema' },
  { id: 'painel', title: 'Painel do Analista' },
  { id: 'chave-ia', title: 'Configurar a IA' },
  { id: 'editor', title: 'Escrever um boletim' },
  { id: 'ia-editor', title: 'Usar a IA no editor' },
  { id: 'publicar', title: 'Publicar e compartilhar' },
  { id: 'problemas', title: 'Problemas comuns' }
]

const providers = [
  {
    id: 'gemini',
    name: 'Google Gemini',
    company: 'Google AI Studio',
    free: true,
    url: 'https://aistudio.google.com/apikey',
    prefix: 'AIza',
    steps: [
      'Abra o <b>Google AI Studio</b> e entre com sua conta Google.',
      'Clique em <b>Create API key</b>. Se pedir, aceite criar um projeto novo.',
      'Copie a chave que aparece.'
    ],
    note: 'Bom para começar: o plano grátis tem limite de uso diário.'
  },
  {
    id: 'anthropic',
    name: 'Anthropic Claude',
    company: 'Claude Console',
    free: false,
    url: 'https://console.anthropic.com/settings/keys',
    prefix: 'sk-ant-',
    steps: [
      'Crie uma conta no <b>Claude Console</b>.',
      'Em <b>Settings → Billing</b>, adicione créditos.',
      'Em <b>Settings → API Keys</b>, clique em <b>Create Key</b> e copie a chave.'
    ],
    note: 'Sem créditos, a chave não funciona.'
  },
  {
    id: 'openai',
    name: 'OpenAI ChatGPT',
    company: 'OpenAI Platform',
    free: false,
    url: 'https://platform.openai.com/api-keys',
    prefix: 'sk-',
    steps: [
      'Entre na <b>OpenAI Platform</b> com sua conta.',
      'Em <b>Settings → Billing</b>, adicione créditos.',
      'Em <b>API keys</b>, clique em <b>Create new secret key</b> e copie a chave.'
    ],
    note: 'Sem créditos, a chave não funciona.'
  }
]

const faq = [
  { q: 'Aparece "Chave de API (API Key) não configurada".', a: 'Abra Configurações IA no painel, cole a chave e salve. A chave fica por navegador: em outro aparelho é preciso colar de novo.' },
  { q: 'A IA dá erro mesmo com a chave salva.', a: 'Confira se o provedor escolhido é o mesmo de onde veio a chave (uma chave do Gemini não funciona com "OpenAI", por exemplo). No Claude e no ChatGPT, confira também se a conta tem créditos.' },
  { q: 'Usei "Gerar Oficial (IA)" e perdi meu texto.', a: 'O botão substitui a página inteira. Antes de usar, copie o texto original. Para mudar só um trecho, selecione o trecho e use o botão de raio.' },
  { q: 'Meu boletim não aparece na página inicial.', a: 'Ele precisa estar marcado como Público. Use Publicar no painel ou a caixa Público no editor.' },
  { q: 'O PDF saiu cortado ou com páginas a mais.', a: 'Confira o tamanho do papel na prévia (A4, Carta etc.) e compile de novo.' }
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

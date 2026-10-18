# Surveys: acesso compartilhado e participação por navegador

## Administração

Acesse `/admin/questionarios` com role 3. Crie as perguntas e o consentimento, selecione data inicial/final e clique em **Publicar / atualizar período**. Cada questionário possui um único ID compartilhado, recuperável no painel. Todos os participantes recebem esse mesmo ID e acessam `/questionario`. O botão **Copiar link** gera `/questionario#id=...`, preenchendo o ID ao abrir a página; o participante ainda confirma o acesso. O fragmento não é enviado ao servidor HTTP. Se a área de transferência estiver indisponível, o painel exibe o link para cópia manual.

Publicar novamente atualiza as datas e reativa o acesso, mantendo o mesmo ID. O intervalo inclui os dois dias no fuso `America/Sao_Paulo`; o limite `expiresAt` é exclusivo, às 00h do dia seguinte à data final. Antes do início o acesso é bloqueado. Revogar um survey bloqueia todos os acessos a ele.

Surveys publicados podem ser editados pelo botão **Editar survey** ou **Editar**. Salvar atualiza imediatamente título, perguntas e consentimento publicados, mantendo ID, link, período e estado de revogação. Novas participações recebem a nova versão. Participações já abertas (inclusive rascunhos e respostas concluídas) preservam sua definição e versão originais, permitindo análise por versão sem reescrever dados coletados. Excluir o modelo preserva o survey publicado, respostas e eventos. O painel mostra os surveys publicados e seus IDs compartilhados. O botão de exportação nessa seção inclui participantes, respostas, eventos e fingerprints completos, sem uma tabela individual de participantes no painel.

## Identificação e isolamento

O ID compartilhado seleciona o survey, mas **não identifica o participante**. O navegador gera um segredo aleatório de 256 bits por survey, persistido em `localStorage`. Cada chamada envia esse segredo no corpo junto do ID compartilhado no Authorization. O banco guarda apenas o hash do segredo vinculado ao survey. A exportação não contém esses segredos, seus hashes de autenticação nem os códigos compartilhados.

Duas pessoas com navegadores/perfis diferentes usam o mesmo ID e recebem participações e respostas independentes. Retornar com o mesmo navegador/perfil recupera a participação, inclusive confirmação de envio. Uma participação concluída não impede outros navegadores de responder. Uma pessoa usando o mesmo perfil de navegador de outra pessoa compartilha aquela participação.

O armazenamento local pode ser bloqueado; nesse caso a página avisa que a retomada só estará disponível durante a visita atual. Limpar os dados do site, trocar de perfil/navegador/dispositivo ou usar uma nova sessão privada pode criar outra participação. Portanto, o sistema não garante uma resposta por pessoa física.

## Fingerprint

Após consentimento, o cliente calcula SHA-256 sobre uma representação versionada de: user agent, idioma, fuso horário, largura/altura/profundidade de cor da tela e quantidade de processadores lógicos informada pelo navegador. O servidor transforma esse digest em outro hash específico do survey (`fingerprint-v1:<surveyId>:<digest>`), armazenado em `participants.fingerprint`. Os sinais brutos não são armazenados no banco. O evento de consentimento identifica o algoritmo como `browser-signals-v1`.

O fingerprint é um sinal auxiliar para analisar possíveis repetições, nunca uma credencial para recuperar respostas. Navegadores diferentes podem ter o mesmo fingerprint; atualizações e mudanças na configuração podem alterá-lo. Não há fusão automática nem bloqueio por semelhança de fingerprint. Fingerprints entre surveys são separados pelo ID do survey. Esse mecanismo é pseudonimização, não comprovação de identidade ou anonimização garantida.

## Respostas no navegador

As respostas continuam sendo salvas em `localStorage`, separadas por participante e versão, além do banco. Textos são copiados a cada edição; opções são copiadas antes do envio. Um rascunho pendente pode ser recuperado explicitamente ou descartado em favor do servidor. O resultado enviado substitui a cópia local pelo estado confirmado. O participante pode baixar JSON ou remover/desativar a cópia local das respostas nesta visita.

**Remover a cópia das respostas mantém o segredo de identificação do navegador**, necessário para retomar a participação e evitar criar outra resposta. Limpar os dados do site remove ambos. As respostas locais e a credencial são acessíveis a quem usa o mesmo perfil do navegador; não são criptografadas. O ID compartilhado não é armazenado em texto: a chave local usa um hash dele.

## Exportação e rastreamento

JSON `schemaVersion: 2`:

- `surveys`: ID de pesquisa, template, definição e versão aplicadas, datas, revogação e criação; não contém o código de acesso.
- `participants`: ID pseudônimo, `surveyId`, fingerprint, definição, versão, respostas, datas, consentimento e envio.
- `events`: ID, participante, sessão, pergunta, tipo, payload e horário UTC de recebimento no servidor.
- `exportedAt`: horário UTC da exportação, feita com snapshot transacional consistente.

`definition`, `answers` e `payload` são strings JSON; em Python, use `json.loads`. Os campos de período em `surveys` são os vigentes; os de `participants` representam o período no momento da criação daquela participação.

Eventos: `open`, `consent`, `question_view`, `answer` (valor anterior/novo), `heartbeat`, `hidden`, `visible`, `submit`. A abertura registra o identificador pseudônimo antes do consentimento, conforme explicado na entrada; o fingerprint só é armazenado no consentimento. IDs de eventos tornam novas tentativas idempotentes. Respostas e eventos são salvos juntos, sob transação. Não se aceita alteração após envio final.

`sessionId` muda por carregamento. `elapsedMs` mede o intervalo monotônico entre eventos de navegação, visibilidade e heartbeat. O intervalo de `visible` pode corresponder à aba oculta; não some esse período como atenção ativa. O heartbeat ocorre a cada 15 segundos com aba visível e ao navegar/enviar. Fechar a página, perder conexão ou suspender o dispositivo pode perder eventos; a cópia local das respostas não é uma fila de telemetria.

Analise participantes, sessões e versões separadamente. `submittedAt - consentedAt` inclui pausas e retomadas. Fingerprints semelhantes indicam apenas possíveis repetições, não pessoas necessariamente iguais. A instrumentação não valida o instrumento de pesquisa nem garante captura completa de atividade. Não há gravação de tela, captura de teclas individuais ou armazenamento de IP nos registros da pesquisa.

## Migrações e compatibilidade

Execute Goose no banco correto antes de disponibilizar o código. As migrations são:

- `20261017190000_create_surveys.sql`
- `20261017200000_add_survey_start_date.sql`
- `20261017210000_shared_survey_access.sql`

A última adiciona `survey_accesses`, `survey_id` e `fingerprint`, preservando respostas e eventos antigos. Participações anteriores ficam com `surveyId` vazio/nulo e fingerprint não coletado, disponíveis na exportação. Os antigos códigos individuais não são aceitos pelo novo fluxo: publique cada questionário para obter seu ID compartilhado. Respostas antigas não são atribuídas a novos navegadores por inferência de fingerprint.

O banco local usa `127.0.0.1:5434` no computador e `otornado_db_dev:5432` na rede Docker. O AutoMigrate permanece compatível. Rollbacks removem as estruturas/colunas introduzidas e seus dados.

Valide com `go test ./...`. Para testes de integração, defina `SURVEY_TEST_DATABASE_URL` apontando a PostgreSQL descartável e execute `go test -race ./...`. A suíte verifica ID estável, isolamento/retomada de navegadores, fingerprint apenas após consentimento, ausência de fusão por fingerprint igual, exportação sem credenciais, datas, revogação, idempotência e finalização.

## Resultados quantitativos e imagens para o TCC

Em cada survey publicado, clique em **Ver resultados e gráficos**. A página `/admin/resultados/:id` exige administrador e consulta um endpoint também protegido por JWT, usuário ativo e role 3. O endpoint devolve somente agregados: não inclui respostas textuais, identificadores de participantes, fingerprints ou credenciais.

Selecione uma versão do instrumento. A seleção inicial é a versão publicada atual; versões anteriores com participações permanecem disponíveis, mesmo se a versão atual não tiver dados. Os indicadores e figuras usam exclusivamente a versão selecionada:

- Participações abertas, consentidas e enviadas: etapas cumulativas, não categorias exclusivas.
- Conclusão: envios finais divididos pelas participações com consentimento. Sem consentimentos, a interface mostra “—”. Não é taxa de resposta sobre pessoas convidadas, pois não há contagem de convites individuais.
- Duração: média e mediana do tempo consentimento–envio, apenas para envios com intervalo não negativo. Inclui pausas/retomadas; o tamanho dessa amostra é exibido.
- Envios por mês: datas de envio no fuso `America/Sao_Paulo`. Meses sem envios são omitidos e isso aparece na legenda. O JSON agregado também contém contagens diárias.
- Escolha única/escalas: contagens por opção e percentuais sobre respostas válidas àquela pergunta, somente entre participações concluídas. Respostas ausentes e opções inválidas são contadas separadamente e excluídas do denominador. Não se calcula média de rótulos de escala arbitrários.
- Perguntas abertas: contagem de respondidas e ausentes, sem análise automática do conteúdo.

Cada figura permite **Baixar PNG** ou **Baixar SVG**. O PNG tem até 3.600 pixels de largura, fundo branco e escala até 3×; em gráficos muito altos a resolução é ajustada para respeitar limites de memória do navegador (24 milhões de pixels e 16.000 pixels de altura). O SVG é vetorial e pode ser redimensionado sem perda. A figura inclui título, versão, horário de extração, amostra, denominador e fonte editável. Use PNG no editor de texto ou SVG em ferramentas que aceitem vetores. A densidade física/DPI deve ser definida no editor conforme o tamanho desejado na página.

O botão **Baixar dados agregados (JSON)** permite conferir/reproduzir os valores. As tabelas expansíveis junto aos gráficos também mostram as contagens. Arredondamentos de percentuais podem fazer a soma exibida diferir ligeiramente de 100%. Não há exclusão automática por fingerprint, deduplicação por pessoa, teste inferencial ou alegação de representatividade estatística.

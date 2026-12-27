# O Tornado

**Sistema para a Geração de Relatórios em Eventos Tornádicos com Apoio de Inteligência Artificial**

- **Plataforma online:** https://otornado.com
- **Repositório GitHub:** https://github.com/alfuveam/otornado

## Sobre o Projeto

**O Tornado** é uma plataforma web (com suporte a empacotamento mobile) desenvolvida para apoiar equipes de órgãos governamentais e agentes autônomos na criação, padronização, revisão e publicação de relatórios de levantamento de danos após eventos tornádicos.

O sistema atua como gerenciador de relatórios e biblioteca de modelos pré-definidos — tendo como referência metodológica as diretrizes *Storm Data Preparation* (*National Weather Service Instruction 10-1605* — NWSI 10-1605) e o *Public Information Statement* (PNS) do *National Weather Service* — e integra modelos de Inteligência Artificial (LLMs) com suporte a **skills** (*prompt engineering*) para auxiliar em *brainstorms*, redação e revisão de textos.

### Contexto Acadêmico

Projeto desenvolvido como Trabalho de Conclusão de Curso (TCC) apresentado ao **Instituto Federal de Santa Catarina (IFSC), Câmpus Gaspar**, para obtenção do título de **Especialização em Gestão de Riscos e Desastres (2026)**.

- **Artigo:** *Sistema para a Geração de Relatórios em Eventos Tornádicos: Uso de Inteligência Artificial como Ferramenta de Apoio*
- **Autor:** Felipe Borges Tomaz (f@fbt.gg)
- **Orientador:** Prof. Dr. Andrei de Souza Inácio

---

## Metodologia de Desenvolvimento: Vibe Coding

Este projeto foi desenvolvido utilizando a metodologia **Vibe Coding**.

No *Vibe Coding*, o desenvolvedor realiza a maior parte da interação com o código-fonte por meio de *prompts* em linguagem natural junto a ferramentas de Inteligência Artificial, utilizando os modelos como apoio para implementação, refatoração e alterações extensas, tornando o ciclo de desenvolvimento mais ágil (Meske et al., 2025).

Durante o desenvolvimento do sistema e a elaboração do trabalho acadêmico, foram utilizados os seguintes modelos de IA:

- **Google Gemini:** `Gemini-3.5-flash` e `Gemini 4 Carbon`
- **OpenAI:** `GPT-4o` e `GPT-6.1 Sol`
- **Anthropic:** `Claude-Opus-5-5` e `Claude-Sonnet-5-5`

Todo o código e conteúdo produzido com o auxílio das ferramentas de IA foi revisado, validado e, quando necessário, complementado pelo autor.

---

## Principais Funcionalidades

- **Editor de Relatórios Estruturado:** dividido em *Seções*, *Editar* e *Prévia* (visualização responsiva em HTML e geração/impressão em PDF), com formatação de texto, listas e inserção/redimensionamento de fotografias.
- **Assistente de IA com Skills:** permite anexar *skills* (instruções de contexto) aos modelos e relatórios para direcionar as respostas da IA na geração e revisão de trechos.
- **Múltiplos Provedores de IA:** integração com **Google Gemini** (`gemini-3.5-flash`), **OpenAI ChatGPT** (`GPT-4o`) e **Anthropic Claude** (`claude-sonnet-5-5`), com seleção customizável de modelo. A chave de API informada pelo usuário é mantida apenas no `LocalStorage` do navegador.
- **Modelos da Comunidade e Versionamento:** criação, compartilhamento, busca, histórico de versões (com auditoria) e restauração de versões anteriores de modelos.
- **Publicação e Consulta Pública:** controle de visibilidade (público / não público), acesso direto por URL e busca de relatórios por título, descrição ou autor.
- **Painéis de Analista e Administração:** gerenciamento de relatórios, controle de usuários, acessos da equipe (vários por pessoa, revogáveis) e histórico das alterações com opção de desfazer. Em um banco sem administrador, crie o primeiro dono com `INSERT INTO user_access (user_id, ability) SELECT id, 'owner' FROM users WHERE email = '...';`.
- **Internacionalização:** suporte a versões em Português, Inglês e Espanhol.

---

## Arquitetura e Tecnologias

O sistema é desacoplado em contêineres Docker comunicando-se via HTTP (e protocolo nativo para o banco de dados):

- **Módulo Web (`frontend/`):** Nuxt 3, Vue 3, Tailwind CSS, TipTap, `@nuxtjs/i18n` e Capacitor (build Android/iOS).
- **Módulo API (`backend/`):** Go 1.25, Fiber v2, GORM, autenticação JWT, Google OAuth, Cloudflare Turnstile e migrações SQL com Goose.
- **Banco de Dados:** PostgreSQL.
- **CI/CD:** GitHub Actions (`.github/workflows/deploy-image.yml`) com publicação de imagens no GitHub Container Registry (`ghcr.io/alfuveam/otornado`).

```text
otornado/
├── backend/              # API em Go (Fiber, GORM, integração com LLMs e migrações)
├── frontend/             # Interface Web em Nuxt 3 / Vue 3 e projeto Capacitor (Android/iOS)
├── .github/workflows/    # Pipeline de build e publicação de imagens Docker (CI/CD)
├── compose.dev.yml       # Ambiente de desenvolvimento local
├── compose.yml           # Ambiente de produção usando imagens publicadas
├── compose.prod.yml      # Configuração de build/produção
└── .env.example          # Modelo de variáveis de ambiente
```

---

## Como Executar

### 1. Pré-requisitos

- [Docker](https://www.docker.com/) e Docker Compose
- Rede externa `otornado` criada no Docker e instância PostgreSQL acessível conforme configurado no `.env`
- (Opcional para rodar sem Docker) Go 1.25+, Node.js e Goose para migrações

### 2. Variáveis de Ambiente

Copie o arquivo de exemplo e preencha as variáveis necessárias:

```bash
cp .env.example .env.prod
```

Principais variáveis: `DOMAIN`, `DATABASE_HOST`, `DATABASE_PORT`, `DATABASE_USER`, `DATABASE_PASSWORD`, `DATABASE_NAME`, `JWT_SECRET`, `GOOGLE_CLIENT_ID`, `TURNSTILE_SITE_KEY` e `TURNSTILE_SECRET_KEY`.

### 3. Ambiente de Desenvolvimento

```bash
docker network create otornado
docker compose -f compose.dev.yml up --build
```

- **Frontend:** `http://localhost:8202`
- **Backend (API):** `http://localhost:8201`
- **pgAdmin:** `http://localhost:5050`

### 4. Migrações do Banco de Dados

No diretório `backend/`, execute:

```bash
make db-up
```

### 5. Ambiente de Produção

```bash
set -a; source .env.prod; set +a
docker compose up -d
```

Para instruções sobre o aplicativo Android/iOS via Capacitor, consulte [`frontend/README.md`](frontend/README.md).

---

## Referências

- MESKE, Christian et al. **Vibe Coding as a Reconfiguration of Intent Mediation in Software Development: Definition, Implications, and Research Agenda**. *IEEE Access*, v. 13, p. 213242–213259, 2025. DOI: [10.1109/ACCESS.2025.3645466](https://doi.org/10.1109/ACCESS.2025.3645466).
- NATIONAL WEATHER SERVICE. **Storm Data Preparation: National Weather Service Instruction 10-1605**. Jul. 2021.
- NATIONAL WEATHER SERVICE, GRAND FORKS. **Enderlin Tornado #1 Upgraded to EF-5**. Out. 2025.


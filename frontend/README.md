# O tornado

O tornado


## Setup

Make sure to install dependencies:

```bash
# npm
npm install

# pnpm
pnpm install

# yarn
yarn install

# bun
bun install
```

## Development Server

Start the development server on `http://localhost:8202`:

```bash
# npm
npm run dev

# pnpm
pnpm dev

# yarn
yarn dev

# bun
bun run dev
```

## Production

Build the application for production:

```bash
# npm
npm run build

# pnpm
pnpm build

# yarn
yarn build

# bun
bun run build
```

Locally preview production build:

```bash
# npm
npm run preview

# pnpm
pnpm preview

# yarn
yarn preview

# bun
bun run preview
```

Check out the [deployment documentation](https://nuxt.com/docs/getting-started/deployment) for more information.

## App Android/iOS (Capacitor)

O app empacota o build estático do Nuxt (`ssr: false` só nesse build; o site
continua com SSR) e fala com a API e o site de produção.

```bash
export NUXT_PUBLIC_GOOGLE_CLIENT_ID=<client id Web>
export NUXT_PUBLIC_GOOGLE_IOS_CLIENT_ID=<client id iOS>   # só para iOS
export NUXT_PUBLIC_TURNSTILE_SITE_KEY=<site key>          # captcha do login/cadastro; o widget precisa de "localhost" nos domínios
npm run build:mobile      # gera .output-mobile/ e sincroniza android/ e ios/
npx cap run android       # instala no celular conectado (ou: npm run android)
```

`MOBILE_API_URL` e `MOBILE_SITE_URL` trocam a API e o site (padrão
`https://api.otornado.com/v1` e `https://otornado.com`). Os IDs do Google e as
URLs ficam embutidos no app: rode o build de novo ao mudar.

Diferenças no app (`app/composables/useNativeApp.js`):

- **Login**: tela nativa de contas (o botão web do Google não funciona em
  WebView). O backend aceita o `aud` do Client ID Web e do `GOOGLE_IOS_CLIENT_ID`.
- **PDF**: aberto pelo menu de compartilhar (o WebView do Android não exibe PDF).
- **Imprimir**: abre o relatório no navegador do sistema.
- **Proxy de imagens** (`server/api/proxy.js`): o app não tem servidor, usa o do site.

Google Cloud Console: além do Client ID Web, crie um **Android** (pacote
`com.otornado.app` + SHA-1 da chave de assinatura) e um **iOS** (bundle id
`com.otornado.app`; no Xcode, adicione o Client ID iOS invertido como URL Type).
O backend já libera `https://localhost` e `capacitor://localhost` no CORS.

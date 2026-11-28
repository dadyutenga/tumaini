# Frontend

Vite, React 19, TypeScript, Tailwind 4, TanStack Query, React Router and Radix-based components. It talks to the API in `../backend`.

## Run

Start the API first (see [../backend/README.md](../backend/README.md)), then:

```bash
npm install
npm run dev        # http://localhost:5173
```

A new installation is set up once at <http://localhost:5173/setup>.

In development Vite proxies `/api` to `http://127.0.0.1:8080`, so the browser sees a single origin, which the refresh cookie needs. Set `API_PROXY_TARGET` to proxy elsewhere, or `VITE_API_BASE_URL` to call an API on another origin (see `.env.example`).

## Checks

```bash
npm run lint
npm run i18n:check   # every visible string comes from the English and Swahili dictionaries
npm run build        # type check and production build
npm test
```

## Layout

| Path | Holds |
| --- | --- |
| `src/pages` | one file per screen |
| `src/features` | auth, business units, translations, search, services |
| `src/app` | providers, router and the route list with each route's permissions |
| `src/components/ui` | basic UI components |
| `src/components/shared`, `layout` | app-specific building blocks and the page shell |
| `src/lib/api.ts` | API client: tokens, refresh, branch and business headers, idempotency keys |
| `src/hooks/useApi.ts` | query and write hooks |

Money and quantities stay strings; the formatting helpers are for display only.

Translations live in `src/features/i18n/locales`; the Swahili terms are in [../docs/swahili-glossary.md](../docs/swahili-glossary.md).

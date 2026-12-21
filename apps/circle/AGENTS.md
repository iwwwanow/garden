# apps/circle — profile `web`

Stack: React 19 + `@cloudflare/kumo` 2.22.0 + Tailwind v4, Vite 8 SPA, TypeScript, Bun.

## Deviations

- **arch-bnd-01 / arch-nam-01 (React `.tsx` not covered by lint):**
  `@iwwwanow/eslint-config/web` lintеable patterns cover only `src/**/*.ts` and `src/**/*.svelte`;
  `.tsx` files are ignored by ESLint. Boundary/import rules therefore do not run on React
  components, hooks/contexts and entrypoint `.tsx`; filenames follow the role suffixes
  (`*.component.tsx`, page components, `*.context.tsx`) and boundaries are checked in review.
  Application/infrastructure logic stays in `.ts` files and is checked by the web profile.
  Reason: playbook tooling is Svelte-oriented and has no React support.
  Date: 2026-12-21. Removal condition: `@iwwwanow/eslint-config` gets React/TSX support.
- **arch-nam-01 (`.tsx` scopes):** React components/pages use `*.component.tsx` (pages under
  `components/pages/`), state uses `*.context.tsx`; there is no `.svelte` in this package.
  Date: 2026-12-21. Removal condition: React scope vocabulary documented in the playbook.
- **arch-nam-03 / arch-nam-04 (React component barrels):** presentation exposes its React
  components through `components/index.ts`; `.tsx` pages are reached by the layout files
  internally. Date: 2026-12-21. Removal condition: React/TSX lint and naming rules exist.
- **Bookkeeping of client UI:** all 10 screens from `docs/ui-spec.md` live in
  `src/infrastructure/presentation/components/pages/`; Kumo components are imported granularly
  for tree-shaking. SSR marks in `docs/ui-spec.md` (lines 176/191) are not applicable: the client
  is a CSR SPA with JWT in `localStorage`. Date: 2026-12-21. Removal condition: SSR is accepted
  into scope.

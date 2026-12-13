### Phased delivery

One phase: the change is web-only, below the line cap (rule 46), and has no internal dependencies.

| Phase | Contents | Depends on | Parallel with |
|-------|----------|------------|---------------|
| 1 | Tokens, default theme, logo assets, shell and screen class adjustments, rule 81 text | — | — |

## Phase 1 (branch: feat/light-design-system)

- [x] 1.1 Update `theme.test.ts`: light is the fallback for unknown, empty, and missing values and for storage that refuses access
- [x] 1.2 Set `DEFAULT_THEME` to `light` and drop `class="dark"` from `web/index.html`
- [x] 1.3 Replace the light and dark values in `web/src/index.css` with the design-system palette (design §1)
- [x] 1.4 Add `assets/logo.svg` and `web/public/logo.svg`; render `assets/logo.png`, `web/public/favicon.png`, and `web/public/icon-180.png` from it; add the SVG favicon link
- [x] 1.5 Shell: `inset` sidebar variant, logo in the sidebar header, active nav pill, sheet ring, borderless top bar
- [x] 1.6 Screens: narrow Home column and larger greeting, card-wrapped member and invite tables, table header and edge padding, task card radius, shadow, and hover border, section titles without divider
- [x] 1.7 Update constitution rule 81
- [x] 1.8 Run `make lint-web`, `make test-web`, and `make build-web`
- [ ] 1.9 Manual check of Início, Tarefas, and Membros in both themes (developer, rule 41)
- [x] 1.10 Open PR

## Context

The web app styles everything through shadcn/ui variables in `web/src/index.css` (rule 81: screens never hardcode colors). The reference design system (artifact "Genwork design system") defines named tokens (`bg`, `surface`, `surface-sunken`, `ink`, `brand`, …). This change maps those tokens onto the existing shadcn variables instead of adding a second set of names (rule 7).

## Decisions

### 1. Map design tokens onto the existing shadcn variables

| Design token | Light | Dark | shadcn variables |
|---|---|---|---|
| `bg` (page ground) | `#fafaf8` | `#121413` | `--sidebar` |
| `surface` (content sheet, cards) | `#ffffff` | `#181b19` | `--background`, `--card`, `--popover` (dark popover `#1e2220`), `--board-card` |
| `surface-sunken` (wells, hover) | `#f3f4f1` | `#1e2220` | `--muted`, `--secondary`, `--accent`, `--sidebar-accent`, `--board-column` |
| `border` | `#e7e9e4` | `#272b29` | `--border`, `--sidebar-border` |
| `border-control` | `#8c948e` | `#646c67` | `--input` |
| `ink` | `#1b201d` | `#eceeec` | `--foreground` and every `*-foreground` on neutral surfaces |
| `ink-muted` | `#5b645e` | `#a1a9a4` | `--muted-foreground` |
| `brand` | `#178043` | `#3ccf78` | `--primary`, `--ring`, `--sidebar-primary`, `--sidebar-ring` |
| `on-brand` | `#ffffff` | `#0b2416` | `--primary-foreground`, `--sidebar-primary-foreground` |
| `danger` | `#c93a2f` | `#f07a6e` | `--destructive` |

`--radius` becomes `0.75rem`. Label, urgency, and avatar colors are unchanged. Status colors for backlog, todo, and started are retuned to the new neutrals.

Because the `inset` sidebar paints the wrapper with `--sidebar` and the inset with `--background`, `--sidebar` carries the page ground and `--background` the white sheet. That gives the "ground + one sheet" layout without new CSS.

`--accent` is neutral, not green. shadcn uses it for hover on menu items, ghost buttons, and selects, and a green hover everywhere would undo "green is a signal".

### 2. Contrast

Checked with the WCAG 2 formula: `ink` on every surface ≥ 15:1; `ink-muted` ≥ 5.5:1 on `surface`, `surface-sunken`, and `bg` in both themes; `on-brand` on `brand` 5:1 (light) and 8.1:1 (dark); `--input` borders ≥ 3:1 on white and on the dark sheet (rule-of-thumb for control borders).

### 3. Light becomes the default theme

`DEFAULT_THEME` changes to `light` and `index.html` drops `class="dark"`. `readStoredTheme` still returns a stored choice first, so anyone who toggled the theme keeps it. Rule 81 is updated in the same change, since it said dark is the default.

### 4. Logo as a vector master

The mark is three polygons in `assets/logo.svg`. `assets/logo.png` (1024 px), `web/public/favicon.png` (32 px, two-tone variant without star facets so it stays crisp), and `web/public/icon-180.png` (mark on a light rounded tile) are rendered from it. `web/public/logo.svg` is a copy of the master served to the sidebar and as the SVG favicon. Its colors are fixed and read on both themes.

### 5. Shared UI adjusted in place

`shared/ui/table.tsx` headers become `text-xs` muted and the first and last cells get `pl-4`/`pr-4`, so tables sit well inside rounded cards. This is an in-place adjustment of a generated component (rule 73). It also reaches the AI screens' tables, which is intended: one table style.

## Risks

- People who never toggled the theme switch from dark to light on update. That is the point of the change. The toggle stays in the top bar.
- Screens not covered here (AI, servidor) pick up the new tokens and could have spots that assumed a dark ground. Checked by build and lint only; manual pass recommended.

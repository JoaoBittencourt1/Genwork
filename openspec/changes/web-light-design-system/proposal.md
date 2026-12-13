## Why

The web app reads heavy: near-black surfaces, a saturated neon green, borders around every section, and a 3D gem logo that turns to mush at favicon size. The team asked for a lighter, cleaner look and a simpler logo, starting with the main screens (Início, Tarefas, Membros). The reference design system is published as the "Genwork design system" artifact (tokens, components, and the three screens).

## What Changes

- **New logo:** the same green diamond, seen from above: an octagon, eight star facets, and a light table in the center. It ships as a vector master in `assets/logo.svg` (plus `assets/logo.png` rendered from it), `web/public/logo.svg` for the sidebar and the SVG favicon, and new `favicon.png` and `icon-180.png` derivatives.
- **New palette in `web/src/index.css`:** light is the default theme. Warm off-white ground (`#fafaf8`), white content sheet, warm-gray hairlines, ink text, and one calmer green (`#178043`, 5:1 on white) as the single accent. The dark theme gets the matching values: neutral near-black surfaces and a brighter green (`#3ccf78`) with dark text on it. Hover and accent surfaces become neutral gray, so green only marks the primary action, focus, the active nav icon, and Done.
- **Default theme is light.** `DEFAULT_THEME` becomes `light` and `index.html` no longer starts with the `dark` class. People who already picked a theme keep it.
- **App shell:** the sidebar uses shadcn's `inset` variant, so it sits on the page ground with no border and the content is one rounded white sheet. The active nav item is a raised white pill with a green icon. The top bar loses its bottom border.
- **Screens:** Início gets a narrower column (`max-w-3xl`) and a larger greeting; Membros and Convites tables sit in rounded cards with muted, smaller column headers and padded edges; task cards get `rounded-xl`, a softer shadow, and a hover border; page sections drop the divider under their titles.
- **Constitution rule 81** is updated to describe the new palette, the light default, and the vector master logo.

Components touched: **web** only (plus `assets/` and the constitution text). No core, module, SDK, CLI, MCP, or native client changes.

## Capabilities

### New Capabilities

- `web-light-design-system`: the light-first palette, the light default theme, the new logo assets, and the lighter app shell.

### Modified Capabilities

None archived yet. This change supersedes the dark-surface values of `web-dark-theme` (change `member-management`): dark surfaces stay neutral, with new values.

## Non-goals

- AI screens (Assistentes de IA, Bots, Skills, MCP, Runners, Chat de admin) are not restyled beyond what the shared tokens and table give them for free.
- No new components and no layout rewrites: the Members tabs, the Home task list rows, and the board's collapsed assignee panel shown in the design system are follow-ups.
- No copy changes, so no new i18n keys.
- Native clients (macOS, Windows, Linux) keep their current look.

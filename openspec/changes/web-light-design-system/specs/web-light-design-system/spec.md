## ADDED Requirements

### Requirement: Light-first palette
The web app SHALL use the design-system palette in `web/src/index.css`: a warm off-white page ground (`--sidebar`), a white content sheet and cards (`--background`, `--card`), neutral gray wells and hover surfaces (`--muted`, `--secondary`, `--accent`), and one green accent (`--primary`, `--ring`, `--sidebar-primary`). Green SHALL NOT be used for hover or neutral surfaces. Every text color SHALL reach 4.5:1 on the surfaces it is used on, in both themes.

#### Scenario: Light theme
- **WHEN** the light theme is active
- **THEN** the page ground is off-white, content sits on one white rounded sheet, hover highlights are gray, and the primary button, focus ring, and active nav icon are green

#### Scenario: Dark theme
- **WHEN** the dark theme is active
- **THEN** surfaces are neutral near-black with no green tint, and the primary button is a brighter green with dark text

### Requirement: Light is the default theme
The web app SHALL start in the light theme when no theme is stored, and SHALL keep a stored theme choice.

#### Scenario: First visit
- **WHEN** a person opens the app and no theme is stored
- **THEN** the light theme is applied

#### Scenario: Stored choice
- **WHEN** a person has stored the dark theme
- **THEN** the dark theme is applied

### Requirement: Diamond-from-above logo
The master logo SHALL be the vector mark in `assets/logo.svg`. The web app SHALL show it in the sidebar header and serve it as the SVG favicon, with PNG favicon and touch icon derivatives in `web/public/`.

#### Scenario: Sidebar
- **WHEN** the sidebar is shown
- **THEN** its header shows the mark next to the instance name

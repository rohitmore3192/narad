# Design System Specification

## Overview

This document defines the Narad Design System — a comprehensive set of design tokens, components, patterns, and guidelines that ensure visual consistency, accessibility, and development efficiency across the entire Narad platform.

---

## 1. Color Palette

### Primary Colors

| Token | Hex | HSL | Usage |
|---|---|---|---|
| `--color-primary-50` | `#E3F2FD` | `210, 79%, 94%` | Light backgrounds, hover states |
| `--color-primary-100` | `#BBDEFB` | `210, 79%, 87%` | Selected states, badges |
| `--color-primary-200` | `#90CAF9` | `210, 79%, 77%` | Focus rings |
| `--color-primary-300` | `#64B5F6` | `210, 79%, 67%` | Active states |
| `--color-primary-400` | `#42A5F5` | `210, 79%, 60%` | Interactive elements |
| `--color-primary-500` | `#1E88E5` | `210, 79%, 50%` | **Primary brand, buttons, links** |
| `--color-primary-600` | `#1976D2` | `210, 79%, 46%` | Hover states |
| `--color-primary-700` | `#1565C0` | `210, 79%, 42%` | Active/ pressed states |
| `--color-primary-800` | `#0D47A1` | `210, 79%, 34%` | Dark backgrounds |
| `--color-primary-900` | `#0A3075` | `210, 79%, 25%` | Deep accents |

### Secondary Colors

| Token | Hex | Usage |
|---|---|---|
| `--color-secondary-50` | `#E0F2F1` | Light backgrounds |
| `--color-secondary-100` | `#B2DFDB` | Badges |
| `--color-secondary-200` | `#80CBC4` | — |
| `--color-secondary-300` | `#4DB6AC` | — |
| `--color-secondary-400` | `#26A69A` | — |
| `--color-secondary-500` | `#00897B` | **Secondary CTAs, accents** |
| `--color-secondary-600` | `#00796B` | Hover states |
| `--color-secondary-700` | `#00695C` | Active states |
| `--color-secondary-800` | `#004D40` | — |
| `--color-secondary-900` | `#00332A` | — |

### Accent Colors

| Token | Hex | Usage |
|---|---|---|
| `--color-accent-purple` | `#7C3AED` | Highlight, marketing |
| `--color-accent-orange` | `#F97316` | Call-to-action, promotions |
| `--color-accent-pink` | `#EC4899` | Special features |
| `--color-accent-cyan` | `#06B6D4` | Info highlights |

### Semantic Colors

#### Success / Healthy / Online

| Token | Hex | Usage |
|---|---|---|
| `--color-success-50` | `#E8F5E9` | Success backgrounds |
| `--color-success-100` | `#C8E6C9` | Success badges bg |
| `--color-success-500` | `#43A047` | **Success text, icons, status** |
| `--color-success-700` | `#2E7D32` | Success hover, dark mode |

#### Warning / Degraded

| Token | Hex | Usage |
|---|---|---|
| `--color-warning-50` | `#FFF8E1` | Warning backgrounds |
| `--color-warning-100` | `#FFECB3` | Warning badges bg |
| `--color-warning-500` | `#F9A825` | **Warning text, icons, status** |
| `--color-warning-700` | `#F57F17` | Warning hover, dark mode |

#### Error / Critical / Offline

| Token | Hex | Usage |
|---|---|---|
| `--color-error-50` | `#FFEBEE` | Error backgrounds |
| `--color-error-100` | `#FFCDD2` | Error badges bg |
| `--color-error-500` | `#E53935` | **Error text, icons, status** |
| `--color-error-700` | `#C62828` | Error hover, dark mode |

#### Info / Neutral

| Token | Hex | Usage |
|---|---|---|
| `--color-info-50` | `#E3F2FD` | Info backgrounds |
| `--color-info-100` | `#BBDEFB` | Info badges bg |
| `--color-info-500` | `#1E88E5` | **Info text, icons** |
| `--color-info-700` | `#1565C0` | Info hover |

### Neutral Scale

| Token | Hex | Usage |
|---|---|---|
| `--color-neutral-0` | `#FFFFFF` | White, backgrounds (light) |
| `--color-neutral-50` | `#F8FAFC` | Page background (light) |
| `--color-neutral-100` | `#F1F5F9` | Card background (light) |
| `--color-neutral-200` | `#E2E8F0` | Borders (light), dividers |
| `--color-neutral-300` | `#CBD5E1` | Disabled backgrounds |
| `--color-neutral-400` | `#94A3B8` | Placeholder text |
| `--color-neutral-500` | `#64748B` | Secondary text |
| `--color-neutral-600` | `#475569` | Body text (light) |
| `--color-neutral-700` | `#334155` | Heading text (light) |
| `--color-neutral-800` | `#1E293B` | Strong text |
| `--color-neutral-900` | `#0F172A` | Deepest neutral |
| `--color-neutral-950` | `#020617` | — |

### Dark Theme Neutral Overrides

| Token | Hex | Usage |
|---|---|---|
| `--color-neutral-0-dark` | `#0D1117` | Page background |
| `--color-neutral-50-dark` | `#161B22` | Card background |
| `--color-neutral-100-dark` | `#1C2333` | Elevated surfaces |
| `--color-neutral-200-dark` | `#30363D` | Borders |
| `--color-neutral-600-dark` | `#8B949E` | Secondary text |
| `--color-neutral-700-dark` | `#E6EDF3` | Body text |
| `--color-neutral-800-dark` | `#F0F6FC` | Heading text |

---

## 2. Typography

### Font Family

| Usage | Font Stack |
|---|---|
| Primary (UI) | `'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif` |
| Monospace (Code) | `'JetBrains Mono', 'Fira Code', 'Cascadia Code', 'Consolas', monospace` |

### Font Weights

| Weight | Token | Usage |
|---|---|---|
| 300 | `--font-weight-light` | Large display text |
| 400 | `--font-weight-regular` | Body text, inputs |
| 500 | `--font-weight-medium` | Subheadings, emphasized text |
| 600 | `--font-weight-semibold` | Section headings, buttons |
| 700 | `--font-weight-bold` | Page titles, important text |
| 800 | `--font-weight-extrabold` | Hero text (rare) |

### Type Scale

| Token | Size | Line Height | Usage |
|---|---|---|---|
| `--text-xs` | `0.75rem` (12px) | `1rem` (16px) | Captions, badges, small labels |
| `--text-sm` | `0.875rem` (14px) | `1.25rem` (20px) | Secondary text, table cells, tooltips |
| `--text-base` | `1rem` (16px) | `1.5rem` (24px) | Body text, inputs, dropdowns |
| `--text-lg` | `1.125rem` (18px) | `1.75rem` (28px) | Card titles, emphasized body |
| `--text-xl` | `1.25rem` (20px) | `1.75rem` (28px) | Section headings |
| `--text-2xl` | `1.5rem` (24px) | `2rem` (32px) | Page subtitles, modal titles |
| `--text-3xl` | `1.875rem` (30px) | `2.25rem` (36px) | Page titles |
| `--text-4xl` | `2.25rem` (36px) | `2.5rem` (40px) | Hero titles, dashboard KPIs |
| `--text-5xl` | `3rem` (48px) | `1` | Large gauge values |
| `--text-6xl` | `3.75rem` (60px) | `1` | Extra-large display |

### Code Type Scale

| Token | Size | Usage |
|---|---|---|
| `--code-text-xs` | `0.75rem` (12px) | Inline code |
| `--code-text-sm` | `0.8125rem` (13px) | Code blocks |
| `--code-text-base` | `0.875rem` (14px) | Code editor |

---

## 3. Spacing System

Base unit: **4px** (0.25rem)

### Spacing Scale

| Token | Value | rem | Usage |
|---|---|---|---|
| `--space-0` | `0` | `0` | No space |
| `--space-0-5` | `2px` | `0.125rem` | Tightest: icon-to-text gap |
| `--space-1` | `4px` | `0.25rem` | Inline element gap |
| `--space-1-5` | `6px` | `0.375rem` | Badge padding |
| `--space-2` | `8px` | `0.5rem` | Compact padding, small gaps |
| `--space-2-5` | `10px` | `0.625rem` | Button icon gap |
| `--space-3` | `12px` | `0.75rem` | Standard inline gap |
| `--space-3-5` | `14px` | `0.875rem` | — |
| `--space-4` | `16px` | `1rem` | **Standard padding/gap** |
| `--space-5` | `20px` | `1.25rem` | Card padding |
| `--space-6` | `24px` | `1.5rem` | Section gap, modal padding |
| `--space-7` | `28px` | `1.75rem` | — |
| `--space-8` | `32px` | `2rem` | Large section gap |
| `--space-9` | `36px` | `2.25rem` | — |
| `--space-10` | `40px` | `2.5rem` | Page padding top |
| `--space-11` | `48px` | `3rem` | — |
| `--space-12` | `64px` | `4rem` | Hero section spacing |
| `--space-14` | `80px` | `5rem` | — |
| `--space-16` | `96px` | `6rem` | Page-level section divider |
| `--space-20` | `128px` | `8rem` | Maximum spacing |

### Layout Spacing

| Token | Value | Usage |
|---|---|---|
| `--page-padding-x` | `--space-6` (24px) | Horizontal page padding (default) |
| `--page-padding-y` | `--space-8` (32px) | Vertical page padding |
| `--content-max-width` | `1280px` | Maximum content width |
| `--sidebar-width` | `280px` | Default sidebar width |
| `--sidebar-collapsed-width` | `64px` | Collapsed sidebar width |
| `--header-height` | `56px` | Top navigation bar height |

---

## 4. Component Library

### 4.1 Buttons

#### Variants

| Variant | Visual | Usage |
|---|---|---|
| Primary | Filled primary color, white text | Main actions (Save, Create, Submit) |
| Secondary | Outlined primary color | Alternative actions (Cancel, Back) |
| Tertiary/Ghost | No border, primary text color | Subtle actions (Edit, inline actions) |
| Danger | Filled error color, white text | Destructive actions (Delete, Remove) |
| Success | Filled success color, white text | Confirmation actions (Approve, Verify) |
| Link | Underlined text, no padding | Inline navigation actions |
| Icon | Square, icon only | Toolbar actions, compact UIs |

#### Sizes

| Size | Height | Padding X | Font Size | Icon Size |
|---|---|---|---|---|
| `xs` | `28px` | `8px` | `--text-xs` | `14px` |
| `sm` | `32px` | `12px` | `--text-sm` | `16px` |
| `md` (default) | `40px` | `16px` | `--text-sm` | `18px` |
| `lg` | `48px` | `24px` | `--text-base` | `20px` |
| `xl` | `56px` | `32px` | `--text-lg` | `24px` |

#### States

- **Default**: Normal appearance
- **Hover**: Slightly darker background (8% black overlay)
- **Active/Pressed**: Darker background (12% black overlay), subtle scale (0.98)
- **Focus**: 2px primary ring offset 2px from border
- **Disabled**: 50% opacity, `cursor: not-allowed`, no interactions
- **Loading**: Spinner replacing icon/start of label; button width locked

#### Button Groups

- Connected buttons with no gap, shared borders
- First and last have outer border-radius; inner buttons have square borders
- Dividers (1px) between group items

---

### 4.2 Inputs

#### Text Input

| State | Border Color | Background | Ring |
|---|---|---|---|
| Default | `--color-neutral-200` | `--color-neutral-0` | None |
| Hover | `--color-neutral-300` | Same | None |
| Focus | `--color-primary-500` | Same | `0 0 0 3px rgba(30, 136, 229, 0.15)` |
| Error | `--color-error-500` | `--color-error-50` | `0 0 0 3px rgba(229, 57, 53, 0.15)` |
| Disabled | `--color-neutral-200` | `--color-neutral-100` | None, opacity 0.6 |
| Read-only | `--color-neutral-200` | `--color-neutral-50` | None |

**Dimensions**: Height `40px`, padding-x `12px`, border-radius `6px`, font `--text-sm`

#### Input Sizes

| Size | Height | Font | Padding X |
|---|---|---|---|
| `sm` | `32px` | `--text-xs` | `8px` |
| `md` | `40px` | `--text-sm` | `12px` |
| `lg` | `48px` | `--text-base` | `16px` |

#### Input Variants

| Variant | Description |
|---|---|
| Text | Standard single-line input |
| Password | Masked text with show/hide toggle icon |
| Textarea | Multi-line; min-height 80px; vertical resize only |
| Number | With increment/decrement stepper (optional) |
| Search | With search icon prefix and clear button suffix |
| Select/Dropdown | Custom styled select with chevron icon |
| Multi-select | Tags/chips display with dropdown |
| Date Picker | Calendar popover with text input trigger |
| Time Picker | Time dropdown or mask input |
| File Upload | Drag-and-drop zone or styled button trigger |
| Color Picker | Swatch trigger with color picker popover |
| Code Editor | Monospace font, line numbers, syntax highlighting |

#### Form Field Structure

```
+-------------------------------------------------------+
|  Label (optional)                    [Required *]      |
|  +---------------------------------------------------+ |
|  | [icon] [input text...........................] [x] | |
|  +---------------------------------------------------+ |
|  Helper text (optional)                                |
|  Error message (shown only on error)                   |
+-------------------------------------------------------+
```

---

### 4.3 Cards

#### Card Anatomy

```
+-------------------------------------------------------+
|  +---------------------------------------------------+ |
|  | Header (optional)                                 | |
|  | Title                    [Action Button / Menu]    | |
|  +---------------------------------------------------+ |
|  +---------------------------------------------------+ |
|  | Body                                               | |
|  | Content area — text, metrics, charts, tables, etc.  | |
|  +---------------------------------------------------+ |
|  +---------------------------------------------------+ |
|  | Footer (optional)                                 | |
|  | [Button] [Button]                    [Text/link]   | |
|  +---------------------------------------------------+ |
+-------------------------------------------------------+
```

#### Card Variants

| Variant | Elevation | Border | Usage |
|---|---|---|---|
| Default (Elevated) | `0 1px 3px rgba(0,0,0,0.12)` | None | Dashboard widgets, content cards |
| Outlined | None | `1px solid --color-neutral-200` | Form sections, settings cards |
| Flat | None | None | Lists, inline content |
| Interactive | Default + hover raise | None | Clickable cards, navigable items |
| Glass | Backdrop blur | Subtle border | Modals, overlays (optional) |

#### Card Sizes

| Size | Padding | Border Radius |
|---|---|---|
| Compact | `--space-3` (12px) | `6px` |
| Default | `--space-5` (20px) | `8px` |
| Spacious | `--space-6` (24px) | `10px` |

---

### 4.4 Tables

#### Table Anatomy

```
+------------------------------------------------------------------+
|  Table Header (optional)                                         |
|  Title                          [Search] [Filter] [Actions]       |
+------------------------------------------------------------------+
|  [✓] | Col 1 ▲ | Col 2 | Col 3 | Col 4 | ... | Actions |        |
|------|---------|-------|-------|-------|-----|---------|-------- |
|  [ ] | Data    | Data  | Data  | Data  | ... | [···]   |  Row 1 |
|  [✓] | Data    | Data  | Data  | Data  | ... | [···]   |  Row 2 |
|  [ ] | Data    | Data  | Data  | Data  | ... | [···]   |  Row 3 |
+------------------------------------------------------------------+
|  Showing 1-50 of 256                     [Prev] 1 2 3 ... [Next] |
+------------------------------------------------------------------+
```

#### Table States

| State | Visual |
|---|---|
| Default | Alternating row backgrounds (white / neutral-50) |
| Hover | Subtle background tint (primary-50 at 50% opacity) |
| Selected | Primary-100 background, left accent border 3px |
| Sorted column | Header bold, arrow indicator (asc/desc) |
| Loading | Skeleton rows with pulsing animation |
| Empty | Centered message with optional CTA |

#### Table Features

- **Sticky header**: Header row stays fixed on scroll
- **Resizable columns**: Drag column borders to resize (optional)
- **Sortable columns**: Click header to sort; Shift+click for multi-sort
- **Row selection**: Checkbox column for multi-select; click row for single select/detail
- **Expandable rows**: Click to expand inline detail panel
- **Pagination**: Page controls at bottom; configurable page size (25, 50, 100)
- **Virtual scrolling**: For tables with >1000 rows, render only visible rows

---

### 4.5 Modals

#### Modal Anatomy

```
+------------------------------------------------------------------+
|                                                                    |
|  +------------------------------------------------------------+  |
|  |  [Icon] Title                                    [✕ Close]  |  |
|  +------------------------------------------------------------+  |
|  |                                                             |  |
|  |  Modal Body                                                 |  |
|  |  - Can contain forms, text, images, tables                  |  |
|  |  - Scrollable if content exceeds max height                 |  |
|  |  - Max height: 80vh                                         |  |
|  |                                                             |  |
|  +------------------------------------------------------------+  |
|  |  [Secondary Action]              [Primary Action]           |  |
|  +------------------------------------------------------------+  |
|                                                                    |
+------------------------------------------------------------------+
```

#### Modal Sizes

| Size | Max Width | Usage |
|---|---|---|
| `xs` | `360px` | Simple confirmations, alerts |
| `sm` | `480px` | Short forms, single-field edits |
| `md` | `640px` | Standard forms, detail views |
| `lg` | `800px` | Complex forms, wizards, settings |
| `xl` | `1040px` | Large data views, multi-panel |
| `full` | `100vw - 64px` | Near-fullscreen views |

#### Modal Behavior

- **Backdrop**: Semi-transparent black (`rgba(0,0,0,0.5)`); blurs content behind
- **Close methods**: X button, click backdrop, Escape key
- **Scroll lock**: Body scroll disabled while modal open
- **Focus trap**: Tab cycling stays within modal
- **Animation**: Fade-in backdrop + scale-up modal (200ms ease-out)
- **Nested modals**: Not supported; close current before opening new
- **Before close**: Warning if unsaved changes exist

---

### 4.6 Tabs

#### Tab Variants

| Variant | Visual | Usage |
|---|---|---|
| Underline | Bottom border, active tab has colored underline (2px) | Detail views, settings sections |
| Pills | Rounded background, active tab has filled background | Filters, view switchers |
| Cards | Tab as card; active tab is visually connected to content | Full-page tab layouts |

#### Tab Behavior

- **Overflow**: Horizontal scroll with arrow buttons when tabs exceed width
- **Keyboard**: Left/Right arrow keys to navigate; Enter/Space to activate
- **Lazy content**: Tab panels not in view are not rendered (performance)
- **URL sync**: Active tab reflected in URL hash or query param (optional)
- **Badge**: Tabs can show count badges (e.g., "Alerts (5)")

---

### 4.7 Badges

#### Badge Variants

| Variant | Background | Text Color | Usage |
|---|---|---|---|
| Neutral | `neutral-100` | `neutral-700` | Tags, categories |
| Primary | `primary-100` | `primary-700` | Status, counts |
| Success | `success-100` | `success-700` | Healthy, Active, Completed |
| Warning | `warning-100` | `warning-700` | Degraded, Pending, Warning |
| Error | `error-100` | `error-700` | Critical, Failed, Error |
| Info | `info-100` | `info-700` | Informational |

#### Badge Sizes

| Size | Height | Font | Padding X | Border Radius |
|---|---|---|---|---|
| `sm` | `20px` | `--text-xs` | `6px` | `4px` |
| `md` | `24px` | `--text-xs` | `8px` | `6px` |
| `lg` | `28px` | `--text-sm` | `10px` | `6px` |

#### Status Dot

Small 8px-12px circle with semantic color; used in tables, next to server/connection names.

#### Count Badge

Solid primary color circle with white number; used for notification counts.

---

### 4.8 Tooltips

| Property | Value |
|---|---|
| Background | `neutral-800` (dark) or `neutral-0` (light) |
| Text color | White (dark bg) or `neutral-700` (light bg) |
| Font size | `--text-xs` |
| Padding | `4px 8px` |
| Border radius | `4px` |
| Max width | `280px` |
| Arrow | Triangle pointer (8px) |
| Delay (show) | `300ms` |
| Delay (hide) | `100ms` |
| Distance from trigger | `8px` |

**Placement**: Auto-flip (top, bottom, left, right) based on available space.

---

### 4.9 Toasts / Notifications

#### Toast Positions

| Position | Description |
|---|---|
| `top-right` | Default; used for most notifications |
| `top-center` | Used for system-wide announcements |
| `top-left` | — |
| `bottom-right` | Used for non-blocking confirmations |
| `bottom-center` | — |
| `bottom-left` | — |

#### Toast Variants

| Variant | Icon | Border Left Color |
|---|---|---|
| Success | `✓` green | `--color-success-500` |
| Error | `✕` red | `--color-error-500` |
| Warning | `⚠` yellow | `--color-warning-500` |
| Info | `ℹ` blue | `--color-info-500` |
| Loading | Spinner | `--color-primary-500` |

#### Toast Anatomy

```
+--------------------------------------------------------------+
| [Icon]  Title                                 [✕ Dismiss]    |
|         Description text (optional)                          |
|         [Action Button] (optional)                           |
|         +--- Progress bar (if auto-dismiss) ---+             |
+--------------------------------------------------------------+
```

#### Toast Behavior

- **Auto-dismiss**: 5s default; configurable; pause on hover
- **Max visible**: 5 toasts stacked
- **Animation**: Slide in from right + fade (300ms);
- **Queue**: Additional toasts queued if max visible reached
- **Persistent**: Toasts with action buttons or errors stay until dismissed
- **Keyboard**: Can be dismissed with Escape

---

### 4.10 Dropdowns / Menus

```
+------------------------------------------+
|  Menu Item 1                      [⌘K]  |
|  Menu Item 2                             |
|  +--- Divider ---+                       |
|  Menu Item 3 (disabled)                  |
|  Menu Item 4                      [✓]   |
|  Menu Item 5 > (submenu arrow)           |
+------------------------------------------+
```

**Dimensions**: Min width 160px, max width 280px; padding 4px.
**Elevation**: `0 4px 12px rgba(0,0,0,0.15)`
**Border radius**: `6px`
**Animation**: Scale + fade (150ms)

---

### 4.11 Progress Indicators

| Type | Usage |
|---|---|
| **Spinner (circular)** | Inline loading, button loading; sizes: sm(16px), md(24px), lg(40px) |
| **Progress bar (linear)** | Page loads, file uploads, multi-step processes; determinate and indeterminate |
| **Skeleton** | Content loading placeholder; matches shape of loaded content |
| **NProgress (top bar)** | Page-level navigation loading indicator |
| **Pulsing dot** | Real-time connection status indicator |

---

### 4.12 Avatars

| Size | Diameter | Font Size | Usage |
|---|---|---|---|
| `xs` | `24px` | `10px` | Table rows, inline |
| `sm` | `32px` | `12px` | Lists, compact views |
| `md` | `40px` | `14px` | User menus, cards |
| `lg` | `56px` | `18px` | Profile pages |
| `xl` | `80px` | `24px` | Profile hero |
| `2xl` | `128px` | `36px` | Large displays |

Fallback: Initials extracted from name when no image.

---

### 4.13 Toggle / Switch

- Width: `44px`, Height: `24px`
- Thumb: `20px` diameter, slides 20px
- Off: `neutral-300` background, thumb at left
- On: `primary-500` background, thumb at right
- Focus ring: 2px primary ring
- Label: Left or right of toggle

---

### 4.14 Checkbox & Radio

- Size: `18px x 18px`
- Border: `2px solid neutral-300` (unchecked), `primary-500` (checked)
- Background: White (unchecked), `primary-500` (checked)
- Checkmark/Radio dot: White
- Hover: Slight border darken
- Focus: 2px primary ring offset 2px
- Disabled: 50% opacity

---

### 4.15 Breadcrumbs

```
Dashboard  /  Server Explorer  /  web-prod-01
```

- Separator: `/` or `>` (chevron icon)
- Last item: Bold, not clickable
- Intermediate items: Secondary text color, clickable with hover underline
- Overflow: Collapse intermediate items into `...` dropdown

---

### 4.16 Pagination

```
[< Previous]  [1]  [2]  [3] ... [12]  [Next >]
```

- Page buttons: `32px x 32px`, rounded
- Active page: Primary background
- Ellipsis: Non-clickable
- Previous/Next: Icon buttons; disabled at boundaries
- Page size selector: "Show [25 ▼] per page"

---

## 5. Icon System

### Library

- **Primary**: Lucide Icons (MIT licensed, 1000+ icons)
- **Style**: 24px stroke-based, 2px stroke width, rounded caps/joins
- **Format**: SVG sprite or individual React/Vue components

### Icon Sizes

| Token | Size | Usage |
|---|---|---|
| `--icon-xs` | `12px` | Badge icons |
| `--icon-sm` | `16px` | Inline text, compact UIs |
| `--icon-md` | `20px` | Standard UI icons |
| `--icon-lg` | `24px` | Navigation, header icons |
| `--icon-xl` | `32px` | Feature icons, empty states |
| `--icon-2xl` | `48px` | Hero illustrations supplement |

### Key Icons Used

| Icon | Usage |
|---|---|
| `Server` | Server-related actions and views |
| `Network` / `Link2` | Connection manager |
| `BookOpen` / `FileText` | Documentation |
| `Code2` / `Braces` | API Registry |
| `Settings` / `Sliders` | Settings |
| `AlertTriangle` / `Bell` | Alerts |
| `Activity` / `Gauge` | Dashboard metrics |
| `Terminal` | SSH, CLI actions |
| `Shield` / `Lock` | Security, authentication |
| `Database` | Database servers and connections |
| `Globe` | Network, external connections |
| `Clock` / `History` | Timelines, version history |
| `Search` | Search functionality |
| `Plus` / `Minus` / `X` | CRUD operations |
| `Edit` / `Trash2` | Edit and delete |
| `Download` / `Upload` | Import/export |
| `User` / `Users` | User management |
| `Key` | Credentials, API keys |
| `RefreshCw` | Refresh, sync |
| `CheckCircle` | Success, healthy |
| `AlertCircle` | Warnings |
| `XCircle` | Errors, failures |
| `HelpCircle` | Help, info |

---

## 6. Responsive Breakpoints

### Breakpoint System

| Token | Min Width | Target Devices |
|---|---|---|
| `--bp-xs` | `0px` | All devices (mobile-first base) |
| `--bp-sm` | `600px` | Large phones, small tablets |
| `--bp-md` | `960px` | Tablets, small laptops |
| `--bp-lg` | `1280px` | Desktops, large laptops |
| `--bp-xl` | `1920px` | Large desktops, 4K displays |

### Responsive Patterns

| Pattern | Description |
|---|---|
| **Grid (CSS Grid)** | 12-column grid; column span changes per breakpoint |
| **Flex (Flexbox)** | Flex-wrap items; adjust gap per breakpoint |
| **Master-Detail** | Side-by-side at >= md; stacked with overlay drawer at < md |
| **Sidebar** | Persistent sidebar at >= md; hamburger + overlay at < md |
| **Table -> Cards** | Full table at >= sm; card list at < sm |
| **Hide/Show** | Hide non-essential elements at smaller breakpoints |

### Container Widths

| Breakpoint | Container Max Width |
|---|---|
| `sm` | `100%` (fluid) |
| `md` | `960px` |
| `lg` | `1140px` |
| `xl` | `1320px` |

---

## 7. Animation Guidelines

### Duration Tokens

| Token | Value | Usage |
|---|---|---|
| `--duration-instant` | `50ms` | Micro-interactions (hover, focus) |
| `--duration-fast` | `150ms` | Simple transitions (color, opacity) |
| `--duration-normal` | `250ms` | Standard element transitions |
| `--duration-slow` | `400ms` | Complex animations (modals, pages) |
| `--duration-slower` | `600ms` | Elaborate transitions (wizards, setup) |

### Easing Tokens

| Token | CSS Value | Usage |
|---|---|---|
| `--ease-default` | `cubic-bezier(0.4, 0, 0.2, 1)` | Standard Material Design curve |
| `--ease-in` | `cubic-bezier(0.4, 0, 1, 1)` | Elements entering |
| `--ease-out` | `cubic-bezier(0, 0, 0.2, 1)` | Elements exiting |
| `--ease-in-out` | `cubic-bezier(0.4, 0, 0.2, 1)` | Symmetric transitions |
| `--ease-bounce` | `cubic-bezier(0.68, -0.55, 0.265, 1.55)` | Celebratory animations |

### Animation Guidelines

1. **Purposeful**: Every animation should serve a functional purpose (feedback, context, focus)
2. **Fast**: UI animations should complete in <= 300ms; longer animations feel sluggish
3. **Natural**: Use easing curves that mimic real-world physics
4. **Consistent**: Same type of element should animate the same way across the app
5. **Respect preferences**: Disable non-essential animations when `prefers-reduced-motion: reduce`

### Common Animations

| Element | Animation | Duration | Easing |
|---|---|---|---|
| Modal (open) | `fadeIn` backdrop + `scaleUp(0.95->1)` modal | 200ms | `--ease-out` |
| Modal (close) | `fadeOut` backdrop + `scaleDown(1->0.95)` modal | 150ms | `--ease-in` |
| Dropdown (open) | `fadeIn` + `slideDown(translateY(-8px->0))` | 150ms | `--ease-out` |
| Toast (enter) | `slideInRight` + `fadeIn` | 300ms | `--ease-out` |
| Toast (exit) | `slideOutRight` + `fadeOut` | 200ms | `--ease-in` |
| Page transition | `fadeIn` (100ms) | 100ms | `--ease-default` |
| Hover state | Background/color shift | 150ms | `--ease-default` |
| Skeleton loading | Pulsing opacity (0.5 -> 1 -> 0.5) | 1.5s infinite | `--ease-in-out` |
| Chart data update | Animated transition between data points | 500ms | `--ease-out` |
| Toggle switch | Thumb slide | 200ms | `--ease-out` |

---

## 8. Accessibility Standards (WCAG 2.1 AA)

### Color Contrast

| Element | Minimum Ratio | Standard |
|---|---|---|
| Normal text (< 18px) | 4.5:1 | WCAG AA |
| Large text (>= 18px or >= 14px bold) | 3:1 | WCAG AA |
| UI components and graphical objects | 3:1 | WCAG AA |
| Enhanced (AAA target for critical content) | 7:1 | WCAG AAA |

All semantic color combinations (error text on background, etc.) must pass contrast checks in both light and dark themes.

### Keyboard Navigation

- All interactive elements must be reachable and operable via keyboard
- Focus order follows visual layout (logical tab order)
- Focus indicators: 2px solid outline with 2px offset, using `--color-primary-500`
- No keyboard traps
- Skip-to-content link as first focusable element on each page
- Keyboard shortcuts documented and avoid OS/browser conflicts

### Screen Readers

- Semantic HTML used wherever possible (native `<button>`, `<input>`, `<table>`, etc.)
- ARIA labels on elements without visible text (icon buttons, status dots)
- `aria-live` regions for dynamic content (alerts, toasts, live metrics)
- Chart data provided in accessible tables (`role="presentation"` on canvas + hidden table)
- Modal focus trapping with `aria-modal="true"`
- Form error messages linked via `aria-describedby`

### Touch Targets

- Minimum touch target size: 44px x 44px (WCAG AAA)
- Adequate spacing between interactive elements (min 8px gap)

### Content

- Text can be resized up to 200% without loss of content or functionality
- Content reflows to single column at 320px width without horizontal scrolling
- Color is never the sole method of conveying information (always paired with icons/text)
- Link text is descriptive (no "click here")

### Motion

- No content flashes more than 3 times per second (seizure prevention)
- Animations respect `prefers-reduced-motion: reduce` media query
- Parallax and scroll-jacking avoided

---

## 9. Dark Theme Color Mappings

### Theme Token System

Colors are defined as CSS custom properties on `:root` for light theme and overridden in `[data-theme="dark"]`. Components reference tokens, not raw values.

### Full Token Mapping Table

| Semantic Token | Light Value | Dark Value |
|---|---|---|
| `--bg-page` | `#FFFFFF` | `#0D1117` |
| `--bg-surface` | `#F8FAFC` | `#161B22` |
| `--bg-elevated` | `#FFFFFF` | `#1C2333` |
| `--bg-overlay` | `rgba(0,0,0,0.5)` | `rgba(0,0,0,0.7)` |
| `--bg-input` | `#FFFFFF` | `#0D1117` |
| `--bg-input-disabled` | `#F1F5F9` | `#21262D` |
| `--bg-selected` | `#E3F2FD` | `#1A3A5C` |
| `--bg-hover` | `rgba(0,0,0,0.04)` | `rgba(255,255,255,0.06)` |
| `--bg-active` | `rgba(0,0,0,0.08)` | `rgba(255,255,255,0.10)` |
| `--text-primary` | `#1E293B` | `#E6EDF3` |
| `--text-secondary` | `#64748B` | `#8B949E` |
| `--text-tertiary` | `#94A3B8` | `#6E7681` |
| `--text-disabled` | `#CBD5E1` | `#484F58` |
| `--text-inverse` | `#FFFFFF` | `#0D1117` |
| `--text-link` | `#1E88E5` | `#58A6FF` |
| `--border-default` | `#E2E8F0` | `#30363D` |
| `--border-strong` | `#CBD5E1` | `#484F58` |
| `--border-focus` | `#1E88E5` | `#58A6FF` |
| `--divider` | `#F1F5F9` | `#21262D` |
| `--shadow-sm` | `0 1px 2px rgba(0,0,0,0.05)` | `0 1px 2px rgba(0,0,0,0.3)` |
| `--shadow-md` | `0 4px 6px rgba(0,0,0,0.07)` | `0 4px 6px rgba(0,0,0,0.4)` |
| `--shadow-lg` | `0 10px 15px rgba(0,0,0,0.1)` | `0 10px 15px rgba(0,0,0,0.5)` |

### Status Colors (Consistent Across Themes)

Status/semantic colors remain largely the same in both themes (with slight luminance adjustments):

| Token | Light | Dark |
|---|---|---|
| `--status-online` | `#43A047` | `#56D364` |
| `--status-degraded` | `#F9A825` | `#E3B341` |
| `--status-offline` | `#E53935` | `#F85149` |
| `--status-unknown` | `#9E9E9E` | `#8B949E` |

### Code Block Dark Theme

| Element | Dark Value |
|---|---|
| Background | `#161B22` |
| Border | `#30363D` |
| Text | `#E6EDF3` |
| Comments | `#8B949E` |
| Keywords | `#FF7B72` |
| Strings | `#A5D6FF` |
| Numbers | `#79C0FF` |
| Functions | `#D2A8FF` |

---

## 10. Chart and Data Visualization Colors

### Categorical Color Palette (for distinct data series)

Used for pie charts, multi-line charts, stacked bars where categories are unrelated:

| Index | Color Name | Hex | Use for |
|---|---|---|---|
| 1 | Blue | `#1E88E5` | Primary series |
| 2 | Teal | `#00897B` | Secondary series |
| 3 | Orange | `#F97316` | Tertiary series |
| 4 | Purple | `#7C3AED` | Fourth series |
| 5 | Pink | `#EC4899` | Fifth series |
| 6 | Cyan | `#06B6D4` | Sixth series |
| 7 | Amber | `#F59E0B` | Seventh series |
| 8 | Indigo | `#6366F1` | Eighth series |

### Sequential Color Scale (for numeric gradients)

Used for heatmaps, choropleth maps, gauge fills:

```
Healthy (low)                        Critical (high)
#43A047 -> #81C784 -> #FFF176 -> #FFB74D -> #E53935
```

### Diverging Color Scale (for deviation from center)

Used for change indicators, comparative metrics:

```
Negative                            Neutral          Positive
#E53935 -> #EF9A9A -> #E0E0E0 -> #90CAF9 -> #1E88E5
```

### Status Colors (Charts)

Same semantic mapping as UI:

| Status | Color |
|---|---|
| Healthy | `#43A047` |
| Degraded/Warning | `#F9A825` |
| Critical/Error | `#E53935` |
| Neutral/No Data | `#9E9E9E` |
| Threshold Line | `#F9A825` (dashed) |

### Dark Theme Chart Colors

| Element | Light | Dark |
|---|---|---|
| Background | `#FFFFFF` | `#161B22` |
| Grid lines | `#E8ECF0` | `#21262D` |
| Axis text | `#64748B` | `#8B949E` |
| Tooltip background | `#FFFFFF` | `#1C2333` |
| Tooltip border | `#E2E8F0` | `#30363D` |
| Tooltip text | `#1E293B` | `#E6EDF3` |

### Chart Configuration Defaults

| Property | Value |
|---|---|
| Font family | `'Inter', sans-serif` |
| Font size (axis) | `11px` |
| Line width (series) | `2px` |
| Point radius | `3px` |
| Point hover radius | `5px` |
| Animation duration | `500ms` |
| Grid line style | `1px solid` (light) / `1px solid` (dark, dimmer) |
| Tooltip trigger | `axis` (shared tooltip) |

---

## 11. Elevation / Shadows

### Shadow Scale

| Token | Value | Usage |
|---|---|---|
| `--shadow-none` | `none` | Flat elements |
| `--shadow-xs` | `0 1px 2px rgba(0,0,0,0.05)` | Subtle cards, input borders |
| `--shadow-sm` | `0 1px 3px rgba(0,0,0,0.1), 0 1px 2px rgba(0,0,0,0.06)` | Cards, table headers |
| `--shadow-md` | `0 4px 6px rgba(0,0,0,0.07), 0 2px 4px rgba(0,0,0,0.06)` | Elevated cards, dropdowns |
| `--shadow-lg` | `0 10px 15px rgba(0,0,0,0.1), 0 4px 6px rgba(0,0,0,0.05)` | Modals, drawers |
| `--shadow-xl` | `0 20px 25px rgba(0,0,0,0.1), 0 10px 10px rgba(0,0,0,0.04)` | High-priority modals, popovers |
| `--shadow-2xl` | `0 25px 50px rgba(0,0,0,0.25)` | Maximum elevation |

### Dark Theme Shadows

Dark theme uses darker, more opaque shadows since typical shadows are less visible:

| Token | Dark Value |
|---|---|
| `--shadow-sm-dark` | `0 1px 3px rgba(0,0,0,0.3)` |
| `--shadow-md-dark` | `0 4px 6px rgba(0,0,0,0.4)` |
| `--shadow-lg-dark` | `0 10px 15px rgba(0,0,0,0.5)` |

---

## 12. Border Radius

| Token | Value | Usage |
|---|---|---|
| `--radius-none` | `0` | Tables, dividers |
| `--radius-xs` | `2px` | Checkbox, small badges |
| `--radius-sm` | `4px` | Inputs, small buttons, tooltips |
| `--radius-md` | `6px` | Standard buttons, cards, dropdowns, modals |
| `--radius-lg` | `8px` | Large cards, panels |
| `--radius-xl` | `12px` | Feature cards, large modals |
| `--radius-2xl` | `16px` | Hero containers |
| `--radius-full` | `9999px` | Pills, avatars, toggle switches |

---

## 13. Z-Index Scale

| Token | Value | Usage |
|---|---|---|
| `--z-dropdown` | `1000` | Dropdown menus, select popovers |
| `--z-sticky` | `1100` | Sticky headers, sticky columns |
| `--z-fixed` | `1200` | Fixed navigation bars |
| `--z-offcanvas` | `1300` | Slide-out drawers, sidebars |
| `--z-modal-backdrop` | `1400` | Modal/overlay backdrops |
| `--z-modal` | `1500` | Modal dialogs |
| `--z-popover` | `1600` | Popovers above modals |
| `--z-tooltip` | `1700` | Tooltips (always on top) |
| `--z-toast` | `1800` | Toast notifications |

---

## 14. CSS Implementation

### Custom Properties Pattern

```css
:root {
  /* Colors */
  --color-primary-500: #1E88E5;
  /* ... all color tokens ... */

  /* Semantic tokens (component-level usage) */
  --bg-page: var(--color-neutral-0);
  --text-primary: var(--color-neutral-700);
  /* ... etc ... */
}

[data-theme="dark"] {
  --bg-page: var(--color-neutral-0-dark);
  --text-primary: var(--color-neutral-700-dark);
  /* ... etc ... */
}
```

### Tailwind CSS Configuration (if used)

Design tokens should be extended in `tailwind.config.js`:

```js
module.exports = {
  theme: {
    extend: {
      colors: {
        primary: { 50: '#E3F2FD', /* ... */ 500: '#1E88E5', /* ... */ },
        // ... all color tokens
      },
      fontSize: {
        'xs': ['0.75rem', { lineHeight: '1rem' }],
        // ... all type scale tokens
      },
      spacing: {
        '0.5': '2px',
        '1': '4px',
        // ... all spacing tokens
      },
      borderRadius: {
        'md': '6px',
        // ... all radius tokens
      },
      boxShadow: {
        'sm': '0 1px 3px rgba(0,0,0,0.1)',
        // ... all shadow tokens
      },
      fontFamily: {
        sans: ['Inter', 'system-ui', 'sans-serif'],
        mono: ['JetBrains Mono', 'Fira Code', 'monospace'],
      },
    },
  },
};
```

---

## 15. Component States Matrix

Every interactive component must handle these states:

| State | Description | Implementation Requirement |
|---|---|---|
| **Default** | Normal resting state | Always defined |
| **Hover** | Mouse cursor over element | Required for clickable elements |
| **Focus** | Keyboard-focused element | Required for all interactive elements |
| **Active** | Being pressed/clicked | Required for buttons and interactive elements |
| **Disabled** | Non-interactive, unavailable | Required for all interactive elements |
| **Loading** | Processing, waiting for result | Required for async actions |
| **Error** | Validation or system error | Required for inputs and data displays |
| **Empty** | No data to display | Required for lists, tables, charts |
| **Overflow** | Content exceeds container | Required for text, lists, tabs |

---

## 16. File Naming and Organization

### Component File Structure

```
src/
  components/
    ui/
      Button/
        Button.tsx          # Component implementation
        Button.test.tsx     # Unit tests
        Button.stories.tsx  # Storybook stories
        index.ts            # Re-export
      Input/
        Input.tsx
        Input.test.tsx
        Input.stories.tsx
        index.ts
      ...
    pattern/
      DashboardWidget/
        DashboardWidget.tsx
        DashboardWidget.test.tsx
        index.ts
      ...
    layout/
      Sidebar/
      Header/
      PageShell/
```

### Design Token Files

```
src/
  styles/
    tokens/
      colors.css       # Color palette
      typography.css   # Type scale
      spacing.css      # Spacing scale
      shadows.css      # Elevation tokens
      animations.css   # Duration and easing tokens
      breakpoints.css  # Responsive breakpoints
      z-index.css      # Z-index scale
      radius.css       # Border radius scale
    themes/
      light.css        # Light theme overrides
      dark.css         # Dark theme overrides
    global.css         # Global styles, resets, imports
    utilities.css      # Utility classes (or Tailwind layer)
```

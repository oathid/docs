# @oathid/theme

The design tokens, the base CSS and the theme document type of OathID. The package has
no dependency on the other OathID packages.

- `@oathid/theme/tokens.css`: the design tokens as CSS custom properties with the prefix
  `--oathid-`, for light and dark modes. The dark mode applies when the system asks for
  it. The attribute `data-oathid-theme="light"` or `"dark"` selects one mode.
- `@oathid/theme/base.css`: the tokens and the base styles of the first-party UI:
  typography, spacing, focus rings and colors. The colors have a contrast of WCAG 2.2
  level AA.
- `@oathid/theme/theme-document.schema.json`: the JSON Schema of the theme document of the
  Flow API (`GET /v1/theme`).
- `applyTheme(theme, target, { mode })`: sets the tokens of a theme document as CSS
  custom properties. The default target is the document root. The default mode is the
  mode of the target (`colorMode(target)`).
- `colorMode(element)`: gives `light` or `dark`. The attribute `data-oathid-theme` of the
  element or of a parent selects the mode, else the color scheme of the system.
- The type `ThemeDocument`, generated from the OpenAPI documents.

## Light and dark colors of a theme

A theme document has the member `tokens`. It can also have the member `tokens_dark`: the
color tokens for the dark mode, with the same names as `tokens`.

- In the light mode, `applyTheme` sets all tokens of `tokens`.
- In the dark mode, `applyTheme` sets the color tokens of `tokens_dark`. A color token
  that is not in `tokens_dark` gets the dark value of OathID.
- If the theme has no `tokens_dark`, the dark colors of OathID apply in the dark mode.
- The tokens that are not colors, for example the fonts and the radius, come from
  `tokens` in the two modes.

`applyTheme` removes the color properties of the theme that do not apply in the mode. It
also removes the properties of an earlier call on the same target that do not apply in the
new call.
When the mode changes, call `applyTheme` again. The components of `@oathid/elements` do
this automatically.

The Admin API refuses a theme if a color pair does not have the contrast of WCAG 2.2
level AA. This rule applies to the light colors and to the dark colors.

## Example

```ts
import '@oathid/theme/base.css';
import { applyTheme } from '@oathid/theme';

const response = await fetch('/v1/theme?client_id=cli_sample');
const theme = await response.json();
applyTheme(theme);

// Apply the theme again when the color scheme of the system changes.
matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => applyTheme(theme));
```

## License

Apache License 2.0

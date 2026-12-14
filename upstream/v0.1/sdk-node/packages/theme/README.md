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
- `applyTheme(theme, target)`: sets the tokens of a theme document as CSS custom
  properties. The default target is the document root.
- The type `ThemeDocument`, generated from the OpenAPI documents.

## Example

```ts
import '@oathid/theme/base.css';
import { applyTheme } from '@oathid/theme';

const response = await fetch('/v1/theme?client_id=cli_sample');
applyTheme(await response.json());
```

## License

Apache License 2.0

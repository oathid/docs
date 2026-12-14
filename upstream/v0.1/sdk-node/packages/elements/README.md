# @oathid/elements

Lit web components for the OathID screens: sign-in, registration, verification and
errors. The components use only the Flow API, through `@oathid/flow`.

## Example

```html
<script type="module">
  import '@oathid/elements';
</script>
<oathid-sign-in flow="flw_01JF6R"></oathid-sign-in>
```

- One generic renderer shows the nodes `input`, `button`, `passkey` and `text` of each
  step. Thus new code is not necessary for a new flow.
- The components render into the light DOM. Thus browser autofill and passkey autofill
  operate as on a normal page.
- The theme of the client sets CSS custom properties with the prefix `--oathid-`.
- The attributes `logo`, `logo-dark` and `logo-alt` give a default logo. The logo of the
  theme of the tenant replaces it.
- Each text comes from a label key, with the English default text.
- The `oathid-complete` event occurs when the flow has a result. Cancel the event to
  stop the redirect.

## License

Apache License 2.0

# w-alert
Purpose: Alert banner web component
HTML inside: <div>, <span>, <svg>, <button>
Attributes: type (success | info | warning | error); variant (flat | tonal | outlined | text | plain | elevated Legacy contextual values still work: info | success | warning | error.); color (primary | secondary | tertiary | success | warning | error | danger | info); title (title text); text (body text); closable (if set, shows a close button); dismissible (legacy alias for closable); close-label (accessible close label); close-icon (close button text/icon fallback); icon (custom icon text, or "false" to hide the icon); icon-size (CSS length, or one of the named sizes [x-small | small | default | large | x-large] resolved through `icon-sizes`); icon-sizes (JSON array of [name, px] tuples overriding the named sizes, e.g. '[["small",12],["large",44]]'); prominent (larger icon and roomier layout); border (true | start | end | top | bottom | left | right); border-color (token color for the accent border); model-value (v-model visibility, "false" hides the alert [emits update:model-value]); hidden (hides the alert); live (assertive | polite | off. How a screen reader announces the alert: assertive [default] is role="alert", polite is role="status", off is a static notice with no live role, for messages that are already on the page when it loads); icon-set (icon registry set used to resolve `icon` [see WIcons])
Events: close
Slots: default, prepend, title, text, append, close
States: not described by DuVay; see the code and the copied tests
Keyboard: not described by DuVay; see the code and the copied tests
Accessibility: not described by DuVay; see the code and the copied tests
Tokens: set by duvay.css (this copy has no styles of its own)
Copied from: DuVay 26.46.03 (ee803f845ed091c69119826e5e8987323375e23d), src/components/alert.js

# w-skeleton
Purpose: Loading placeholder [Vuetify v-skeleton-loader parity].
HTML inside: <div>, <span>
Attributes: type (comma list of bone presets, e.g. "card", "list-item-avatar-two-line", "article, actions". Supports @n repeats ["text@3"].); boilerplate (render the shapes without the shimmer animation); loading (when a default slot is present, show the skeleton while true); color (base bone color [token or raw CSS color]); width (CSS width of the loader root); height (CSS height of the loader root); variant; lines; announce; loading-text
Events: none
Slots: default - real content; shown instead of the skeleton when not loading
States: not described by DuVay; see the code and the copied tests
Keyboard: not described by DuVay; see the code and the copied tests
Accessibility: not described by DuVay; see the code and the copied tests
Tokens: set by duvay.css (this copy has no styles of its own)
Copied from: DuVay 26.46.03 (ee803f845ed091c69119826e5e8987323375e23d), src/components/skeleton.js

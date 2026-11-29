# w-badge
Purpose: Badge / status pill web component
HTML inside: <span>
Attributes: variant; color (primary | success | danger | warning | info | secondary | tertiary); text-color (token color for badge text); content (badge bubble text); icon (badge bubble icon text / glyph); dot (renders a dot badge); dot-size (CSS length or number for dot badges); max (caps numeric content as "max+"); active (false hides only the badge bubble); model-value (Vuetify alias for active, false hides the badge bubble); inline (renders as an inline badge instead of wrapping content); floating (offsets the badge outside wrapped content); location (top-end | top-start | bottom-end | bottom-start); offset-x (extra badge offset); offset-y; bordered (adds a surface outline around the badge); rounded (true | pill | sm | md | lg | xl | 0 | none); label (aria label text, or boolean uppercase label styling); transition (entry transition for the bubble: fade | scale | slide-y, or false/none to disable it)
Events: none
Slots: default - wrapped content, or inline badge text when content is omitted; badge   - custom badge bubble content
States: not described by DuVay; see the code and the copied tests
Keyboard: not described by DuVay; see the code and the copied tests
Accessibility: not described by DuVay; see the code and the copied tests
Tokens: set by duvay.css (this copy has no styles of its own)
Copied from: DuVay 26.46.03 (ee803f845ed091c69119826e5e8987323375e23d), src/components/badge.js

# w-avatar
Purpose: Avatar / user initials or image web component
HTML inside: <span>, <img>
Attributes: src (image URL); image (image URL); alt (alt text for image or text fallback); size (x-small | small | default | large | x-large | xs | sm | md | lg | xl | CSS length); initials (text fallback when no image/icon/default slot is set); text (text fallback when no image/icon/default slot is set); icon (icon text/glyph fallback); variant (flat | tonal | outlined | text | plain | elevated); color (primary | secondary | tertiary | success | warning | error | danger | info); badge (true, color name, or status dot color); badge-color (primary | success | warning | error | danger | info); badge-content (text inside the badge); badge-location (top-end | top-start | bottom-end | bottom-start); badge-floating (offset badge outside the avatar edge); badge-dot; status (presence dot: online | away | idle | busy | dnd [do not disturb] | offline. The dot has its own shape per state [idle and offline are rings, dnd has a bar], so colour is not the only cue.); status-label (overrides the spoken presence ["Online", "Away", ...]); start; end; rounded; border; tile; density; elevation
Events: none
Slots: default - custom avatar content; badge   - custom badge content
States: not described by DuVay; see the code and the copied tests
Keyboard: not described by DuVay; see the code and the copied tests
Accessibility: not described by DuVay; see the code and the copied tests
Tokens: set by duvay.css (this copy has no styles of its own)
Copied from: DuVay 26.46.03 (ee803f845ed091c69119826e5e8987323375e23d), src/components/avatar.js

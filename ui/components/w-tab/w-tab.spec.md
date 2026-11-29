# w-tab
Purpose: Individual tab button for use inside <w-tabs>
HTML inside: <span>
Attributes: value (identifier value for this tab); active (whether this tab is selected); disabled (disables the tab); stacked (stack icon above label [column layout]); href (render a link tab [<a>] instead of a <button>); ripple (opt-in press-ripple visual [off by default]); text (label text [alternative to slotted content]); fixed (equal-width tab capped at --w-tab-max-width, centred); slim (reduce the horizontal padding); size (x-small | small | default | large | x-large, or a length); variant (flat | text | elevated | tonal | outlined | plain); prepend-icon (icon rendered before the label); append-icon (icon rendered after the label); icon (bare [round icon tab] or a glyph name, which also becomes the leading icon); icon-set (icon set for the icon attributes); direction (horizontal [default] | vertical [usually propagated from <w-tabs>]); inset (the active indicator takes the full tab height); spaced (start | end | both, pushes prepend/append to the edges); selected-class (extra class applied while this tab is active); hide-slider (boolean, remove the active indicator entirely); slider-color (palette token name for the indicator [e.g. `primary`]); slider-transition (shift | grow | fade); slider-transition-duration (ms number or any CSS duration); nav (render a plain link [no tab role], set by <w-tabs nav>); aria-label (name of the tablist [or nav]); aria-labelledby (name of the tablist [or nav]); aria-describedby; aria-controls
Events: none
Slots: default - tab label content (icon + text, etc.)
States: not described by DuVay; see the code and the copied tests
Keyboard: not described by DuVay; see the code and the copied tests
Accessibility: not described by DuVay; see the code and the copied tests
Tokens: set by duvay.css (this copy has no styles of its own)
Copied from: DuVay 26.46.03 (ee803f845ed091c69119826e5e8987323375e23d), src/components/tab.js

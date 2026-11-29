# w-banner
Purpose: Vuetify-style banner: a prominent message surface with an
HTML inside: <div>, <span>, <img>
Attributes: text (banner message text [or use the default slot / text slot]); icon (leading icon glyph/text); avatar (leading avatar image URL); lines (one | two | three [clamps the text and sets min-height]); sticky (pins the banner to the top of its scroll container); mobile (stacks the actions below the text [alias: stacked]); stacked (stacks the actions below the text); color (token color for the leading icon accent); bg-color (token color for the banner surface [primary | success | …] rounded / border / elevation / density — common surface props); mobile-breakpoint (px width, or xs|sm|md|lg|xl|xxl, below which the banner stacks automatically, it restacks as the viewport crosses it); label (accessible name of the banner region [default "Banner"]); live (polite | assertive: announce the banner as role="status" or role="alert" instead of a named region); icon-set (icon registry set used to resolve `icon` [see WIcons])
Events: none
Slots: default / text - banner message; prepend        - custom leading media (overrides icon/avatar); actions        - trailing action buttons
States: not described by DuVay; see the code and the copied tests
Keyboard: not described by DuVay; see the code and the copied tests
Accessibility: not described by DuVay; see the code and the copied tests
Tokens: set by duvay.css (this copy has no styles of its own)
Copied from: DuVay 26.46.03 (ee803f845ed091c69119826e5e8987323375e23d), src/components/banner.js

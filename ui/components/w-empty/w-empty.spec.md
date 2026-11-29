# w-empty
Purpose: Empty state web component [Vuetify v-empty-state parity]
HTML inside: <svg>, <div>, <img>, <p>
Attributes: headline (large display text [e.g. "404"] shown above the media); title (bold title text); text (body description text); subtitle (legacy alias for text); icon (icon glyph/text for the media slot); image (image URL for the media slot [overrides icon]); size (CSS length / number for the icon or image); color (token color for the icon / headline accent); bg-color (token color for the empty-state surface); justify (start | center | end [alignment, default center]); action-text (label for a built-in action button); href (turns the action button into a link); text-width (max width [CSS length / number] of the title + text block); heading-level (1-6 [default 2]: the title is a real heading element [<h2> by default] at this level, "none" keeps it a plain paragraph. A slotted title that is already a heading element keeps its own level.); icon-set (icon registry set used to resolve `icon` [see WIcons])
Events: click:action - fired when the built-in action button is activated
Slots: media   - custom icon / illustration (also the default slot); default - custom illustration (legacy; same as media); headline, title, text - override the matching attribute; actions - action buttons (legacy alias: action)
States: not described by DuVay; see the code and the copied tests
Keyboard: not described by DuVay; see the code and the copied tests
Accessibility: not described by DuVay; see the code and the copied tests
Tokens: set by duvay.css (this copy has no styles of its own)
Copied from: DuVay 26.46.03 (ee803f845ed091c69119826e5e8987323375e23d), src/components/empty.js

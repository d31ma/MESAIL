# w-bottom-navigation
Purpose: DuVay component module
HTML inside: <nav>
Attributes: value (the currently active item value [comma list when `multiple`]); color (palette token for active item color [e.g. primary]); bg-color (palette token for background color); grow (boolean, items fill equal width); mode (shift [active item label shifts up, inactive labels hide]); density (comfortable | compact); elevation (0..N shadow level); height (explicit height [number or CSS value]); multiple (allow more than one selected item); max (maximum number of selections [multiple mode]); mandatory (true: keep at least one selected, "force": also select the first initially); selected-class (extra class added to selected item hosts); active (visibility switch, `active="false"` slides the bar away); absolute (boolean, pin to the bottom of the offset parent); name (layout registration name [mirrored to data-name]); order (layout order within its flex/grid parent); label (accessible name of the navigation landmark [default "Bottom navigation"]); aria-label (accessible name, wins over label); aria-labelledby (id of the element that names the landmark, wins over both)
Events: change - fires when the selection changes (detail: { value })
Slots: default
States: not described by DuVay; see the code and the copied tests
Keyboard: not described by DuVay; see the code and the copied tests
Accessibility: not described by DuVay; see the code and the copied tests
Tokens: set by duvay.css (this copy has no styles of its own)
Copied from: DuVay 26.46.03 (ee803f845ed091c69119826e5e8987323375e23d), src/components/bottom-navigation.js

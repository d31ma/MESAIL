# w-bottom-nav-item
Purpose: DuVay component module
HTML inside: <span>
Attributes: value (unique identifier for this item [required for active management]); href (URL for link behavior); icon (icon name, resolved through WIcons [default `text` set prints it as text, `set:name` or `icon-set` picks a registered set]); icon-set (WIcons set for `icon` [e.g. mdi], empty uses the default set); label (text label); active (boolean, marks as active); disabled (boolean, disables the item); color (palette token for active color override)
Events: none
Slots: default
States: not described by DuVay; see the code and the copied tests
Keyboard: not described by DuVay; see the code and the copied tests
Accessibility: not described by DuVay; see the code and the copied tests
Tokens: set by duvay.css (this copy has no styles of its own)
Copied from: DuVay 26.46.03 (ee803f845ed091c69119826e5e8987323375e23d), src/components/bottom-nav-item.js

## Why

In issue #27, the tag menu stops drawing after the eighth entry. Moving farther down hides the arrow, so Space can toggle an invisible tag. The priority menu has the same defect.

## What changes

Keep the selected row visible in both menus as the cursor moves and the terminal resizes. Preserve the existing keys, filter order and toggle behavior.

## Impact

This fix covers the tdx-cli terminal layout and its tests. It leaves Markdown files and filter matching unchanged.

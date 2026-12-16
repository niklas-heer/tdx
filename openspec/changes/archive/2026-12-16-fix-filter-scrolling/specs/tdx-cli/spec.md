## ADDED Requirements

### Requirement: Visible filter selection
The tag and priority menus SHALL keep the selected option visible during navigation and resizing. Toggling SHALL apply to the option marked by the cursor.

#### Scenario: Navigate past the eighth option
- **WHEN** a user moves to the tenth option in a menu with ten options
- **THEN** the cursor SHALL mark the tenth option
- **AND** pressing Space SHALL toggle that option

#### Scenario: Resize an open filter menu
- **WHEN** fewer rows fit after a resize
- **THEN** the menu SHALL keep the selected option in view without changing the selection

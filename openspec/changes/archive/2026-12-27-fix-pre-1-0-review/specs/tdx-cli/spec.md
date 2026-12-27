## ADDED Requirements

### Requirement: Hashtag recognition
A tag SHALL be `#` followed by letters, marks or digits of any script, `-` or `_`. A `#` that follows a letter, a digit, a backtick or web-address punctuation SHALL NOT start a tag. Listing, filtering, JSON output and highlighting SHALL use the same rule.

#### Scenario: Tag with non-ASCII letters
- **WHEN** a task contains `#größe`
- **THEN** its tag SHALL be `größe`

#### Scenario: Address with a fragment
- **WHEN** a task contains `https://example.com/page#part` or `C#`
- **THEN** neither SHALL add a tag

### Requirement: Selection stays on a visible task
Choosing a tag, priority or due-date filter SHALL move the cursor to a visible task when the filter hides the selected one. Reloading an externally changed file SHALL keep the cursor on the selected task when that task still exists.

#### Scenario: Filter hides the selected task
- **WHEN** a user chooses a filter that hides the selected task
- **THEN** the next key SHALL act on a visible task

#### Scenario: Another program adds a task above the cursor
- **WHEN** the file reloads with a new task above the selected one
- **THEN** the cursor SHALL stay on the same task

### Requirement: Counts before movement keys
A number typed before a movement key SHALL accept every digit and SHALL stop at the end of the list when it is larger than the list.

#### Scenario: Count with a zero
- **WHEN** a user types `10j`
- **THEN** the cursor SHALL move ten tasks down

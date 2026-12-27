## ADDED Requirements

### Requirement: Hashtag recognition
A tag SHALL be `#` followed by letters, marks or digits of any script, `-` or `_`. A `#` inside a code span, a link destination or a web address, or directly after a letter, mark, digit or web-address punctuation, SHALL NOT start a tag. Code spans and links SHALL be recognized by the rules of CommonMark, also when they nest. Listing, filtering, JSON output and highlighting SHALL use the same rule.

#### Scenario: Tag with non-ASCII letters
- **WHEN** a task contains `#größe`
- **THEN** its tag SHALL be `größe`

#### Scenario: Address with a fragment
- **WHEN** a task contains `https://example.com/page#part` or `C#`
- **THEN** neither SHALL add a tag

### Requirement: Selection stays on a visible task
Setting or clearing a filter, editing, sorting and deleting SHALL leave the cursor on a visible task when one exists. Reloading a changed file, automatically or with `:reload`, SHALL keep the cursor on the selected task, telling equal tasks apart by their section and parent, also when another task was renamed or added in the same change. Every key SHALL act on the task that the cursor marks.

#### Scenario: Filter hides the selected task
- **WHEN** a user chooses a filter that hides the selected task
- **THEN** the next key SHALL act on a visible task

#### Scenario: Another program adds a task above the cursor
- **WHEN** the file reloads with a new task above the selected one
- **THEN** the cursor SHALL stay on the same task

#### Scenario: Equal tasks in two sections
- **WHEN** the selected `Pay` task under Work is renamed by another program while Home has a `Pay` task too
- **THEN** the cursor SHALL stay on the renamed task under Work

### Requirement: Frontmatter settings are independent
An unknown frontmatter key or an invalid value SHALL NOT switch off the other settings. `manual-save` SHALL be accepted as the newer name of `read-only` and SHALL win when both are set. If the value of either is unclear, the file SHALL be protected. Protection SHALL also hold when another line of the frontmatter is invalid. When the file changes while it is open, the settings that changed SHALL apply at once. Undoing a restored version that changed the protection SHALL turn on manual save instead of writing. Opening another file SHALL apply that file's own protection or the default.

#### Scenario: Frontmatter shared with another program
- **WHEN** a file sets `title: Plan` and `read-only: true`
- **THEN** CLI commands SHALL refuse to change the file

### Requirement: Counts before movement keys
A number typed before a movement key SHALL accept every digit and SHALL stop at the end of the list when it is larger than the list.

#### Scenario: Count with a zero
- **WHEN** a user types `10j`
- **THEN** the cursor SHALL move ten tasks down

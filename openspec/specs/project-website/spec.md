# project-website Specification

## Purpose
Let visitors try tdx before installing it and see exactly how each action changes a Markdown file.

## Requirements
### Requirement: Interactive terminal demo
The website SHALL show at `/#demo` a terminal with tdx's default theme, symbols, status bar and shortcuts beside the Markdown file it edits. A visitor SHALL be able to move, check and uncheck tasks, filter by tag, priority and due date, and undo, by keyboard and by touch, without installing anything.

#### Scenario: Visitor checks a task
- **WHEN** a visitor selects a task and presses Space or Enter, or taps it
- **THEN** the terminal SHALL show the task's new state as tdx does
- **AND** the matching line in the file SHALL change between `- [ ]` and `- [x]` while every other line stays the same

#### Scenario: Visitor filters tasks
- **WHEN** a visitor chooses a tag, priority or due-date filter with `t`, `p` or `D`
- **THEN** the terminal SHALL show only matching tasks and name the filter in its status bar
- **AND** the file SHALL stay the same

#### Scenario: Visitor undoes a change or starts over
- **WHEN** a visitor presses `u`
- **THEN** the file and the terminal SHALL return to the state before the last change
- **WHEN** a visitor chooses Start over
- **THEN** the sample file, selection and filters SHALL return to their first state

#### Scenario: Key outside the demo
- **WHEN** a visitor presses a tdx shortcut that the demo does not offer
- **THEN** the page SHALL say what the key does in tdx and change nothing

### Requirement: Accessible responsive page
The website SHALL work from 320 pixels wide, in light and dark color schemes and with reduced motion. Keyboard focus SHALL be visible and SHALL be able to leave the terminal with Tab. Changes in the demo SHALL be announced to assistive technology.

#### Scenario: Keyboard visitor leaves the demo
- **WHEN** the terminal has focus and the visitor presses Tab or Shift+Tab
- **THEN** focus SHALL move to the next or previous control

#### Scenario: Phone visitor
- **WHEN** the page is 320 pixels wide
- **THEN** no content SHALL require horizontal page scrolling
- **AND** every demo action SHALL have a touch control

### Requirement: Project links and installation
The website SHALL offer the installation commands, the GitHub repository, the video https://youtu.be/Z2-yN1zXzK4 and a link back to https://nheer.io/?v=1. The shown version SHALL come from `tdx.toml`.

#### Scenario: Visitor installs tdx
- **WHEN** a visitor copies an installation command
- **THEN** the complete command SHALL be on the clipboard, or be selected when the clipboard is unavailable

### Requirement: Private daily totals
The website SHALL count only the fixed actions `view`, `toggle`, `filter`, `undo`, `install`, `github` and `video`, each at most once per page load. It SHALL NOT send free text, page addresses, cookies or visitor identifiers, and it SHALL explain the counting on the page.

#### Scenario: Visitor asks not to be tracked
- **WHEN** Do Not Track or Global Privacy Control is on, or the browser is automated
- **THEN** the page SHALL send no counting requests
- **AND** the Worker SHALL record nothing if such a request arrives anyway

#### Scenario: Request outside the contract
- **WHEN** a request has an unknown action, a query, a body, another origin or another method
- **THEN** the Worker SHALL NOT call the counter service

#### Scenario: Counting is unavailable
- **WHEN** the rate limiter or the counter service fails or refuses
- **THEN** the page and every link and demo action SHALL keep working

### Requirement: Changelog
The website SHALL list every release once at `/changelog`, newest first, with a stable `#vX.Y.Z` anchor and a link to its full notes when they exist. It SHALL mark what to read before upgrading. The page SHALL work without JavaScript and SHALL send no counting requests. The build SHALL fail when the newest entry differs from the version in `tdx.toml`, or when versions or dates are out of order.

#### Scenario: Visitor has an older version
- **WHEN** a visitor chooses the version they have
- **THEN** the page SHALL mark every newer change and link the upgrade notes in between

#### Scenario: Release without a changelog entry
- **WHEN** `tdx.toml` has a version that the changelog does not start with
- **THEN** the website build SHALL fail and name the missing version

### Requirement: Static deployment
The website SHALL be published as static assets by a Cloudflare Worker named `tdx` on the custom domain `tdx.nheer.io` with `workers.dev` and preview addresses disabled. The private counter Worker's name SHALL be supplied at deploy time and SHALL NOT be committed.

#### Scenario: Maintainer deploys without the counter name
- **WHEN** `COUNTER_SERVICE` is missing or is not a Worker name
- **THEN** writing the production configuration SHALL fail before anything is deployed

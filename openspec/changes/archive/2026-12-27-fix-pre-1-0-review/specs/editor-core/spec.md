## ADDED Requirements

### Requirement: Undo changes the document
One undo key press in the TUI SHALL restore the latest earlier state that differs from the current document. When no such state exists, the TUI SHALL leave the document unchanged.

#### Scenario: Undo after an edit that changed nothing
- **WHEN** a user completes a task, presses an indent key that has no effect, and then undoes
- **THEN** the first undo SHALL restore the unfinished task

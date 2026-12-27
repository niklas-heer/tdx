## ADDED Requirements

### Requirement: Changelog
The website SHALL list every release once at `/changelog`, newest first, with a stable `#vX.Y.Z` anchor and a link to its full notes when they exist. It SHALL mark what to read before upgrading. The page SHALL work without JavaScript and SHALL send no counting requests. The build SHALL fail when the newest entry differs from the version in `tdx.toml`, or when versions or dates are out of order.

#### Scenario: Visitor has an older version
- **WHEN** a visitor chooses the version they have
- **THEN** the page SHALL mark every newer change and link the upgrade notes in between

#### Scenario: Release without a changelog entry
- **WHEN** `tdx.toml` has a version that the changelog does not start with
- **THEN** the website build SHALL fail and name the missing version

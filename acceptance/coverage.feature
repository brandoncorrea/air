Ability: Say when air can't vouch for an answer

  Safety Rule: unknown is never empty. A search outside coverage, or one that depends on a
  source that is stale or never loaded, gets an error, never an answer as if no airspace
  were there.

  The owner approved these on 2026-12-23. Of COVERAGE-1, FRESH-1, FRESH-2 and FRESH-3:
  "I approve all 4". Of a search partly outside coverage: "Refuse it". Of a maximum age set
  too long: "yes refuse to start".

  @any-host
  Scenario: COVERAGE-1 A search outside coverage is refused
    When someone searches for airspace over Toronto
    Then the search is refused as outside coverage

  @any-host
  Scenario: COVERAGE-2 A search partly outside coverage is refused whole
    When someone searches for airspace across the border between Detroit and Windsor
    Then the search is refused as partly outside coverage
    And no airspace is returned for the part inside it

  Scenario: FRESH-1 A source that never loaded is an error, not an empty answer
    Given a source has never loaded
    When someone searches for airspace that depends on it
    Then the answer is an error that names the source as never loaded
    And the report of sources shows it as never loaded

  Scenario: FRESH-2 A stale source is an error, not an empty answer
    Given a source has gone stale
    When someone searches for airspace that depends on it
    Then the answer is an error that names the source as stale
    And the report of sources shows it as stale

  @any-host
  Scenario: FRESH-3 Every answer says how current its sources are
    When someone searches an area that holds airspace and an area that holds none
    Then each answer names every source it drew on
    And each answer gives that source's edition or effective date, and when air loaded it

  Scenario: FRESH-4 Air refuses to start with a maximum age set too long
    Given a source's maximum age is set longer than the longest air allows for it
    When air starts
    Then it refuses to start
    And it names the source and the longest maximum age allowed

Ability: Show when air can't vouch for an answer

  Safety Rule: unknown is never empty. The page never lets a person take what air doesn't
  know for clear airspace.

  The owner approved these on 2026-12-23: "Yes I approve". They were offered a blank map
  whenever a source is bad, and chose to keep showing the airspace air can vouch for,
  beside the warning.

  Scenario: UI-COVERAGE-1 A refused search never looks like clear airspace
    When a person searches an area that is not wholly inside coverage
    Then the page says the area is outside coverage
    And it shows no result for the search

  Scenario: UI-FRESH-1 The page says what a stale source leaves unknown
    Given the source of temporary flight restrictions is stale, and every other source is fresh
    When a person searches an area
    Then the page says temporary flight restrictions are unknown because their data is out of date
    And it says so until that source is fresh again
    And the map still shows the other kinds of airspace

  Scenario: UI-FRESH-2 The page says what a source that never loaded leaves unknown
    Given the source of temporary flight restrictions has never loaded, and every other source is fresh
    When a person searches an area
    Then the page says temporary flight restrictions are unknown because their data never loaded
    And it says so until that source is fresh
    And the map still shows the other kinds of airspace

  Scenario: UI-FRESH-3 A person can see how current each source is
    Given one source is fresh, one is stale and one has never loaded
    When a person opens the report of sources from the page
    Then it shows how current the fresh source is
    And it shows the others as stale and as never loaded

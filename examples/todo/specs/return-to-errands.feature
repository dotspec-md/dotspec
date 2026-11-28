Feature: Return to the same personal list between visits

  Scenario: Pick up the parcel errand after a restart
    Given my open list contains "Return the library books" and "Mail the parcel"
    And I complete "Return the library books"
    When I reopen the service with the same database
    Then Open contains only "Mail the parcel"
    And Completed contains only "Return the library books"
    When I reopen "Return the library books"
    Then both errands appear in Open

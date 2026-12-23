Feature: Todo Management & Rate Limiting
  As an authenticated user
  I want to create, view, update, and delete my todo items
  So that I can manage my tasks securely

  Background:
    Given a registered user "alice@example.com" with password "password123"
    And "alice@example.com" is logged in with a valid JWT token

  Scenario: Reject unauthenticated access to todos
    Given I have no Authorization header
    When I send a GET request to "/v1/todos"
    Then the response status should be 401
    And the error code should be "unauthorized"

  Scenario: Create a new todo successfully
    When I send an authenticated POST request to "/v1/todos" with JSON:
      """
      {
        "title": "Learn go-kit layers",
        "description": "Understand transport, endpoint, service, and store"
      }
      """
    Then the response status should be 201
    And the response JSON should contain field "id"
    And the response JSON field "title" should be "Learn go-kit layers"
    And the response JSON field "status" should be "pending"

  Scenario: Fail to create a todo with empty title
    When I send an authenticated POST request to "/v1/todos" with JSON:
      """
      {
        "title": "   "
      }
      """
    Then the response status should be 400
    And the error code should be "validation_error"

  Scenario: Get a todo by ID
    Given the user has a todo titled "Write Gherkin tests"
    When I send an authenticated GET request to that todo's URL
    Then the response status should be 200
    And the response JSON field "title" should be "Write Gherkin tests"

  Scenario: Return 404 when getting a non-existent todo
    When I send an authenticated GET request to "/v1/todos/non-existent-id"
    Then the response status should be 404
    And the error code should be "todo_not_found"

  Scenario: List only the authenticated user's todos
    Given the user has a todo titled "Alice task 1"
    And another user "bob@example.com" has a todo titled "Bob secret task"
    When I send an authenticated GET request to "/v1/todos"
    Then the response status should be 200
    And the response list should contain "Alice task 1"
    And the response list should not contain "Bob secret task"

  Scenario: Prevent user from accessing another user's todo
    Given another user "bob@example.com" has a todo titled "Bob private task"
    When "alice@example.com" sends an authenticated GET request to Bob's todo URL
    Then the response status should be 404
    And the error code should be "todo_not_found"

  Scenario: Update a todo's title and status
    Given the user has a todo titled "Draft OpenAPI spec"
    When I send an authenticated PATCH request to that todo's URL with JSON:
      """
      {
        "title": "Finalize OpenAPI spec",
        "status": "completed"
      }
      """
    Then the response status should be 200
    And the response JSON field "title" should be "Finalize OpenAPI spec"
    And the response JSON field "status" should be "completed"

  Scenario: Fail to update a todo with invalid status
    Given the user has a todo titled "Draft OpenAPI spec"
    When I send an authenticated PATCH request to that todo's URL with JSON:
      """
      {
        "status": "invalid_status"
      }
      """
    Then the response status should be 400
    And the error code should be "validation_error"

  Scenario: Delete a todo successfully
    Given the user has a todo titled "Temporary task"
    When I send an authenticated DELETE request to that todo's URL
    Then the response status should be 204
    When I send an authenticated GET request to that todo's URL
    Then the response status should be 404

  Scenario: Enforce distributed rate limiting via Valkey
    When the user exceeds the configured rate limit within one window
    Then the response status should be 429
    And the response should include header "Retry-After"
    And the error code should be "rate_limited"

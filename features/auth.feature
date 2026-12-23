Feature: User Authentication
  As a user of the Todo application
  I want to register and log in
  So that I can obtain a JWT token to securely access my todos

  Scenario: Register a new user successfully
    When I send a POST request to "/v1/auth/register" with JSON:
      """
      {
        "email": "alice@example.com",
        "password": "password123"
      }
      """
    Then the response status should be 201
    And the response JSON should contain field "id"
    And the response JSON field "email" should be "alice@example.com"
    And the response JSON should not contain field "password"
    And the response JSON should not contain field "password_hash"

  Scenario: Fail to register with an already existing email
    Given a user is already registered with email "alice@example.com" and password "password123"
    When I send a POST request to "/v1/auth/register" with JSON:
      """
      {
        "email": "alice@example.com",
        "password": "password123"
      }
      """
    Then the response status should be 409
    And the error code should be "email_already_exists"

  Scenario: Fail to register with invalid email or short password
    When I send a POST request to "/v1/auth/register" with JSON:
      """
      {
        "email": "not-an-email",
        "password": "123"
      }
      """
    Then the response status should be 400
    And the error code should be "validation_error"

  Scenario: Log in successfully with valid credentials
    Given a user is already registered with email "bob@example.com" and password "password123"
    When I send a POST request to "/v1/auth/login" with JSON:
      """
      {
        "email": "bob@example.com",
        "password": "password123"
      }
      """
    Then the response status should be 200
    And the response JSON should contain a non-empty "access_token"
    And the response JSON field "token_type" should be "Bearer"

  Scenario: Fail to log in with wrong password
    Given a user is already registered with email "bob@example.com" and password "password123"
    When I send a POST request to "/v1/auth/login" with JSON:
      """
      {
        "email": "bob@example.com",
        "password": "wrongpassword"
      }
      """
    Then the response status should be 401
    And the error code should be "invalid_credentials"

  Scenario: Auth service health check
    When I send a GET request to "/health"
    Then the response status should be 200

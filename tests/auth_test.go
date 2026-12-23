package tests

import "testing"

// Scenarios of features/auth.feature.

func TestRegisterANewUserSuccessfully(t *testing.T) {
	email := newEmail("alice")
	res := send(t, "POST", authURL+"/v1/auth/register", "", credentials(email, password))

	wantStatus(t, res, 201)
	body := object(t, res)
	nonEmptyField(t, body, "id")
	wantField(t, body, "email", email)
	for _, name := range []string{"password", "password_hash"} {
		if _, found := body[name]; found {
			t.Errorf("the response contains the field %q", name)
		}
	}
}

func TestFailToRegisterWithAnAlreadyExistingEmail(t *testing.T) {
	email := newEmail("alice")
	register(t, email)

	res := send(t, "POST", authURL+"/v1/auth/register", "", credentials(email, password))

	wantError(t, res, 409, "email_already_exists")
}

func TestFailToRegisterWithInvalidEmailOrShortPassword(t *testing.T) {
	res := send(t, "POST", authURL+"/v1/auth/register", "", credentials("not-an-email", "123"))

	wantError(t, res, 400, "validation_error")
}

func TestLogInSuccessfullyWithValidCredentials(t *testing.T) {
	email := newEmail("bob")
	register(t, email)

	res := send(t, "POST", authURL+"/v1/auth/login", "", credentials(email, password))

	wantStatus(t, res, 200)
	body := object(t, res)
	nonEmptyField(t, body, "access_token")
	wantField(t, body, "token_type", "Bearer")
}

func TestFailToLogInWithWrongPassword(t *testing.T) {
	email := newEmail("bob")
	register(t, email)

	res := send(t, "POST", authURL+"/v1/auth/login", "", credentials(email, "wrongpassword"))

	wantError(t, res, 401, "invalid_credentials")
}

func TestAuthServiceHealthCheck(t *testing.T) {
	wantStatus(t, send(t, "GET", authURL+"/health", "", ""), 200)
}

package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheLoginPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
}

func TestTheRegisterPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/register").AssertOK().AssertInertia("Auth/Register")
}

func TestUsersCanRegister(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Jane Doe"},
		"email":                 {"Jane@Example.com"},
		"password":              {"secret-password"},
		"password_confirmation": {"secret-password"},
	}).
		AssertRedirect("/posts").
		AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"name": "Jane Doe", "email": "jane@example.com"})

	client.Get("/posts").AssertProp("can.create", true)
}

func TestRegistrationRequiresAConfirmedPasswordAndUniqueEmail(t *testing.T) {
	client := tests.New(t)
	existing := client.Create(factories.User)

	client.From("/register").Post("/register", url.Values{
		"name":                  {"Jane Doe"},
		"email":                 {existing.Email},
		"password":              {"secret-password"},
		"password_confirmation": {"different-password"},
	}).
		AssertRedirectBackWithErrors("email", "password").
		AssertGuest()

	client.AssertDatabaseCount("users", 1)
}

func TestUsersCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/posts").
		AssertAuthenticatedAs(&user)
}

func TestUsersCannotLogInWithAWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).
		AssertRedirectBackWithErrors("email").
		AssertGuest()
}

func TestLoggedInUsersAreRedirectedAwayFromTheLoginPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/login").AssertRedirect("/")
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticated()

	client.Post("/logout", url.Values{}).
		AssertRedirect("/posts").
		AssertGuest()
}

func TestTheLoggedInUserIsSharedWithPages(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(user *models.User) { user.Name = "Jane Doe" })

	client.Get("/posts").AssertProp("auth.user", nil)
	client.ActingAs(&user).Get("/posts").AssertProp("auth.user.name", "Jane Doe")
}

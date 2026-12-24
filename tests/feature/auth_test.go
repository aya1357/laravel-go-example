package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestGuestsCanRegister(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"たろう"},
		"email":                 {"Taro@example.com"},
		"password":              {"password"},
		"password_confirmation": {"password"},
	}).AssertRedirect("/dashboard").AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"name": "たろう", "email": "taro@example.com"})
	client.AssertDatabaseMissing("users", db.Values{"password": "password"})
}

func TestRegistrationRejectsBadInput(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/register").Post("/register", url.Values{
		"name":                  {""},
		"email":                 {user.Email},
		"password":              {"password"},
		"password_confirmation": {"different"},
	}).AssertRedirectBackWithErrors("name", "email", "password").AssertGuest()

	client.AssertDatabaseCount("users", 1)
}

func TestUsersCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)
}

func TestWrongPasswordsAreRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
		AssertRedirectBackWithErrors("email").
		AssertGuest()
}

func TestTooManyLoginAttemptsAreBlocked(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).AssertInvalid("email")
	}

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "まちがえすぎです。").
		AssertGuest()
}

func TestGuestsCannotSeeTheDashboard(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestUsersSeeTheirDashboard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("name", user.Name)
}

func TestLoggedInUsersSkipTheLoginPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/login").AssertRedirect("/dashboard")
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticated()
	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
}

func TestAuthErrorsFollowTheBrowsersLanguage(t *testing.T) {
	cases := []struct {
		name, header              string
		required, failed, tooMany string
	}{
		{"Japanese", "ja,en;q=0.8", "メールアドレスを入力してください。", "メールアドレスかパスワードがちがいます。", "秒待ってください。"},
		{"English", "en-US,en;q=0.9", "Please enter your email address.", "The email address or password is incorrect.", "Too many attempts."},
		{"French falls back to English", "fr", "Please enter your email address.", "The email address or password is incorrect.", "Too many attempts."},
		{"Korean falls back to Japanese", "ko", "メールアドレスを入力してください。", "メールアドレスかパスワードがちがいます。", "秒待ってください。"},
		{"no header", "", "メールアドレスを入力してください。", "メールアドレスかパスワードがちがいます。", "秒待ってください。"},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			client := tests.New(t).WithHeader("Accept-Language", tt.header)
			user := client.Create(factories.User)
			wrong := url.Values{"email": {user.Email}, "password": {"wrong"}}

			client.Post("/login", nil).AssertInvalidMessage("email", tt.required)
			client.Post("/register", nil).AssertInvalidMessage("email", tt.required)

			for range 5 {
				client.Post("/login", wrong).AssertInvalidMessage("email", tt.failed)
			}
			client.Post("/login", wrong).AssertInvalidMessage("email", tt.tooMany)
		})
	}
}

func TestSuccessfulLoginsClearFailedAttempts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 4 {
		client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).AssertGuest()
	}
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticated()
	client.Post("/logout", nil)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
		AssertInvalidMessage("email", "メールアドレスかパスワードがちがいます。")
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticated()
}

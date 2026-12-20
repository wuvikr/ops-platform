package feature_test

import (
	"net/url"
	"testing"
	"time"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestLoginSucceedsWithValidCredentials(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/").
		AssertAuthenticatedAs(&user)

	client.Get("/").AssertOK()
}

func TestLoginNormalizesEmailBeforeAuthenticating(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(user *models.User) {
		user.Email = "mixed.case@example.com"
	})

	client.Post("/login", url.Values{"email": {"Mixed.Case@Example.com"}, "password": {"password"}}).
		AssertRedirect("/").
		AssertAuthenticatedAs(&user)
}

func TestLoginRejectsWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).
		AssertRedirect("/login").
		AssertInvalid("email").
		AssertValid("password").
		AssertGuest()

	client.Get("/").AssertRedirect("/login")
}

func TestLoginRejectsUnknownEmail(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User)

	client.From("/login").Post("/login", url.Values{"email": {"nobody@example.com"}, "password": {"password"}}).
		AssertRedirect("/login").
		AssertInvalid("email").
		AssertValid("password").
		AssertGuest()
}

func TestLoginValidatesEmailAndPassword(t *testing.T) {
	t.Run("missing both fields", func(t *testing.T) {
		client := tests.New(t)

		client.From("/login").Post("/login", nil).
			AssertRedirect("/login").
			AssertInvalid("email", "password").
			AssertInvalidMessage("email", "请输入邮箱。").
			AssertInvalidMessage("password", "请输入密码。").
			AssertGuest()
	})

	t.Run("invalid email format", func(t *testing.T) {
		client := tests.New(t)

		client.From("/login").Post("/login", url.Values{"email": {"not-an-email"}, "password": {"password"}}).
			AssertRedirect("/login").
			AssertInvalid("email").
			AssertInvalidMessage("email", "邮箱格式不正确。").
			AssertValid("password").
			AssertSessionHasInput("email", "not-an-email").
			AssertGuest()
	})

	t.Run("missing password", func(t *testing.T) {
		client := tests.New(t)

		client.From("/login").Post("/login", url.Values{"email": {"someone@example.com"}}).
			AssertRedirect("/login").
			AssertInvalid("password").
			AssertInvalidMessage("password", "请输入密码。").
			AssertValid("email").
			AssertGuest()
	})
}

func TestLogoutLogsUserOutAndRedirectsToLogin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
		"remember": {"on"},
	}).AssertRedirect("/").
		AssertAuthenticatedAs(&user).
		AssertCookiePresent("remember_web")

	client.Post("/logout", nil).
		AssertRedirect("/login").
		AssertGuest().
		AssertCookieExpired("remember_web").
		AssertSessionHas("inertia.clear_history", true)

	client.Get("/").AssertRedirect("/login")
}

func TestGuestsAreRedirectedFromProtectedHome(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertRedirect("/login").
		AssertOK()
}

func TestGuestsGetUnauthorizedForJSONRequests(t *testing.T) {
	client := tests.New(t)

	client.WithHeader("Accept", "application/json").Get("/").AssertUnauthorized()
}

func TestAuthenticatedUsersAreRedirectedAwayFromLogin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertAuthenticatedAs(&user)

	client.Get("/login").AssertRedirect("/")
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/")
}

func TestRememberMeSetsRememberCookie(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
		"remember": {"on"},
	}).AssertRedirect("/").
		AssertAuthenticatedAs(&user).
		AssertCookiePresent("remember_web")

	plain := client.NewBrowser()
	plain.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/").
		AssertAuthenticatedAs(&user).
		AssertCookieMissing("remember_web")
}

func TestLoginIsThrottledAfterFiveFailedAttempts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).
			AssertRedirect("/login").
			AssertInvalid("email").
			AssertGuest()
	}

	// 第 6 次即使密码正确也要被限流拦下，并回到登录页在 email 字段展示提示。
	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/login").
		AssertInvalid("email").
		AssertInvalidMessage("email", "Too many login attempts").
		AssertGuest()

	// 限流窗口是一分钟，等待两分钟后可以正常登录。
	client.Travel(2 * time.Minute)
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/").
		AssertAuthenticatedAs(&user)
}

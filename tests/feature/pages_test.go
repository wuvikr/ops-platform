package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsSeeTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").
		AssertOK().
		AssertInertia("Auth/Login").
		AssertProp("auth.user", nil)
}

func TestLoginValidationErrorsReachTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.From("/login").
		Post("/login", url.Values{"email": {"not-an-email"}, "password": {"password"}}).
		AssertRedirect("/login").
		AssertInertia("Auth/Login").
		AssertProp("errors.email", "邮箱格式不正确。")
}

func TestFailedLoginErrorReachesTheLoginPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	response := client.From("/login").
		Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).
		AssertRedirect("/login").
		AssertInertia("Auth/Login")

	if message := response.Prop[string]("errors.email"); message == "" {
		t.Error("the login page receives no email error after a failed login")
	}
}

func TestHomePageReceivesTheAuthenticatedUserWithRole(t *testing.T) {
	for _, tc := range []struct {
		name string
		role models.UserRole
	}{
		{name: "admin", role: models.RoleAdmin},
		{name: "viewer", role: models.RoleViewer},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User, func(user *models.User) {
				user.Name = "王运维"
				user.Email = "wang.yunwei@example.com"
				user.Role = tc.role
			})

			client.ActingAs(&user).Get("/").
				AssertOK().
				AssertInertia("Home").
				AssertProp("auth.user.id", user.ID).
				AssertProp("auth.user.name", "王运维").
				AssertProp("auth.user.email", "wang.yunwei@example.com").
				AssertProp("auth.user.role", string(tc.role)).
				AssertPropMissing("auth.user.password").
				AssertPropMissing("auth.user.remember_token")
		})
	}
}

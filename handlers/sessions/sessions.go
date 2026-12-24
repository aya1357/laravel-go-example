package sessions

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Email,
			rule.Required.Message(lang.T(r, "validation.required")),
			rule.Email.Message(lang.T(r, "validation.email")),
		).Label(lang.T(r, "attributes.email")),
		rule.Field(&f.Password,
			rule.Required.Message(lang.T(r, "validation.required")),
		).Label(lang.T(r, "attributes.password")),
	), nil
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Login")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	key := "login:" + strings.ToLower(str.ASCII(strings.TrimSpace(form.Email))) + "|" + r.IP()
	if _, err := rate.Attempt(r, key, rate.PerMinute(5)); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", lang.T(r, "auth.throttle")))
		}

		return web.Fail(err)
	}

	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		if _, ok := errors.AsType[*web.InputError](err); ok {
			return web.Invalid("email", lang.T(r, "auth.failed"))
		}

		return web.Fail(err)
	}

	if err := rate.Clear(r, key); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}

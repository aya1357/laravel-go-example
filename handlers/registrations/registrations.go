package registrations

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
)

type SignUp struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *SignUp) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required.Message(lang.T(r, "validation.required")),
			rule.Max(255).Message(lang.T(r, "validation.max")),
		).Label(lang.T(r, "attributes.name")),
		rule.Field(&f.Email,
			rule.Required.Message(lang.T(r, "validation.required")),
			rule.Email.Message(lang.T(r, "validation.email")),
			model.Unique[models.User]().Message(lang.T(r, "validation.unique")),
		).Label(lang.T(r, "attributes.email")),
		rule.Field(&f.Password,
			rule.Required.Message(lang.T(r, "validation.required")),
			rule.Min(8).Message(lang.T(r, "validation.min")),
			hash.Password.Message(lang.T(r, "validation.password_too_long")),
			rule.Confirmed.Message(lang.T(r, "validation.confirmed")),
		).Label(lang.T(r, "attributes.password")),
	), nil
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Register")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}

package sessions

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	passportoidc "github.com/adrum/laravel-go-passport-oidc"
	"go.laravel.com/db"

	"app/models"
	"app/support/passwords"
)

type Credentials struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Credentials) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

const loginErrorMessage = "These credentials do not match our records."

func Create(r *web.Request) *web.Response {
	if auth.Check(r) {
		return web.RedirectRoute("dashboard")
	}

	return inertia.Render("Login", inertia.Props{
		"csrfToken": r.Session().Token(),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Credentials]()
	if err != nil {
		return web.Fail(err)
	}

	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()
	if _, err := rate.Attempt(r, key, rate.PerMinute(5)); err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if db.IsNotFound(err) {
		passwords.CheckMissing(form.Password)

		return web.Invalid("email", loginErrorMessage)
	}
	if err != nil {
		return web.Fail(err)
	}
	if !passwords.Check(form.Password, user.Password) || user.Status != "active" {
		return web.Invalid("email", loginErrorMessage)
	}

	if err := rate.Clear(r, key); err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, &user, form.Remember); err != nil {
		return web.Fail(err)
	}
	passportoidc.Authenticated(r, "pwd")

	return auth.RedirectIntendedRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := passportoidc.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)

	return web.Redirect("/")
}

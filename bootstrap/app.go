package bootstrap

import (
	"time"

	passportoidc "github.com/adrum/laravel-go-passport-oidc"
	passport "github.com/reusserdesign/laravel-go-passport"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{
			passportoidc.New(
				passport.New[models.User](func(cfg *passport.Config) {
					cfg.Scopes = nil
					cfg.AccessTokenLifetime = 10 * time.Minute
					cfg.RefreshTokenLifetime = 8 * time.Hour
					cfg.AuthCodeLifetime = 60 * time.Second
					cfg.Registration.Enabled = false
				}),
				func(cfg *passportoidc.Config) {
					cfg.IDTokenLifetime = 5 * time.Minute
					cfg.Scopes = []passport.Scope{
						{ID: "openid", Description: "Confirm who you are"},
						{ID: "profile", Description: "See your profile information"},
						{ID: "email", Description: "See your email address"},
					}
					cfg.ClaimSets = append(cfg.ClaimSets, passportoidc.ClaimSet{
						Scope:  "openid",
						Claims: []string{"roles", "tid"},
					})
				},
			),
		},
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			if cfg.App.Env == config.Local {
				m.TrustedProxies = []string{"*"}
			}

			m.Web.Append(auth.Session[models.User]{}, passportoidc.Reauthenticate{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":      config.From(r).App.Name,
		"status":    r.Session().Get("status"),
		"csrfToken": r.Session().Token(),
	}, nil
}

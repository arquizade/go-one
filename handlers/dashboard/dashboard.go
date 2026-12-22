package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(401)
	}

	assignments, err := model.Query[models.UserApplication]().WhereEq("user_id", user.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	ids := make([]any, 0, len(assignments))
	for _, assignment := range assignments {
		ids = append(ids, assignment.ApplicationID)
	}

	apps := []models.Application{}
	if len(ids) > 0 {
		apps, err = model.Query[models.Application]().
			WhereEq("active", true).
			WhereIn("id", ids).
			OrderBy("name").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Dashboard", inertia.Props{
		"csrfToken": r.Session().Token(),
		"user": map[string]any{
			"name":  user.Name,
			"email": user.Email,
		},
		"apps": apps,
	})
}

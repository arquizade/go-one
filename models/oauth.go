package models

import (
	"context"
	"uuid"

	passportoidc "github.com/adrum/laravel-go-passport-oidc"
	passport "github.com/reusserdesign/laravel-go-passport"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

var _ passport.Connector = User{}
var _ passportoidc.Claimer = User{}

func (u User) MayConnect(ctx context.Context, client *passport.Client) bool {
	if u.Status != "active" {
		return false
	}
	app, err := model.Query[Application]().WhereEq("oauth_client_id", client.ID.String()).First(ctx)
	if err != nil || !app.Active {
		return false
	}
	assigned, err := model.Query[UserApplication]().
		WhereEq("user_id", u.ID).
		WhereEq("application_id", app.ID).
		Exists(ctx)

	return err == nil && assigned
}

func (u User) OpenIDClaims(ctx context.Context) (passportoidc.Claims, error) {
	claims := passportoidc.Claims{
		"name":           u.Name,
		"email":          u.Email,
		"email_verified": u.EmailVerifiedAt != nil,
		"roles":          []string{},
		"tid":            "",
	}

	tenantID, err := u.activeTenant(ctx)
	if err != nil {
		return nil, err
	}
	if tenantID == nil {
		return claims, nil
	}
	claims["tid"] = tenantID.String()

	clientID := tokenClientID(ctx)
	if clientID == "" {
		return claims, nil
	}
	app, err := model.Query[Application]().WhereEq("oauth_client_id", clientID).First(ctx)
	if db.IsNotFound(err) {
		return claims, nil
	}
	if err != nil {
		return nil, err
	}

	assignments, err := model.Query[UserRole]().
		WhereEq("user_id", u.ID).
		WhereEq("tenant_id", *tenantID).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	roleIDs := make([]any, 0, len(assignments))
	for _, assignment := range assignments {
		roleIDs = append(roleIDs, assignment.RoleID)
	}
	if len(roleIDs) == 0 {
		return claims, nil
	}

	roles, err := model.Query[Role]().
		WhereEq("application_id", app.ID).
		WhereIn("id", roleIDs).
		OrderBy("name").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(roles))
	for _, role := range roles {
		names = append(names, role.Name)
	}
	claims["roles"] = names

	return claims, nil
}

func (u User) activeTenant(ctx context.Context) (*uuid.UUID, error) {
	membership, err := model.Query[TenantMembership]().
		WhereEq("user_id", u.ID).
		WhereEq("status", "active").
		OrderBy("created_at").
		First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &membership.TenantID, nil
}

func tokenClientID(ctx context.Context) string {
	r, ok := ctx.(*web.Request)
	if !ok {
		return ""
	}
	if id, _, ok := r.BasicAuth(); ok && id != "" {
		return id
	}

	return r.PostFormValue("client_id")
}

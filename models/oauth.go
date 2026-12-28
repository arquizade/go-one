package models

import (
	"context"
	"fmt"
	"uuid"

	passportoidc "github.com/adrum/laravel-go-passport-oidc"
	passport "github.com/reusserdesign/laravel-go-passport"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

var (
	_ passport.Connector   = User{}
	_ passportoidc.Claimer = User{}
)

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
		return nil, fmt.Errorf("openid claims: %w", err)
	}
	if tenantID == nil {
		return claims, nil
	}
	claims["tid"] = tenantID.String()

	roles, err := u.rolesForClient(ctx, *tenantID)
	if err != nil {
		return nil, fmt.Errorf("openid claims: %w", err)
	}
	claims["roles"] = roles

	return claims, nil
}

func (u User) rolesForClient(ctx context.Context, tenantID uuid.UUID) ([]string, error) {
	clientID := tokenClientID(ctx)
	if clientID == "" {
		return []string{}, nil
	}
	app, err := model.Query[Application]().WhereEq("oauth_client_id", clientID).First(ctx)
	if db.IsNotFound(err) {
		return []string{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find application: %w", err)
	}

	roleIDs, err := u.roleIDs(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if len(roleIDs) == 0 {
		return []string{}, nil
	}

	roles, err := model.Query[Role]().
		WhereEq("application_id", app.ID).
		WhereIn("id", roleIDs).
		OrderBy("name").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("list roles: %w", err)
	}
	names := make([]string, 0, len(roles))
	for _, role := range roles {
		names = append(names, role.Name)
	}

	return names, nil
}

func (u User) roleIDs(ctx context.Context, tenantID uuid.UUID) ([]any, error) {
	assignments, err := model.Query[UserRole]().
		WhereEq("user_id", u.ID).
		WhereEq("tenant_id", tenantID).
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("list role assignments: %w", err)
	}
	roleIDs := make([]any, 0, len(assignments))
	for _, assignment := range assignments {
		roleIDs = append(roleIDs, assignment.RoleID)
	}

	return roleIDs, nil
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
		return nil, fmt.Errorf("find active tenant: %w", err)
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

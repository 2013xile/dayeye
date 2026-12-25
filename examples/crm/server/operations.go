package server

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/2013xile/dayeye/core/auth"
	"github.com/danielgtaylor/huma/v2"
	"go.laravel.com/db"
)

type Pagination struct {
	Limit  int `query:"limit" default:"20" minimum:"1"`
	Cursor int `query:"cursor" minimum:"0" maximum:"1073741824"`
}
type listInput struct {
	Pagination
	Q     string `query:"q"`
	Stage string `query:"stage"`
	Due   string `query:"due"`
}
type detailInput struct {
	Pagination
	ID string `path:"id"`
}
type customerPage struct {
	Items      []Customer `json:"items"`
	NextCursor string     `json:"nextCursor"`
	Counts     counts     `json:"counts"`
	Today      string     `json:"today"`
	Owners     []User     `json:"owners"`
}
type history struct {
	Customer   Customer   `json:"customer"`
	Items      []FollowUp `json:"items"`
	NextCursor string     `json:"nextCursor"`
}
type NewCustomer struct {
	Name           string  `json:"name"`
	OwnerID        string  `json:"ownerId,omitempty"`
	NextFollowUpOn *string `json:"nextFollowUpOn"`
}
type createInput struct{ Body NewCustomer }
type NewFollowUp struct {
	Note            string  `json:"note"`
	Stage           string  `json:"stage"`
	NextFollowUpOn  *string `json:"nextFollowUpOn,omitempty"`
	ExpectedVersion int     `json:"expectedVersion"`
}
type followInput struct {
	ID   string `path:"id"`
	Body NewFollowUp
}
type saved struct {
	Customer Customer `json:"customer"`
	FollowUp FollowUp `json:"followUp"`
}

func (a *app) registerCRM(api huma.API) {
	op := func(method, path, id, summary string, status int) huma.Operation {
		op := operation(method, "customers"+path, "customers", id, summary, status)
		op.Middlewares = huma.Middlewares{a.authorize}
		return op
	}
	huma.Register(api, op("GET", "", "list", "List visible customers", 200), a.customers)
	huma.Register(api, op("POST", "", "create", "Create a customer", 201), a.createCustomer)
	huma.Register(api, op("GET", "/{id}", "info", "Read a customer", 200), a.details)
	huma.Register(api, op("GET", "/{id}/follow-ups", "history", "List follow-ups", 200), a.details)
	huma.Register(api, op("POST", "/{id}/follow-ups", "follow", "Save a follow-up", 201), a.follow)
	if a.demo {
		huma.Register(api, operation("POST", "demo/switch", "demo", "switch", "Switch demo role", 200), func(ctx context.Context, in *struct {
			Body struct {
				Role string `json:"role"`
			}
		}) (*response[User], error) { return a.demoLogin(ctx, in.Body.Role) })
		huma.Register(api, operation("POST", "demo/{role}", "demo", "login", "Sign in as a demo role", 200), func(ctx context.Context, in *struct {
			Role string `path:"role"`
		}) (*response[User], error) { return a.demoLogin(ctx, in.Role) })
	}
}

// Check scope before Huma parses the body, even for malformed writes.
func (a *app) authorize(c huma.Context, next func(huma.Context)) {
	ctx := c.Context()
	u, err := a.actor(ctx)
	if err == nil && !canWriteCustomers(u) {
		if u.Role != "manager" || strings.TrimSpace(u.TeamID) == "" {
			err = failure(403)
		} else if c.Method() == "POST" {
			err = failure(403)
			if id := c.Param("id"); id != "" {
				if _, e := visible(ctx, a.d, u, id); e != nil {
					err = queryError(e)
				}
			}
		}
	}
	if err != nil {
		c.SetHeader("Content-Type", "application/json")
		c.SetStatus(err.(*problem).status)
		json.NewEncoder(c.BodyWriter()).Encode(err)
		return
	}
	next(huma.WithContext(c, auth.WithActor(ctx, u)))
}

func queryError(e error) error {
	if db.IsNotFound(e) {
		return failure(404)
	}
	return failure(500)
}

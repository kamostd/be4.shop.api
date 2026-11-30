package transport

import (
	"errors"
	"fmt"
	"net/http"
	"shop_api/internal/core/apperrors"
	"shop_api/internal/core/utils"
	"shop_api/internal/transport/view"
	"slices"
	"strings"

	"github.com/gorilla/mux"
)

const (
	RoleCustomer   string = "customer"
	RoleConsultant string = "consultant"
	RoleSeller     string = "seller"
	RoleManager    string = "manager"
	RoleAdmin      string = "admin"
)

var (
	anyRole    = []string{RoleCustomer, RoleConsultant, RoleSeller, RoleManager, RoleAdmin}
	staff      = []string{RoleConsultant, RoleSeller, RoleManager, RoleAdmin}
	salesStaff = []string{RoleSeller, RoleManager, RoleAdmin}
	managers   = []string{RoleManager, RoleAdmin}
	adminOnly  = []string{RoleAdmin}
)

type authorizer struct {
	RequiredRoles []string
}

func NewAuthorizer(roles []string) *authorizer {
	if len(roles) == 0 {
		panic("authorizer: at least one role is required")
	}

	return &authorizer{
		RequiredRoles: roles,
	}
}

func (a authorizer) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		role, ok := utils.UserRoleFromCtx(ctx)
		if !ok || strings.TrimSpace(role) == "" {
			utils.WriteJson(
				w,
				view.NewErrorResponse(fmt.Errorf("role is %v", apperrors.ErrEmpty)),
				http.StatusInternalServerError,
			)

			return
		}

		if !slices.Contains(a.RequiredRoles, role) {
			utils.WriteJson(w, view.NewErrorResponse(errors.New("insufficient permissions")), http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

type Guards struct {
	Any      mux.MiddlewareFunc // любая аутентифицированная роль
	Staff    mux.MiddlewareFunc // consultant+
	Sales    mux.MiddlewareFunc // seller+
	Managers mux.MiddlewareFunc // manager+
	Admin    mux.MiddlewareFunc // admin
}

func NewGuards() Guards {
	return Guards{
		Any:      NewAuthorizer(anyRole).Middleware,
		Staff:    NewAuthorizer(staff).Middleware,
		Sales:    NewAuthorizer(salesStaff).Middleware,
		Managers: NewAuthorizer(managers).Middleware,
		Admin:    NewAuthorizer(adminOnly).Middleware,
	}
}

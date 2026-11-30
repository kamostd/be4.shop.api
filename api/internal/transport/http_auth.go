package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"shop_api/internal/core/utils"
	"shop_api/internal/domain"
	"shop_api/internal/transport/mapper"
	"shop_api/internal/transport/view"

	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

const (
	registerPath      = "/register"
	authPath          = "/auth"
	passwordResetPath = "/reset"
)

type AuthService interface {
	Authentication(ctx context.Context, user domain.AuthenticationUser) (string, error)
	Registration(ctx context.Context, user domain.RegistrationUser) (string, error)
	ResetPassword(ctx context.Context, email string) error
}

type Validator interface {
	StructCtx(ctx context.Context, s any) (err error)
}

type AuthTransport struct {
	service AuthService

	validate Validator
	logger   *zap.Logger
}

func NewAuthTransport(
	service AuthService,
	validate Validator,
	logger *zap.Logger,
) *AuthTransport {
	return &AuthTransport{
		service:  service,
		validate: validate,
		logger:   logger,
	}
}

func (a AuthTransport) Routing(router *mux.Router) {
	router.HandleFunc(registerPath, a.Registration).Methods(http.MethodPost)
	router.HandleFunc(authPath, a.Authentication).Methods(http.MethodPost)
	router.HandleFunc(passwordResetPath, a.ResetPassword).Methods(http.MethodPatch)
}

// Registration godoc
// @Summary      Регистрация пользователя
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body view.RegistrationRequest true "Данные регистрации"
// @Success      201 {object} view.TokenResponse
// @Failure      400 {object} view.ErrorResponse
// @Failure      409 {object} view.ErrorResponse
// @Failure      500 {object} view.ErrorResponse
// @Router       /register [post]
func (a AuthTransport) Registration(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req view.RegistrationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if err := a.validate.StructCtx(ctx, req); err != nil {
		utils.WriteJson(w, view.NewErrorResponse(mapper.ValidationErrorMap(err)), http.StatusBadRequest)

		return
	}

	user, err := mapper.ToRegistrationUser(req)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)

		return
	}

	token, err := a.service.Registration(ctx, user)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), mapper.ErrorToStatuscode(err))

		return
	}

	utils.WriteJson(w, view.NewTokenResponse(token), http.StatusCreated)
}

// Authentication godoc
// @Summary      Аутентификация
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body view.AuthenticationRequest true "Учётные данные"
// @Success      200 {object} view.TokenResponse
// @Failure      400 {object} view.ErrorResponse
// @Failure      401 {object} view.ErrorResponse
// @Failure      500 {object} view.ErrorResponse
// @Router       /auth [post]
func (a AuthTransport) Authentication(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req view.AuthenticationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if err := a.validate.StructCtx(ctx, req); err != nil {
		utils.WriteJson(w, view.NewErrorResponse(mapper.ValidationErrorMap(err)), http.StatusBadRequest)

		return
	}

	user, err := mapper.ToAuthenticationUser(req)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)

		return
	}

	token, err := a.service.Authentication(ctx, user)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), mapper.ErrorToStatuscode(err))

		return
	}

	utils.WriteJson(w, view.NewTokenResponse(token), http.StatusOK)
}

// ResetPassword godoc
// @Summary      Сброс пароля
// @Tags         auth
// @Accept       json
// @Param        request body view.ResetRequest true "Email пользователя"
// @Success      200
// @Failure      400 {object} view.ErrorResponse
// @Failure      500 {object} view.ErrorResponse
// @Router       /reset [patch]
func (a AuthTransport) ResetPassword(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req view.ResetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if err := a.validate.StructCtx(ctx, req); err != nil {
		utils.WriteJson(w, view.NewErrorResponse(mapper.ValidationErrorMap(err)), http.StatusBadRequest)

		return
	}

	email := req.Email

	if err := a.service.ResetPassword(ctx, email); err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), mapper.ErrorToStatuscode(err))

		return
	}

	w.WriteHeader(http.StatusOK)
}

package transport

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"shop_api/internal/core/apperrors"
	statuscode "shop_api/internal/core/status_code"
	"shop_api/internal/core/utils"
	"shop_api/internal/domain"
	"shop_api/internal/transport/mapper"
	"shop_api/internal/transport/view"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

type ClientUsecase interface {
	AddClient(ctx context.Context, client domain.Client, address domain.Address) (uuid.UUID, error)
	ChangeClientAddress(ctx context.Context, clientId uuid.UUID, address domain.Address) (uuid.UUID, error)
	DeleteClient(ctx context.Context, clientId uuid.UUID) error
	GetClientByNameAndSurname(ctx context.Context, name string, surname string) ([]domain.Client, error)
	ListClients(ctx context.Context, limit *int, offset *int) ([]domain.Client, error)
}

type ClientTransport struct {
	usecase ClientUsecase
	logger  *zap.Logger
}

func NewClientTransport(
	usecase ClientUsecase,
	logger *zap.Logger,
) *ClientTransport {
	return &ClientTransport{
		usecase: usecase,
		logger:  logger,
	}
}

func (c ClientTransport) Routing(router *mux.Router, guards Guards) {
	search := guards.Staff(http.HandlerFunc(c.GetClientByNameAndSurname))
	list := guards.Managers(http.HandlerFunc(c.GetClients))

	router.Handle(clientPath, guards.Sales(http.HandlerFunc(c.SaveClient))).Methods(http.MethodPost)
	router.Handle(fmt.Sprintf("%s/{%s}", clientPath, clientIdPathParam), guards.Admin(http.HandlerFunc(c.DeleteClient))).Methods(http.MethodDelete)
	router.Handle(clientPath, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if (q.Has(nameQuery) && !q.Has(surnameQuery)) || (!q.Has(nameQuery) && q.Has(surnameQuery)) {
			utils.WriteJson(w, view.NewErrorResponse(fmt.Errorf("query is %v", apperrors.ErrEmpty)), http.StatusBadRequest)
			return
		}

		if q.Has(nameQuery) && q.Has(surnameQuery) {
			search.ServeHTTP(w, r)
			return
		}

		list.ServeHTTP(w, r)
	})).Methods(http.MethodGet)

	router.Handle(fmt.Sprintf("%s/{%s}", clientPath, clientIdPathParam), guards.Sales(http.HandlerFunc(c.ChangeAddress))).Methods(http.MethodPatch)
}

// SaveClient godoc
// @Summary      Создать клиента
// @Tags         clients
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      view.ClientRequest  true  "Данные клиента"
// @Success      201      {object}  view.SaveClientResponse
// @Failure      400      {object}  view.ErrorResponse
// @Failure      409      {object}  view.ErrorResponse
// @Failure      500      {object}  view.ErrorResponse
// @Router       /api/v1/client [post]
func (c ClientTransport) SaveClient(w http.ResponseWriter, r *http.Request) {
	var req view.ClientRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)
		return
	}

	client, address, err := mapper.ClientRequestToClientAddress(req)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)
		return
	}

	id, err := c.usecase.AddClient(r.Context(), client, address)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), statuscode.Map(err))
		return
	}

	utils.WriteJson(w, view.NewSaveClientResponse(id), http.StatusCreated)
}

// DeleteClient godoc
// @Summary      Удалить клиента
// @Tags         clients
// @Produce      json
// @Security     BearerAuth
// @Param        client_id  path  string  true  "ID клиента (UUID)"  format(uuid)
// @Success      204
// @Failure      400  {object}  view.ErrorResponse
// @Failure      404  {object}  view.ErrorResponse
// @Failure      500  {object}  view.ErrorResponse
// @Router      /api/v1/client/{client_id} [delete]
func (c ClientTransport) DeleteClient(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(mux.Vars(r)[clientIdPathParam])
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)

		return
	}

	if err := c.usecase.DeleteClient(r.Context(), id); err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), statuscode.Map(err))

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (c ClientTransport) GetClientByNameAndSurname(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	if len(query[nameQuery]) > 1 || len(query[surnameQuery]) > 1 {
		utils.WriteJson(w, view.NewErrorResponse(fmt.Errorf("%w query", apperrors.ErrInvalid)), http.StatusBadRequest)
		return
	}

	if len(query[nameQuery]) == 0 || len(query[surnameQuery]) == 0 {
		utils.WriteJson(w, view.NewErrorResponse(fmt.Errorf("%w query", apperrors.ErrInvalid)), http.StatusBadRequest)
		return
	}

	clients, err := c.usecase.GetClientByNameAndSurname(r.Context(), query[nameQuery][0], query[surnameQuery][0])
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), statuscode.Map(err))

		return
	}

	utils.WriteJson(w, mapper.ClientsToResponse(clients), http.StatusOK)
}

// GetClients godoc
// @Summary      Список клиентов или поиск по имени и фамилии
// @Description  Если переданы name и surname, возвращает совпадения. Иначе возвращает список с необязательной пагинацией.
// @Tags         clients
// @Produce      json
// @Security     BearerAuth
// @Param        name     query  string  false  "Имя (только вместе с surname)"      example(Иван)
// @Param        surname  query  string  false  "Фамилия (только вместе с name)"     example(Петров)
// @Param        limit    query  int     false  "Лимит"     minimum(0)  example(10)
// @Param        offset   query  int     false  "Смещение"  minimum(0)  example(0)
// @Success      200  {array}   view.ClientResponse
// @Failure      400  {object}  view.ErrorResponse
// @Failure      500  {object}  view.ErrorResponse
// @Router       /api/v1/client [get]
func (c ClientTransport) GetClients(w http.ResponseWriter, r *http.Request) {
	limit, err := utils.ParseOptionalPositivInt(r, limitQuery)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)

		return
	}

	offset, err := utils.ParseOptionalPositivInt(r, offsetQuery)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)

		return
	}

	clients, err := c.usecase.ListClients(r.Context(), limit, offset)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), statuscode.Map(err))

		return
	}

	utils.WriteJson(w, mapper.ClientsToResponse(clients), http.StatusOK)
}

// ChangeAddress godoc
// @Summary      Изменить адрес клиента
// @Tags         clients
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        client_id  path  string                      true  "ID клиента (UUID)"  format(uuid)
// @Param        request   body  view.ChangeAddressRequest   true  "Новый адрес"
// @Success      200  {object}  view.ChangeAddressResponse
// @Failure      400  {object}  view.ErrorResponse
// @Failure      404  {object}  view.ErrorResponse
// @Failure      500  {object}  view.ErrorResponse
// @Router       /api/v1/client/{client_id} [patch]
func (c ClientTransport) ChangeAddress(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(mux.Vars(r)[clientIdPathParam])
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)

		return
	}

	var req view.ChangeAddressRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)

		return
	}

	address, err := mapper.AddressRequestToDomain(req)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)
		return
	}

	addressId, err := c.usecase.ChangeClientAddress(r.Context(), id, address)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), statuscode.Map(err))

		return
	}

	utils.WriteJson(w, view.ChangeAddressResponse{AddressId: addressId}, http.StatusOK)
}

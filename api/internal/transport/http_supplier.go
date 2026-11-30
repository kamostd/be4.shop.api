package transport

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	statuscode "shop_api/internal/core/status_code"
	"shop_api/internal/core/utils"
	"shop_api/internal/domain"
	"shop_api/internal/transport/mapper"
	"shop_api/internal/transport/view"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

type SupplierUsecase interface {
	AddSupplier(ctx context.Context, supplier domain.Supplier, address domain.Address) (uuid.UUID, error)
	ChangeSupplierAddress(ctx context.Context, supplierId uuid.UUID, address domain.Address) (uuid.UUID, error)
	DeleteSupplierById(ctx context.Context, supplierId uuid.UUID) error
	FindSupplierById(ctx context.Context, supplierId uuid.UUID) (domain.Supplier, error)
	ListSuppliers(ctx context.Context) ([]domain.Supplier, error)
}

type SupplierTransport struct {
	usecase SupplierUsecase
	logger  *zap.Logger
}

func NewSupplierTransport(
	usecase SupplierUsecase,
	logger *zap.Logger,
) *SupplierTransport {
	return &SupplierTransport{
		usecase: usecase,
		logger:  logger,
	}
}

func (s SupplierTransport) Routing(router *mux.Router, guards Guards) {
	supplierByID := fmt.Sprintf("%s/{%s}", supplierPath, supplierIdParam)

	router.Handle(supplierPath, guards.Managers(http.HandlerFunc(s.AddSupplier))).Methods(http.MethodPost)
	router.Handle(supplierByID, guards.Managers(http.HandlerFunc(s.ChangeSupplierAddress))).Methods(http.MethodPatch)
	router.Handle(supplierByID, guards.Admin(http.HandlerFunc(s.DeleteSupplier))).Methods(http.MethodDelete)
	router.Handle(supplierPath, guards.Managers(http.HandlerFunc(s.GetSuppliers))).Methods(http.MethodGet)
	router.Handle(supplierByID, guards.Managers(http.HandlerFunc(s.GetSupplierById))).Methods(http.MethodGet)
}

// AddSupplier godoc
// @Summary      Создать поставщика
// @Tags         suppliers
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      view.SupplierRequest  true  "Данные поставщика"
// @Success      201      {object}  view.SaveSupplierResponse
// @Failure      400      {object}  view.ErrorResponse
// @Failure      409      {object}  view.ErrorResponse
// @Failure      500      {object}  view.ErrorResponse
// @Router       /api/v1/supplier [post]
func (s SupplierTransport) AddSupplier(w http.ResponseWriter, r *http.Request) {
	var req view.SupplierRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)
		return
	}

	supplier, address, err := mapper.SupplierRequestToSupplierAddress(req)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)

		return
	}

	id, err := s.usecase.AddSupplier(r.Context(), supplier, address)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), statuscode.Map(err))
		return
	}

	utils.WriteJson(w, view.NewSaveSupplierResponse(id), http.StatusCreated)
}

// ChangeSupplierAddress godoc
// @Summary      Изменить адрес поставщика
// @Tags         suppliers
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        supplier_id  path      string                     true  "ID поставщика (UUID)"  format(uuid)
// @Param        request      body      view.ChangeAddressRequest  true  "Новый адрес"
// @Success      200          {object}  view.ChangeAddressResponse
// @Failure      400          {object}  view.ErrorResponse
// @Failure      404          {object}  view.ErrorResponse
// @Failure      500          {object}  view.ErrorResponse
// @Router       /api/v1/supplier/{supplier_id} [patch]
func (s SupplierTransport) ChangeSupplierAddress(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(mux.Vars(r)[supplierIdParam])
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

	addressId, err := s.usecase.ChangeSupplierAddress(r.Context(), id, address)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), statuscode.Map(err))
		return
	}

	utils.WriteJson(w, view.ChangeAddressResponse{AddressId: addressId}, http.StatusOK)
}

// DeleteSupplier godoc
// @Summary      Удалить поставщика
// @Tags         suppliers
// @Produce      json
// @Security     BearerAuth
// @Param        supplier_id  path  string  true  "ID поставщика (UUID)"  format(uuid)
// @Success      204
// @Failure      400  {object}  view.ErrorResponse
// @Failure      404  {object}  view.ErrorResponse
// @Failure      500  {object}  view.ErrorResponse
// @Router       /api/v1/supplier/{supplier_id} [delete]
func (s SupplierTransport) DeleteSupplier(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(mux.Vars(r)[supplierIdParam])
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)
		return
	}

	if err := s.usecase.DeleteSupplierById(r.Context(), id); err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), statuscode.Map(err))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetSuppliers godoc
// @Summary      Список поставщиков
// @Tags         suppliers
// @Produce      json
// @Security     BearerAuth
// @Success      200  {array}   view.SupplierResponse
// @Failure      500  {object}  view.ErrorResponse
// @Router       /api/v1/supplier [get]
func (s SupplierTransport) GetSuppliers(w http.ResponseWriter, r *http.Request) {
	suppliers, err := s.usecase.ListSuppliers(r.Context())
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), statuscode.Map(err))
		return
	}

	utils.WriteJson(w, mapper.SuppliersToResponse(suppliers), http.StatusOK)
}

// GetSupplierById godoc
// @Summary      Получить поставщика по ID
// @Tags         suppliers
// @Produce      json
// @Security     BearerAuth
// @Param        supplier_id  path      string  true  "ID поставщика (UUID)"  format(uuid)
// @Success      200          {object}  view.SupplierResponse
// @Failure      400          {object}  view.ErrorResponse
// @Failure      404          {object}  view.ErrorResponse
// @Failure      500          {object}  view.ErrorResponse
// @Router       /api/v1/supplier/{supplier_id} [get]
func (s SupplierTransport) GetSupplierById(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(mux.Vars(r)[supplierIdParam])
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)
		return
	}

	supplier, err := s.usecase.FindSupplierById(r.Context(), id)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), statuscode.Map(err))
		return
	}

	utils.WriteJson(w, mapper.SupplierToResponse(supplier), http.StatusOK)
}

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

type ProductUsecase interface {
	AddProduct(ctx context.Context, product domain.Product) (uuid.UUID, error)
	DecreaseProduct(ctx context.Context, productId uuid.UUID, quantity int) (domain.Product, error)
	DeleteProductById(ctx context.Context, productId uuid.UUID) error
	FindProductById(ctx context.Context, productId uuid.UUID) (domain.Product, error)
	ListAvailableProducts(ctx context.Context) ([]domain.Product, error)
}

type ProductTransport struct {
	usecase ProductUsecase
	logger  *zap.Logger
}

func NewProductTransport(
	usecase ProductUsecase,
	logger *zap.Logger,
) *ProductTransport {
	return &ProductTransport{
		usecase: usecase,
		logger:  logger,
	}
}

func (p ProductTransport) Routing(router *mux.Router, guards Guards) {
	productByID := fmt.Sprintf("%s/{%s}", productPath, productIdParam)
	productStock := fmt.Sprintf("%s/{%s}%s", productPath, productIdParam, productStockPath)

	router.Handle(productPath, guards.Managers(http.HandlerFunc(p.SaveProduct))).Methods(http.MethodPost)
	router.Handle(productStock, guards.Sales(http.HandlerFunc(p.DecreaseProduct))).Methods(http.MethodPatch)
	router.Handle(productByID, guards.Any(http.HandlerFunc(p.GetProductById))).Methods(http.MethodGet)
	router.Handle(productPath, guards.Any(http.HandlerFunc(p.GetProducts))).Methods(http.MethodGet)
	router.Handle(productByID, guards.Admin(http.HandlerFunc(p.DeleteProduct))).Methods(http.MethodDelete)
}

// SaveProduct godoc
// @Summary      Создать продукт
// @Tags         products
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      view.ProductRequest  true  "Данные продукта"
// @Success      201      {object}  view.SaveProductResponse
// @Failure      400      {object}  view.ErrorResponse
// @Failure      404      {object}  view.ErrorResponse
// @Failure      409      {object}  view.ErrorResponse
// @Failure      500      {object}  view.ErrorResponse
// @Router       /api/v1/product [post]
func (p ProductTransport) SaveProduct(w http.ResponseWriter, r *http.Request) {
	var req view.ProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)
		return
	}

	product, err := mapper.ProductRequestToProduct(req)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)
		return
	}

	id, err := p.usecase.AddProduct(r.Context(), product)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), statuscode.Map(err))
		return
	}

	utils.WriteJson(w, view.NewSaveProductResponse(id), http.StatusCreated)
}

// DecreaseProduct godoc
// @Summary      Уменьшить остаток продукта
// @Description  Уменьшает available_stock на указанное количество и возвращает обновлённый продукт.
// @Tags         products
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      view.DecreaseProductRequest  true  "ID продукта и количество"
// @Param        product_id  path      string  true  "ID продукта (UUID)"  format(uuid)
// @Success      200      {object}  view.ProductResponse
// @Failure      400      {object}  view.ErrorResponse
// @Failure      404      {object}  view.ErrorResponse
// @Failure      409      {object}  view.ErrorResponse
// @Failure      500      {object}  view.ErrorResponse
// @Router       /api/v1/product/{product_id}/stock [patch]
func (p ProductTransport) DecreaseProduct(w http.ResponseWriter, r *http.Request) {
	idParam := mux.Vars(r)[productIdParam]

	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(fmt.Errorf("%w product id", apperrors.ErrInvalid)), http.StatusBadRequest)
		return
	}

	var req view.DecreaseProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)
		return
	}

	product, err := p.usecase.DecreaseProduct(r.Context(), id, req.Quantity)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), statuscode.Map(err))
		return
	}

	utils.WriteJson(w, mapper.ProductToResponse(product), http.StatusOK)
}

// GetProductById godoc
// @Summary      Получить продукт по ID
// @Tags         products
// @Produce      json
// @Security     BearerAuth
// @Param        product_id  path      string  true  "ID продукта (UUID)"  format(uuid)
// @Success      200         {object}  view.ProductResponse
// @Failure      400         {object}  view.ErrorResponse
// @Failure      404         {object}  view.ErrorResponse
// @Failure      500         {object}  view.ErrorResponse
// @Router       /api/v1/product/{product_id} [get]
func (p ProductTransport) GetProductById(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(mux.Vars(r)[productIdParam])
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)
		return
	}

	product, err := p.usecase.FindProductById(r.Context(), id)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), statuscode.Map(err))
		return
	}

	utils.WriteJson(w, mapper.ProductToResponse(product), http.StatusOK)
}

// GetProducts godoc
// @Summary      Список доступных продуктов
// @Tags         products
// @Produce      json
// @Security     BearerAuth
// @Success      200  {array}   view.ProductResponse
// @Failure      500  {object}  view.ErrorResponse
// @Router       /api/v1/product [get]
func (p ProductTransport) GetProducts(w http.ResponseWriter, r *http.Request) {
	products, err := p.usecase.ListAvailableProducts(r.Context())
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), statuscode.Map(err))
		return
	}

	utils.WriteJson(w, mapper.ProductsToResponse(products), http.StatusOK)
}

// DeleteProduct godoc
// @Summary      Удалить продукт
// @Tags         products
// @Produce      json
// @Security     BearerAuth
// @Param        product_id  path  string  true  "ID продукта (UUID)"  format(uuid)
// @Success      204
// @Failure      400  {object}  view.ErrorResponse
// @Failure      404  {object}  view.ErrorResponse
// @Failure      500  {object}  view.ErrorResponse
// @Router       /api/v1/product/{product_id} [delete]
func (p ProductTransport) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(mux.Vars(r)[productIdParam])
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)
		return
	}

	if err := p.usecase.DeleteProductById(r.Context(), id); err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), statuscode.Map(err))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

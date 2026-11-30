package transport

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	statuscode "shop_api/internal/core/status_code"
	"shop_api/internal/core/utils"
	"shop_api/internal/domain"
	"shop_api/internal/transport/view"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

type ImageUsecase interface {
	AddImage(ctx context.Context, image domain.Image, productId uuid.UUID) (uuid.UUID, error)
	ChangeImage(ctx context.Context, image domain.Image) error
	DeleteImage(ctx context.Context, imageId uuid.UUID) error
	FindImageByProductId(ctx context.Context, productId uuid.UUID) (domain.Image, error)
	FindImageById(ctx context.Context, imageId uuid.UUID) (domain.Image, error)
}

type ImageTransport struct {
	usecase ImageUsecase
	logger  *zap.Logger
}

func NewImageTransport(
	usecase ImageUsecase,
	logger *zap.Logger,
) *ImageTransport {
	return &ImageTransport{
		usecase: usecase,
		logger:  logger,
	}
}

func (i ImageTransport) Routing(router *mux.Router, guards Guards) {
	imageByID := fmt.Sprintf("%s/{%s}", imagePath, imageIdParam)
	imageByProduct := fmt.Sprintf("%s%s/{%s}", imagePath, imageByProductSeg, productIdParam)

	router.Handle(imagePath, guards.Managers(http.HandlerFunc(i.AddImage))).Methods(http.MethodPost)
	router.Handle(imageByID, guards.Managers(http.HandlerFunc(i.ChangeImage))).Methods(http.MethodPut)
	router.Handle(imageByID, guards.Admin(http.HandlerFunc(i.DeleteImage))).Methods(http.MethodDelete)
	router.Handle(imageByProduct, guards.Any(http.HandlerFunc(i.GetImageByProductId))).Methods(http.MethodGet)
	router.Handle(imageByID, guards.Any(http.HandlerFunc(i.GetImageById))).Methods(http.MethodGet)
}

// AddImage godoc
// @Summary      Добавить изображение продукта
// @Description  Данные изображения передаются в JSON как base64-строка (поле []byte в Go кодируется в base64).
// @Tags         images
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      view.SaveImageRequest  true  "ID продукта и данные изображения"
// @Success      201      {object}  view.SaveImageResponse
// @Failure      400      {object}  view.ErrorResponse
// @Failure      404      {object}  view.ErrorResponse
// @Failure      409      {object}  view.ErrorResponse
// @Failure      500      {object}  view.ErrorResponse
// @Router       /api/v1/image [post]
func (i ImageTransport) AddImage(w http.ResponseWriter, r *http.Request) {
	var req view.SaveImageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)
		return
	}

	image, err := domain.NewImage(req.Data)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)
		return
	}

	id, err := i.usecase.AddImage(r.Context(), image, req.ProductId)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), statuscode.Map(err))
		return
	}

	utils.WriteJson(w, view.SaveImageResponse{Id: id}, http.StatusCreated)
}

// ChangeImage godoc
// @Summary      Изменить изображение
// @Tags         images
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        image_id  path  string                    true  "ID изображения (UUID)"  format(uuid)
// @Param        request   body  view.ChangeImageRequest   true  "Новые данные изображения"
// @Success      204
// @Failure      400  {object}  view.ErrorResponse
// @Failure      404  {object}  view.ErrorResponse
// @Failure      500  {object}  view.ErrorResponse
// @Router       /api/v1/image/{image_id} [put]
func (i ImageTransport) ChangeImage(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(mux.Vars(r)[imageIdParam])
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)
		return
	}

	var req view.ChangeImageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)
		return
	}

	image, err := domain.NewImageWithId(id, req.Data)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)
		return
	}

	if err := i.usecase.ChangeImage(r.Context(), image); err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), statuscode.Map(err))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// DeleteImage godoc
// @Summary      Удалить изображение
// @Tags         images
// @Produce      json
// @Security     BearerAuth
// @Param        image_id  path  string  true  "ID изображения (UUID)"  format(uuid)
// @Success      204
// @Failure      400  {object}  view.ErrorResponse
// @Failure      404  {object}  view.ErrorResponse
// @Failure      500  {object}  view.ErrorResponse
// @Router       /api/v1/image/{image_id} [delete]
func (i ImageTransport) DeleteImage(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(mux.Vars(r)[imageIdParam])
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)
		return
	}

	if err := i.usecase.DeleteImage(r.Context(), id); err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), statuscode.Map(err))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetImageByProductId godoc
// @Summary      Получить изображение по ID продукта
// @Tags         images
// @Produce      application/octet-stream
// @Security     BearerAuth
// @Param        product_id  path  string  true  "ID продукта (UUID)"  format(uuid)
// @Success      200  {file}    file  "Бинарные данные изображения"
// @Failure      400  {object}  view.ErrorResponse
// @Failure      404  {object}  view.ErrorResponse
// @Failure      500  {object}  view.ErrorResponse
// @Router       /api/v1/image/product/{product_id} [get]
func (i ImageTransport) GetImageByProductId(w http.ResponseWriter, r *http.Request) {
	productId, err := uuid.Parse(mux.Vars(r)[productIdParam])
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)
		return
	}

	image, err := i.usecase.FindImageByProductId(r.Context(), productId)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), statuscode.Map(err))
		return
	}

	utils.WriteImage(w, image.Data(), http.StatusOK)
}

// GetImageById godoc
// @Summary      Получить изображение по ID
// @Tags         images
// @Produce      application/octet-stream
// @Security     BearerAuth
// @Param        image_id  path  string  true  "ID изображения (UUID)"  format(uuid)
// @Success      200  {file}    file  "Бинарные данные изображения"
// @Failure      400  {object}  view.ErrorResponse
// @Failure      404  {object}  view.ErrorResponse
// @Failure      500  {object}  view.ErrorResponse
// @Router       /api/v1/image/{image_id} [get]
func (i ImageTransport) GetImageById(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(mux.Vars(r)[imageIdParam])
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), http.StatusBadRequest)
		return
	}

	image, err := i.usecase.FindImageById(r.Context(), id)
	if err != nil {
		utils.WriteJson(w, view.NewErrorResponse(err), statuscode.Map(err))
		return
	}

	utils.WriteImage(w, image.Data(), http.StatusOK)
}

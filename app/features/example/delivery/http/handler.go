package http_delivery

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/banggibima/kong-rmq-service/app/domain/example_domain"
	"github.com/banggibima/kong-rmq-service/app/features/example/usecase"
	"github.com/banggibima/kong-rmq-service/pkg/logger"
	"github.com/banggibima/kong-rmq-service/pkg/response"
)

type ExampleHandler struct {
	usecase example_domain.ExampleUsecase
}

func NewExampleHandler(uc example_domain.ExampleUsecase) *ExampleHandler {
	return &ExampleHandler{usecase: uc}
}

// RegisterRoutes mendaftarkan semua endpoint fitur example ke router.
// Pola path mengikuti aturan micro-template: micro/[nama-micro]/[fungsi]/[version]?
func (h *ExampleHandler) RegisterRoutes(r *mux.Router) {
	sub := r.PathPrefix("/micro/kong-rmq-service").Subrouter()
	sub.Use(RequestIDMiddleware, LoggingMiddleware)

	sub.HandleFunc("/example", h.Create).Methods(http.MethodPost)
	sub.HandleFunc("/example", h.List).Methods(http.MethodGet)
	sub.HandleFunc("/example/{id}", h.GetByID).Methods(http.MethodGet)
}

func (h *ExampleHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req example_domain.CreateExampleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "body tidak valid")
		return
	}
	if req.Name == "" {
		response.BadRequest(w, "name wajib diisi")
		return
	}

	entity, err := h.usecase.Create(r.Context(), req)
	if err != nil {
		logger.Error(r.Context(), "gagal create example", err, nil)
		response.InternalError(w, "gagal membuat data")
		return
	}

	response.Created(w, entity)
}

func (h *ExampleHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.BadRequest(w, "id tidak valid")
		return
	}

	entity, err := h.usecase.GetByID(r.Context(), id)
	if err != nil {
		if err == usecase.ErrNotFound {
			response.NotFound(w, "data tidak ditemukan")
			return
		}
		logger.Error(r.Context(), "gagal get example", err, map[string]interface{}{"id": id})
		response.InternalError(w, "gagal mengambil data")
		return
	}

	response.Success(w, entity)
}

func (h *ExampleHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	list, err := h.usecase.List(r.Context(), limit, offset)
	if err != nil {
		logger.Error(r.Context(), "gagal list example", err, nil)
		response.InternalError(w, "gagal mengambil data")
		return
	}

	response.Success(w, list)
}

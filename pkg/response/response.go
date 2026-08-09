package response

import (
	"encoding/json"
	"net/http"

	"github.com/banggibima/kong-rmq-service/app/constants"
)

// Envelope adalah format response standar yang konsisten untuk semua endpoint,
// baik yang lewat Kong (public) maupun dipanggil antar microservice.
type Envelope struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func JSON(w http.ResponseWriter, httpStatus int, code, message string, data interface{}) {
	w.Header().Set(constants.HeaderContentType, constants.ContentTypeJSON)
	w.WriteHeader(httpStatus)
	_ = json.NewEncoder(w).Encode(Envelope{
		Code:    code,
		Message: message,
		Data:    data,
	})
}

func Success(w http.ResponseWriter, data interface{}) {
	JSON(w, http.StatusOK, constants.CodeSuccess, "success", data)
}

func Created(w http.ResponseWriter, data interface{}) {
	JSON(w, http.StatusCreated, constants.CodeSuccess, "created", data)
}

func BadRequest(w http.ResponseWriter, message string) {
	JSON(w, http.StatusBadRequest, constants.CodeBadRequest, message, nil)
}

func NotFound(w http.ResponseWriter, message string) {
	JSON(w, http.StatusNotFound, constants.CodeNotFound, message, nil)
}

func InternalError(w http.ResponseWriter, message string) {
	JSON(w, http.StatusInternalServerError, constants.CodeInternalError, message, nil)
}

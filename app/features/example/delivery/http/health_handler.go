package http_delivery

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/banggibima/kong-rmq-service/pkg/response"
)

// RegisterHealthRoute mendaftarkan endpoint /healthz yang dipakai Kong
// (upstream health check) maupun orchestrator (Docker/Kubernetes) untuk
// mengetahui apakah service ini siap menerima traffic.
func RegisterHealthRoute(r *mux.Router) {
	r.HandleFunc("/healthz", func(w http.ResponseWriter, req *http.Request) {
		response.Success(w, map[string]string{"status": "UP"})
	}).Methods(http.MethodGet)
}

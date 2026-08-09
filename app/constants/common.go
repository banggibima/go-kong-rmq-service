package constants

const (
	// Header keys yang dikirim Kong / dipakai antar service
	HeaderRequestID     = "X-Request-Id"
	HeaderAuthUserID    = "X-Authenticated-Userid"
	HeaderForwardedFor  = "X-Forwarded-For"
	HeaderContentType   = "Content-Type"
	ContentTypeJSON     = "application/json"

	// Context keys
	CtxKeyRequestID = "request_id"

	// Response code (standar internal, konsisten dgn pola pikachu)
	CodeSuccess        = "00"
	CodeBadRequest      = "400"
	CodeUnauthorized    = "401"
	CodeNotFound        = "404"
	CodeInternalError   = "500"
	CodeDuplicateData   = "409"

	// Status entity
	StatusActive   = "ACTIVE"
	StatusInactive = "INACTIVE"
)

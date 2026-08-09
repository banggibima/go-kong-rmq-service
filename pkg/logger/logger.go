package logger

import (
	"context"
	"os"

	"github.com/sirupsen/logrus"
	"github.com/banggibima/kong-rmq-service/app/constants"
)

var log = logrus.New()

// Init menyiapkan logger dalam format JSON supaya gampang di-parse
// oleh Filebeat/Logstash lalu ditampilkan di Kibana.
func Init(level string) {
	log.SetOutput(os.Stdout)
	log.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: "2006-01-02T15:04:05.000Z07:00",
		FieldMap: logrus.FieldMap{
			logrus.FieldKeyTime:  "@timestamp",
			logrus.FieldKeyLevel: "level",
			logrus.FieldKeyMsg:   "message",
		},
	})

	lvl, err := logrus.ParseLevel(level)
	if err != nil {
		lvl = logrus.InfoLevel
	}
	log.SetLevel(lvl)
}

// WithContext menyisipkan request_id (kalau ada di context) ke setiap log line,
// supaya di Kibana bisa gampang trace 1 request dari ujung ke ujung.
func WithContext(ctx context.Context) *logrus.Entry {
	fields := logrus.Fields{}
	if ctx != nil {
		if reqID, ok := ctx.Value(constants.CtxKeyRequestID).(string); ok && reqID != "" {
			fields["request_id"] = reqID
		}
	}
	return log.WithFields(fields)
}

func Info(ctx context.Context, msg string, fields logrus.Fields) {
	WithContext(ctx).WithFields(fields).Info(msg)
}

func Error(ctx context.Context, msg string, err error, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	if err != nil {
		fields["error"] = err.Error()
	}
	WithContext(ctx).WithFields(fields).Error(msg)
}

func Warn(ctx context.Context, msg string, fields logrus.Fields) {
	WithContext(ctx).WithFields(fields).Warn(msg)
}

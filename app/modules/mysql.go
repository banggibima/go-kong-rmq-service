package modules

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func mustDSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Asia%%2FJakarta&interpolateParams=true",
		viper.GetString("mysql.user"),
		viper.GetString("mysql.password"),
		viper.GetString("mysql.host"),
		viper.GetInt("mysql.port"),
		viper.GetString("mysql.db_name"),
	)
}

// InitMySQL membuka koneksi MySQL pakai GORM dengan connection pool
// yang bisa dituning lewat config/env.json (untuk light vs heavy traffic).
func InitMySQL() error {
	db, err := gorm.Open(mysql.Open(mustDSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return fmt.Errorf("gagal konek mysql: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("gagal ambil sql.DB dari gorm: %w", err)
	}

	sqlDB.SetMaxOpenConns(viper.GetInt("mysql.max_open_conn"))
	sqlDB.SetMaxIdleConns(viper.GetInt("mysql.max_idle_conn"))
	sqlDB.SetConnMaxLifetime(time.Duration(viper.GetInt("mysql.conn_max_lifetime_minutes")) * time.Minute)

	DB = db
	return nil
}

package repo

import (
	"fmt"
	"gin-ops/internal/config"
	"gin-ops/internal/model"
	"gin-ops/pkg/gorm_logger"
	"go.uber.org/zap"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDatabase() error {
	var err error

	mysqlConfig := config.Conf.MysqlConfig
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		mysqlConfig.Username,
		mysqlConfig.Password,
		mysqlConfig.Host,
		mysqlConfig.Port,
		mysqlConfig.Dbname,
	)

	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		// 这里替换成 zap 日志
		Logger: gorm_logger.NewGormZapLogger(),
	})
	if err != nil {
		return fmt.Errorf("failed to connect database: %w", err)
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}

	sqlDB.SetMaxIdleConns(mysqlConfig.MaxIdleConns)
	sqlDB.SetMaxOpenConns(mysqlConfig.MaxOpenConns)
	maxLifetime, err := time.ParseDuration(mysqlConfig.MaxLifetime)
	if err != nil {
		return err
	}
	sqlDB.SetConnMaxLifetime(maxLifetime)

	err = DB.AutoMigrate(
		&model.User{},
		&model.Role{},
		&model.UserRole{},
		&model.RolePermission{},
		&model.Permission{},
	)
	if err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	zap.L().Info("MySQL database initialized successfully")
	return nil
}

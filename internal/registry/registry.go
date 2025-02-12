package registry

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/shopxr-lib/hera-product-configurator-server/handler/server"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/modules/configuration_session"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/modules/product_set"
	configuration_sessionPkg "github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/configuration_session"
	contactPkg "github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/contact"
	product_setPkg "github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/product_set"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Registry struct {
	ConfigurationSessionHandler *server.ConfigurationSessionHandler
	ProductSetHandler           *server.ProductSetHandler
}

func NewRegistry(logger *slog.Logger) *Registry {
	reg := &Registry{}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: NewGormLogger(
			WithLogger(logger),
		),
	})
	if err != nil {
		panic(fmt.Sprintf("failed to connect database: %+v", err))
	}

	configurationSessionAccessor := configuration_sessionPkg.NewAccessor(db)
	productSetAccessor := product_setPkg.NewAccessor(db)
	contactAccessor := contactPkg.NewAccessor(db)

	configurationSessionModule := configuration_session.NewModule(configurationSessionAccessor, contactAccessor)
	productSetModule := product_set.NewModule(productSetAccessor)

	reg.ConfigurationSessionHandler = server.NewConfigurationSessionHandler(configurationSessionModule)
	reg.ProductSetHandler = server.NewProductSetHandler(productSetModule)

	return reg
}

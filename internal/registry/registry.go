package registry

import (
	"database/sql"
	"fmt"
	"log/slog"
	"os"

	"github.com/sendgrid/sendgrid-go"
	"github.com/shopxr-lib/hera-product-configurator-server/handler/server"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/modules/configuration_session"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/modules/product_set"
	clientPkg "github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/client"
	configuration_sessionPkg "github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/configuration_session"
	contactPkg "github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/contact"
	product_setPkg "github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/product_set"
	sendgridPkg "github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/sendgrid"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Registry struct {
	ConfigurationSessionHandler *server.ConfigurationSessionHandler
	ProductSetHandler           *server.ProductSetHandler
}

func NewRegistry(logger *slog.Logger) *Registry {
	reg := &Registry{}

	databaseURL := os.Getenv("DATABASE_URL")
	sqlDB, err := sql.Open("pgx", databaseURL)
	if err != nil {
		panic(fmt.Sprintf("[sql] failed to connect database: %+v", err))
	}

	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn: sqlDB,
	}), &gorm.Config{
		Logger: NewGormLogger(
			WithLogger(logger),
		),
	})
	if err != nil {
		panic(fmt.Sprintf("[gorm] failed to connect database: %+v", err))
	}

	sendgridClient := sendgrid.NewSendClient(config.GetSendgridApiKey())

	configurationSessionAccessor := configuration_sessionPkg.NewAccessor(db)
	productSetAccessor := product_setPkg.NewAccessor(db)
	contactAccessor := contactPkg.NewAccessor(db)
	clientAccessor := clientPkg.NewAccessor(db)
	sendgridAccessor := sendgridPkg.NewAccessor(sendgridClient)

	sendgridManager := sendgridPkg.NewManager(sendgridAccessor)

	configurationSessionModule := configuration_session.NewModule(
		configurationSessionAccessor,
		contactAccessor,
		clientAccessor,
		sendgridManager,
	)
	productSetModule := product_set.NewModule(productSetAccessor)

	reg.ConfigurationSessionHandler = server.NewConfigurationSessionHandler(configurationSessionModule)
	reg.ProductSetHandler = server.NewProductSetHandler(productSetModule)

	return reg
}

package registry

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/sendgrid/sendgrid-go"
	"github.com/shopxr-lib/hera-product-configurator-server/handler/server"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/database"
	auth "github.com/shopxr-lib/hera-product-configurator-server/internal/modules/auth"

	"github.com/shopxr-lib/hera-product-configurator-server/internal/modules/configuration_session"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/modules/contact"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/modules/product_set"
	clientPkg "github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/client"
	configuration_sessionPkg "github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/configuration_session"
	contactPkg "github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/contact"
	product_setPkg "github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/product_set"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/respond_io"
	sendgridPkg "github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/sendgrid"
	user "github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/user"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/config"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/httputil"
)

type Registry struct {
	ConfigurationSessionHandler *server.ConfigurationSessionHandler
	AuthHandler                 *server.AuthHandler
	ProductSetHandler           *server.ProductSetHandler
	ContactHandler              *server.ContactHandler
}

func NewRegistry(logger *slog.Logger) *Registry {
	reg := &Registry{}

	db, err := database.ConnectDB()
	if err != nil {
		panic(fmt.Sprintf("[database] Connection failed: %+v", err))
	}
	fmt.Println("[database] Connection Successful")

	sendgridClient := sendgrid.NewSendClient(config.GetSendgridApiKey())
	configurationSessionAccessor := configuration_sessionPkg.NewAccessor(db)
	productSetAccessor := product_setPkg.NewAccessor(db)
	contactAccessor := contactPkg.NewAccessor(db)
	clientAccessor := clientPkg.NewAccessor(db)
	sendgridAccessor := sendgridPkg.NewAccessor(sendgridClient)
	userAccessor := user.NewAccessor(db)
	respondIOClient := httputil.NewHTTPClient(
		"respond_io",
		15*time.Second,
		config.GetRespondApiUrl(),
		config.GetRespondApiKey(),
	)
	respondIOAccesor := respond_io.NewAccessor(respondIOClient)
	sendgridManager := sendgridPkg.NewManager(sendgridAccessor)
	respondIOManager := respond_io.NewManager(respondIOAccesor)

	configurationSessionModule := configuration_session.NewModule(
		configurationSessionAccessor,
		contactAccessor,
		clientAccessor,
		sendgridManager,
		userAccessor,
		respondIOManager,
	)
	productSetModule := product_set.NewModule(productSetAccessor)
	authModule := auth.NewModule(
		userAccessor,
		sendgridManager,
	)
	contactModule := contact.NewModule(
		contactAccessor,
		userAccessor,
		configurationSessionAccessor,
	)
	reg.ConfigurationSessionHandler = server.NewConfigurationSessionHandler(configurationSessionModule)
	reg.AuthHandler = server.NewAuthHandler(authModule)
	reg.ProductSetHandler = server.NewProductSetHandler(productSetModule)
	reg.ContactHandler = server.NewContactHandler(contactModule)
	return reg
}

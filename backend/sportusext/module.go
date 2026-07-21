package sportusext

import (
	entities "github.com/sneat-co/sneat-core-modules/generic/entities"
	"github.com/sneat-co/sneat-go-core/extension"
	"github.com/sneat-co/sportus/backend/api4sportus"
	"github.com/sneat-co/sportus/backend/const4sportus"
)

// Extension returns the Sportus extension config and registers its entities.
func Extension() extension.Config {
	entities.Register(
		entities.Entity{Name: "Spot", AllowCreate: true, AllowUpdate: true},
	)
	return extension.NewExtension(const4sportus.ExtensionID,
		extension.RegisterRoutes(api4sportus.RegisterRoutes),
	)
}

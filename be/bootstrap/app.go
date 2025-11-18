package bootstrap

import (
	"github.com/goravel/framework/foundation"

	"bangkaliandra/config"
)

func Boot() {
	app := foundation.NewApplication()

	// Bootstrap the application
	app.Boot()

	// Bootstrap the config.
	config.Boot()
}

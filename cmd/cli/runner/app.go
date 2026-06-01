package runner

import (
	"github.com/miqdadyyy/flaggo"

	clihandler "github.com/miqdadyyy/reviewly/internal/handler/cli"
	cronhandler "github.com/miqdadyyy/reviewly/internal/handler/cron"
	httphandler "github.com/miqdadyyy/reviewly/internal/handler/http"
	workerhandler "github.com/miqdadyyy/reviewly/internal/handler/worker"
	httpmiddleware "github.com/miqdadyyy/reviewly/internal/middleware/http"
	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	"github.com/miqdadyyy/reviewly/internal/pkg/pubsub"
)

// App holds all dependencies resolved by Wire. Each field is exported so
// wire.Struct(new(App), "*") can populate them.
type App struct {
	Config         config.Config
	PubSub         pubsub.IPubSub
	Flaggo         *flaggo.Flaggo
	HTTPHandler    *httphandler.Handler
	WorkerHandler  *workerhandler.Handler
	CronHandler    *cronhandler.Handler
	CLIHandler     *clihandler.Handler
	HTTPMiddleware *httpmiddleware.HttpMiddleware
}

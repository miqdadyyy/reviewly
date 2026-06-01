package runner

import (
	"github.com/miqdadyyy/flaggo"

	clihandler "github.com/Aincrads/go-project-template/internal/handler/cli"
	cronhandler "github.com/Aincrads/go-project-template/internal/handler/cron"
	httphandler "github.com/Aincrads/go-project-template/internal/handler/http"
	workerhandler "github.com/Aincrads/go-project-template/internal/handler/worker"
	httpmiddleware "github.com/Aincrads/go-project-template/internal/middleware/http"
	"github.com/Aincrads/go-project-template/internal/pkg/config"
	"github.com/Aincrads/go-project-template/internal/pkg/pubsub"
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

package workers

type (
	// middlewareContextKey is the type of context keys placed by middleware
	middlewareContextKey string
)

const (
	contextEnvironmentKey middlewareContextKey = "environment"
	contextLoggerKey      middlewareContextKey = "logger"
)

package workers

import (
	"context"
	"fmt"
	"net/http"

	"github.com/caarlos0/env/v11"
)

type (
	// Environment mirrors default environments set in the container runtime for Cloudflare containers.
	// See the [Containers environment variables] documentation for details.
	//
	// [Containers environment variables]: https://developers.cloudflare.com/containers/platform-details/environment-variables/#runtime-environment-variables
	Environment struct {
		// CloudflareApplicationID is the ID of the Containers application
		CloudflareApplicationID string `env:"CLOUDFLARE_APPLICATION_ID"`

		// CloudflareCountryA2 is the the [ISO 3166-1 Alpha 2 code] of a country the container is placed in.
		//
		// [ISO 3166-1 Alpha 2 code]: https://www.iso.org/obp/ui/#search
		CloudflareCountryA2 string `env:"CLOUDFLARE_COUNTRY_A2"`

		// CloudflareLocation is a name of a location the container is placed in
		CloudflareLocation string `env:"CLOUDFLARE_LOCATION"`
		// CloudflareRegion is a region name
		CloudflareRegion string `env:"CLOUDFLARE_REGION"`
		// CloudflareDurableObjectID the ID of the Durable Object instance that the container is bound to. You can use this to identify particular container instances on the dashboard.
		CloudflareDurableObjectID string `env:"CLOUDFLARE_DURABLE_OBJECT_ID"`
	}

	environmentMiddleware struct {
		env Environment
	}
)

func NewEnvironmentMiddleware() (*environmentMiddleware, error) {
	middleware := new(environmentMiddleware)

	err := env.Parse(&middleware.env)
	if err != nil {
		return nil, fmt.Errorf("failed to parse environment: %w", err)
	}

	return middleware, nil
}

// SetEnvironment sets the Workers Environment on the request context
func (e *environmentMiddleware) SetEnvironmentHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			ctx := setWorkersEnvironment(r.Context(), e.env)
			next.ServeHTTP(w, r.WithContext(ctx))
		},
	)
}

// setWorkersEnvironment retrieves the Workers environment variables from a context.
func setWorkersEnvironment(ctx context.Context, environment Environment) context.Context {
	return context.WithValue(ctx, contextEnvironmentKey, environment)
}

// GetEnvironment retrieves the Workers environment variables from a context.
func GetWorkersEnvironment(ctx context.Context) (env Environment, ok bool) {
	env, ok = ctx.Value(contextEnvironmentKey).(Environment)

	return env, ok
}

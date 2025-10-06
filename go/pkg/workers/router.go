package workers

import (
	"fmt"
	"net/http"
)

type (
	httpRouter struct {
		mux *http.ServeMux

		env Environment
	}

	RouterOpts func(r *httpRouter) error
)

func NewRouter(opts ...RouterOpts) (*httpRouter, error) {
	r := httpRouter{
		mux: http.NewServeMux(),
		env: Environment{},
	}

	for idx, opt := range opts {
		err := opt(&r)
		if err != nil {
			return nil, fmt.Errorf("failed to apply option at idx %d: %w", idx, err)
		}
	}
	return &r, nil
}

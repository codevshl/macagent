// Package transport: service discovery abstraction.
// Phase 1 fallback returns configured URL directly.
// Later you can implement Bonjour/ZeroConf here.
package transport

import "macagent/core/config"

type Resolver interface {
	Resolve() (string, error)
}

type StaticResolver struct {
	cfg config.Config
}

func NewStaticResolver(cfg config.Config) *StaticResolver {
	return &StaticResolver{cfg: cfg}
}

func (r *StaticResolver) Resolve() (string, error) {
	// Phase 1: just return cfg.ServerURL. Replace with Bonjour later.
	return r.cfg.ServerURL, nil
}

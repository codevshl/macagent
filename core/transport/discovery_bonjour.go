// Package transport: Bonjour discovery scaffolding for later phases.
// Uses zeroconf browser to resolve the iPhone service.
// You can wire this in once your iPhone app advertises a service.
package transport

import (
	"context"
	"time"

	"macagent/core/config"

	"github.com/grandcat/zeroconf"
)

type BonjourResolver struct {
	service string // e.g., config.BonjourServiceType
}

func NewBonjourResolver() *BonjourResolver {
	return &BonjourResolver{service: config.BonjourServiceType}
}

func (b *BonjourResolver) ResolveOnce(timeout time.Duration) (hostPort string, err error) {
	resolver, err := zeroconf.NewResolver(nil)
	if err != nil {
		return "", err
	}
	entries := make(chan *zeroconf.ServiceEntry)
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	var result string
	go func() {
		for e := range entries {
			if len(e.AddrIPv4) > 0 {
				result = e.AddrIPv4[0].String() + ":" + string(rune(e.Port))
				break
			}
		}
	}()

	err = resolver.Browse(ctx, b.service, "local.", entries)
	if err != nil {
		return "", err
	}
	<-ctx.Done()
	return result, nil
}

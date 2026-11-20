package main

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

// index is the package registry: each package's direct dependencies.
var index = map[string][]string{
	"webapp":    {"router", "orm", "logging"},
	"router":    {"urlparse"},
	"orm":       {"sqldriver", "logging"},
	"sqldriver": {"tls"},
	"logging":   nil,
	"urlparse":  nil,
	"tls":       nil,
}

// fetchManifest downloads one package's manifest from the registry and
// returns its direct dependencies.
func fetchManifest(ctx context.Context, pkg string) ([]string, error) {
	select {
	case <-time.After(20 * time.Millisecond):
		return index[pkg], nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// resolve returns root and every package it depends on, directly or not,
// sorted. It downloads at most limit manifests at a time, so as not to
// overload the registry, and the first failed download calls off the rest.
func resolve(ctx context.Context, root string, limit int) ([]string, error) {
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(limit)

	var mu sync.Mutex
	seen := map[string]bool{root: true}
	var visit func(pkg string) error
	visit = func(pkg string) error {
		deps, err := fetchManifest(ctx, pkg)
		if err != nil {
			return fmt.Errorf("%s: %w", pkg, err)
		}
		for _, d := range deps {
			mu.Lock()
			isNew := !seen[d]
			seen[d] = true
			mu.Unlock()
			if isNew {
				g.Go(func() error { return visit(d) })
			}
		}
		return nil
	}

	g.Go(func() error { return visit(root) })
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return slices.Sorted(maps.Keys(seen)), nil
}

func main() {
	pkgs, err := resolve(context.Background(), "webapp", 2)
	if err != nil {
		fmt.Println("resolve failed:", err)
		return
	}
	fmt.Println(len(pkgs), "packages:", pkgs)
}

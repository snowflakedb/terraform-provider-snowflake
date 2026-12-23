// Package registration records generated resource and data source constructors for the production provider or the acceptance provider.
package registration

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Target chooses which provider serves a generated constructor.
type Target int

const (
	Production Target = iota
	Acceptance
)

// Registry holds constructors for one kind of generated object, such as a resource or a data source.
type Registry struct {
	kind       string
	production map[string]func() *schema.Resource
	acceptance map[string]func() *schema.Resource
}

// New returns an empty registry. kind is the noun in the panic for a duplicate name, such as "resource".
func New(kind string) *Registry {
	return &Registry{
		kind:       kind,
		production: map[string]func() *schema.Resource{},
		acceptance: map[string]func() *schema.Resource{},
	}
}

// Register adds a constructor. A name that is already present in either provider panics.
func (r *Registry) Register(target Target, name string, ctor func() *schema.Resource) {
	if _, exists := r.production[name]; exists {
		panic(fmt.Sprintf("%s %q is already registered", r.kind, name))
	}
	if _, exists := r.acceptance[name]; exists {
		panic(fmt.Sprintf("%s %q is already registered", r.kind, name))
	}
	switch target {
	case Production:
		r.production[name] = ctor
	case Acceptance:
		r.acceptance[name] = ctor
	default:
		panic(fmt.Sprintf("unknown %s registration target %d", r.kind, target))
	}
}

// Forget removes a name from both provider maps. Tests use it to drop a constructor they registered.
func (r *Registry) Forget(name string) {
	delete(r.production, name)
	delete(r.acceptance, name)
}

// Production returns the constructors registered for the production provider.
func (r *Registry) Production() map[string]*schema.Resource {
	return instantiate(r.production)
}

// Acceptance returns the constructors registered for the acceptance provider.
func (r *Registry) Acceptance() map[string]*schema.Resource {
	return instantiate(r.acceptance)
}

func instantiate(registered map[string]func() *schema.Resource) map[string]*schema.Resource {
	out := make(map[string]*schema.Resource, len(registered))
	for name, ctor := range registered {
		out[name] = ctor()
	}
	return out
}

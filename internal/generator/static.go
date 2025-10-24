package generator

import (
	"context"

	"github.com/cto-new/modbus-simulator/internal/register"
)

type StaticConfig struct {
	Value  uint16   `json:"value" yaml:"value"`
	Values []uint16 `json:"values,omitempty" yaml:"values,omitempty"`
}

type StaticGenerator struct {
	store        *register.Store
	registerType register.RegisterType
	address      uint16
	value        uint16
}

func NewStaticGenerator(store *register.Store, rt register.RegisterType, address uint16, value uint16) *StaticGenerator {
	return &StaticGenerator{
		store:        store,
		registerType: rt,
		address:      address,
		value:        value,
	}
}

func (g *StaticGenerator) Start(ctx context.Context) {
	g.store.SetUint16Value(g.registerType, g.address, g.value)
	<-ctx.Done()
}

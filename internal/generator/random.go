package generator

import (
	"context"
	"math"
	"math/rand"
	"time"

	"github.com/cto-new/modbus-simulator/internal/register"
)

type UniformRandomConfig struct {
	Min uint16 `json:"min" yaml:"min"`
	Max uint16 `json:"max" yaml:"max"`
}

type UniformRandomGenerator struct {
	store          *register.Store
	registerType   register.RegisterType
	address        uint16
	min            uint16
	max            uint16
	updateInterval time.Duration
	rng            *rand.Rand
}

func NewUniformRandomGenerator(store *register.Store, rt register.RegisterType, address uint16, cfg *UniformRandomConfig, interval time.Duration) *UniformRandomGenerator {
	if interval <= 0 {
		interval = 100 * time.Millisecond
	}

	min := cfg.Min
	max := cfg.Max
	if min > max {
		min, max = max, min
	}

	return &UniformRandomGenerator{
		store:          store,
		registerType:   rt,
		address:        address,
		min:            min,
		max:            max,
		updateInterval: interval,
		rng:            rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (g *UniformRandomGenerator) Start(ctx context.Context) {
	ticker := time.NewTicker(g.updateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			delta := int(g.max) - int(g.min) + 1
			value := uint16(int(g.min) + g.rng.Intn(delta))
			g.store.SetUint16Value(g.registerType, g.address, value)
		}
	}
}

type GaussianRandomConfig struct {
	Mean   float64 `json:"mean" yaml:"mean"`
	StdDev float64 `json:"std_dev" yaml:"std_dev"`
}

type GaussianRandomGenerator struct {
	store          *register.Store
	registerType   register.RegisterType
	address        uint16
	mean           float64
	stdDev         float64
	updateInterval time.Duration
	rng            *rand.Rand
}

func NewGaussianRandomGenerator(store *register.Store, rt register.RegisterType, address uint16, cfg *GaussianRandomConfig, interval time.Duration) *GaussianRandomGenerator {
	if interval <= 0 {
		interval = 100 * time.Millisecond
	}

	return &GaussianRandomGenerator{
		store:          store,
		registerType:   rt,
		address:        address,
		mean:           cfg.Mean,
		stdDev:         cfg.StdDev,
		updateInterval: interval,
		rng:            rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (g *GaussianRandomGenerator) Start(ctx context.Context) {
	ticker := time.NewTicker(g.updateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			val := g.rng.NormFloat64()*g.stdDev + g.mean
			val = math.Max(0, math.Min(65535, val))
			g.store.SetUint16Value(g.registerType, g.address, uint16(val))
		}
	}
}

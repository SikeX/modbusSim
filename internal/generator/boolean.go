package generator

import (
	"context"
	"math/rand"
	"time"

	"github.com/cto-new/modbus-simulator/internal/register"
)

type BooleanStaticConfig struct {
	Value bool `json:"value" yaml:"value"`
}

type BooleanStaticGenerator struct {
	store          *register.Store
	registerType   register.RegisterType
	address        uint16
	value          bool
	updateInterval time.Duration
}

func NewBooleanStaticGenerator(store *register.Store, rt register.RegisterType, address uint16, cfg *BooleanStaticConfig, interval time.Duration) *BooleanStaticGenerator {
	if interval <= 0 {
		interval = time.Second
	}

	return &BooleanStaticGenerator{
		store:          store,
		registerType:   rt,
		address:        address,
		value:          cfg.Value,
		updateInterval: interval,
	}
}

func (g *BooleanStaticGenerator) Start(ctx context.Context) {
	g.store.SetBooleanValue(g.registerType, g.address, g.value)

	ticker := time.NewTicker(g.updateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

type BooleanRandomFlipConfig struct {
	Probability float64 `json:"probability" yaml:"probability"`
}

type BooleanRandomFlipGenerator struct {
	store          *register.Store
	registerType   register.RegisterType
	address        uint16
	probability    float64
	updateInterval time.Duration
	rng            *rand.Rand
	currentState   bool
}

func NewBooleanRandomFlipGenerator(store *register.Store, rt register.RegisterType, address uint16, cfg *BooleanRandomFlipConfig, interval time.Duration) *BooleanRandomFlipGenerator {
	if interval <= 0 {
		interval = 100 * time.Millisecond
	}

	return &BooleanRandomFlipGenerator{
		store:          store,
		registerType:   rt,
		address:        address,
		probability:    cfg.Probability,
		updateInterval: interval,
		rng:            rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (g *BooleanRandomFlipGenerator) Start(ctx context.Context) {
	ticker := time.NewTicker(g.updateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if g.rng.Float64() < g.probability {
				g.currentState = !g.currentState
			}
			g.store.SetBooleanValue(g.registerType, g.address, g.currentState)
		}
	}
}

type BooleanPeriodicConfig struct {
	Period time.Duration `json:"period" yaml:"period"`
}

type BooleanPeriodicGenerator struct {
	store          *register.Store
	registerType   register.RegisterType
	address        uint16
	period         time.Duration
	updateInterval time.Duration
	currentState   bool
}

func NewBooleanPeriodicGenerator(store *register.Store, rt register.RegisterType, address uint16, cfg *BooleanPeriodicConfig, interval time.Duration) *BooleanPeriodicGenerator {
	if interval <= 0 {
		interval = 100 * time.Millisecond
	}

	return &BooleanPeriodicGenerator{
		store:          store,
		registerType:   rt,
		address:        address,
		period:         cfg.Period,
		updateInterval: interval,
	}
}

func (g *BooleanPeriodicGenerator) Start(ctx context.Context) {
	periodTicker := time.NewTicker(g.period)
	updateTicker := time.NewTicker(g.updateInterval)
	defer periodTicker.Stop()
	defer updateTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-periodTicker.C:
			g.currentState = !g.currentState
		case <-updateTicker.C:
			g.store.SetBooleanValue(g.registerType, g.address, g.currentState)
		}
	}
}

type BooleanPulseConfig struct {
	DutyCycle float64       `json:"duty_cycle" yaml:"duty_cycle"`
	Period    time.Duration `json:"period" yaml:"period"`
}

type BooleanPulseGenerator struct {
	store          *register.Store
	registerType   register.RegisterType
	address        uint16
	dutyCycle      float64
	period         time.Duration
	updateInterval time.Duration
	startTime      time.Time
}

func NewBooleanPulseGenerator(store *register.Store, rt register.RegisterType, address uint16, cfg *BooleanPulseConfig, interval time.Duration) *BooleanPulseGenerator {
	if interval <= 0 {
		interval = 100 * time.Millisecond
	}

	return &BooleanPulseGenerator{
		store:          store,
		registerType:   rt,
		address:        address,
		dutyCycle:      cfg.DutyCycle,
		period:         cfg.Period,
		updateInterval: interval,
		startTime:      time.Now(),
	}
}

func (g *BooleanPulseGenerator) Start(ctx context.Context) {
	ticker := time.NewTicker(g.updateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			elapsed := time.Since(g.startTime)
			positionInPeriod := float64(elapsed%g.period) / float64(g.period)

			state := positionInPeriod < g.dutyCycle

			g.store.SetBooleanValue(g.registerType, g.address, state)
		}
	}
}

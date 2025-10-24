package generator

import (
	"context"
	"math/rand"
	"time"

	"github.com/cto-new/modbus-simulator/internal/register"
)

type RandomWalkConfig struct {
	StartValue uint16 `json:"start_value" yaml:"start_value"`
	StepMin    int    `json:"step_min" yaml:"step_min"`
	StepMax    int    `json:"step_max" yaml:"step_max"`
	Min        uint16 `json:"min" yaml:"min"`
	Max        uint16 `json:"max" yaml:"max"`
	Mode       string `json:"mode" yaml:"mode"`
}

type RandomWalkGenerator struct {
	store          *register.Store
	registerType   register.RegisterType
	address        uint16
	minStep        int
	maxStep        int
	minValue       int
	maxValue       int
	mode           string
	updateInterval time.Duration
	currentValue   int
	rng            *rand.Rand
	direction      int
}

func NewRandomWalkGenerator(store *register.Store, rt register.RegisterType, address uint16, cfg *RandomWalkConfig, interval time.Duration) *RandomWalkGenerator {
	if interval <= 0 {
		interval = 100 * time.Millisecond
	}

	minStep := cfg.StepMin
	maxStep := cfg.StepMax
	if minStep == 0 && maxStep == 0 {
		minStep = 1
		maxStep = 2
	}
	if minStep > maxStep {
		minStep, maxStep = maxStep, minStep
	}

	return &RandomWalkGenerator{
		store:          store,
		registerType:   rt,
		address:        address,
		minStep:        minStep,
		maxStep:        maxStep,
		minValue:       int(cfg.Min),
		maxValue:       int(cfg.Max),
		mode:           cfg.Mode,
		updateInterval: interval,
		currentValue:   int(cfg.StartValue),
		rng:            rand.New(rand.NewSource(time.Now().UnixNano())),
		direction:      1,
	}
}

func (g *RandomWalkGenerator) Start(ctx context.Context) {
	ticker := time.NewTicker(g.updateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			g.store.SetUint16Value(g.registerType, g.address, uint16(g.currentValue))

			step := g.minStep + g.rng.Intn(g.maxStep-g.minStep+1)
			if g.rng.Float64() < 0.5 {
				step = -step
			}

			g.currentValue += step

			if g.currentValue < g.minValue {
				switch g.mode {
				case "bounce":
					g.currentValue = g.minValue + (g.minValue - g.currentValue)
				case "clamp":
					g.currentValue = g.minValue
				case "wrap":
					g.currentValue = g.maxValue
				}
			}

			if g.currentValue > g.maxValue {
				switch g.mode {
				case "bounce":
					g.currentValue = g.maxValue - (g.currentValue - g.maxValue)
				case "clamp":
					g.currentValue = g.maxValue
				case "wrap":
					g.currentValue = g.minValue
				}
			}
		}
	}
}

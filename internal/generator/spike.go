package generator

import (
	"context"
	"math/rand"
	"time"

	"github.com/cto-new/modbus-simulator/internal/register"
)

type SpikeConfig struct {
	BaseMin          uint16  `json:"base_min" yaml:"base_min"`
	BaseMax          uint16  `json:"base_max" yaml:"base_max"`
	SpikeProbability float64 `json:"spike_probability" yaml:"spike_probability"`
	SpikeAmplitude   float64 `json:"spike_amplitude" yaml:"spike_amplitude"`
	SpikeDuration    int     `json:"spike_duration" yaml:"spike_duration"`
}

type SpikeGenerator struct {
	store            *register.Store
	registerType     register.RegisterType
	address          uint16
	baseMin          uint16
	baseMax          uint16
	spikeProbability float64
	spikeAmplitude   float64
	spikeDuration    int
	updateInterval   time.Duration
	rng              *rand.Rand
	remainingSpike   int
	currentValue     uint16
}

func NewSpikeGenerator(store *register.Store, rt register.RegisterType, address uint16, cfg *SpikeConfig, interval time.Duration) *SpikeGenerator {
	if interval <= 0 {
		interval = 100 * time.Millisecond
	}

	min := cfg.BaseMin
	max := cfg.BaseMax
	if min > max {
		min, max = max, min
	}

	return &SpikeGenerator{
		store:            store,
		registerType:     rt,
		address:          address,
		baseMin:          min,
		baseMax:          max,
		spikeProbability: cfg.SpikeProbability,
		spikeAmplitude:   cfg.SpikeAmplitude,
		spikeDuration:    cfg.SpikeDuration,
		updateInterval:   interval,
		rng:              rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (g *SpikeGenerator) Start(ctx context.Context) {
	ticker := time.NewTicker(g.updateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if g.remainingSpike > 0 {
				g.remainingSpike--
			} else if g.rng.Float64() < g.spikeProbability {
				g.remainingSpike = g.spikeDuration
			}

			baseRange := int(g.baseMax) - int(g.baseMin)
			baseValue := int(g.baseMin)
			if baseRange > 0 {
				baseValue += g.rng.Intn(baseRange + 1)
			}

			value := float64(baseValue)
			if g.remainingSpike > 0 {
				value += g.spikeAmplitude
			}

			if value < 0 {
				value = 0
			}
			if value > 65535 {
				value = 65535
			}

			g.currentValue = uint16(value)
			g.store.SetUint16Value(g.registerType, g.address, g.currentValue)
		}
	}
}

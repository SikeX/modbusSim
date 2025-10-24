package generator

import (
	"context"
	"math"
	"math/rand"
	"time"

	"github.com/cto-new/modbus-simulator/internal/register"
)

type SineConfig struct {
	Amplitude   float64 `json:"amplitude" yaml:"amplitude"`
	Frequency   float64 `json:"frequency" yaml:"frequency"`
	Phase       float64 `json:"phase" yaml:"phase"`
	Offset      float64 `json:"offset" yaml:"offset"`
	NoiseType   string  `json:"noise_type" yaml:"noise_type"`
	NoiseAmount float64 `json:"noise_amount" yaml:"noise_amount"`
}

type SineGenerator struct {
	store          *register.Store
	registerType   register.RegisterType
	address        uint16
	amplitude      float64
	frequency      float64
	phase          float64
	offset         float64
	noiseType      string
	noiseAmount    float64
	updateInterval time.Duration
	startTime      time.Time
	rng            *rand.Rand
}

func NewSineGenerator(store *register.Store, rt register.RegisterType, address uint16, cfg *SineConfig, interval time.Duration) *SineGenerator {
	if interval <= 0 {
		interval = 100 * time.Millisecond
	}

	return &SineGenerator{
		store:          store,
		registerType:   rt,
		address:        address,
		amplitude:      cfg.Amplitude,
		frequency:      cfg.Frequency,
		phase:          cfg.Phase,
		offset:         cfg.Offset,
		noiseType:      cfg.NoiseType,
		noiseAmount:    cfg.NoiseAmount,
		updateInterval: interval,
		startTime:      time.Now(),
		rng:            rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (g *SineGenerator) Start(ctx context.Context) {
	ticker := time.NewTicker(g.updateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			t := time.Since(g.startTime).Seconds()
			sineValue := g.amplitude * math.Sin(2*math.Pi*g.frequency*t+g.phase)

			var noise float64
			if g.noiseType == "gaussian" {
				noise = g.rng.NormFloat64() * g.noiseAmount
			} else if g.noiseType == "uniform" {
				noise = (g.rng.Float64()*2 - 1) * g.noiseAmount
			}

			value := sineValue + noise + g.offset
			value = math.Max(0, math.Min(65535, value))

			g.store.SetUint16Value(g.registerType, g.address, uint16(value))
		}
	}
}

package generator

import (
	"context"
	"time"

	"github.com/cto-new/modbus-simulator/internal/register"
)

type RampConfig struct {
	StartValue uint16 `json:"start_value" yaml:"start_value"`
	EndValue   uint16 `json:"end_value" yaml:"end_value"`
	Step       int    `json:"step" yaml:"step"`
	Mode       string `json:"mode" yaml:"mode"`
}

type RampGenerator struct {
	store          *register.Store
	registerType   register.RegisterType
	address        uint16
	startValue     uint16
	endValue       uint16
	step           int
	mode           string
	updateInterval time.Duration
	currentValue   int
	direction      int
}

func NewRampGenerator(store *register.Store, rt register.RegisterType, address uint16, cfg *RampConfig, interval time.Duration) *RampGenerator {
	if interval <= 0 {
		interval = 100 * time.Millisecond
	}

	if cfg.Step == 0 {
		cfg.Step = 1
	}

	direction := 1
	if cfg.EndValue < cfg.StartValue {
		direction = -1
	}

	return &RampGenerator{
		store:          store,
		registerType:   rt,
		address:        address,
		startValue:     cfg.StartValue,
		endValue:       cfg.EndValue,
		step:           cfg.Step,
		mode:           cfg.Mode,
		updateInterval: interval,
		currentValue:   int(cfg.StartValue),
		direction:      direction,
	}
}

func (g *RampGenerator) Start(ctx context.Context) {
	ticker := time.NewTicker(g.updateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			g.store.SetUint16Value(g.registerType, g.address, uint16(g.currentValue))

			g.currentValue += g.direction * g.step

			if g.direction > 0 && g.currentValue >= int(g.endValue) {
				if g.mode == "reverse" {
					g.direction = -1
					g.currentValue = int(g.endValue)
				} else {
					g.currentValue = int(g.startValue)
				}
			} else if g.direction < 0 && g.currentValue <= int(g.startValue) {
				if g.mode == "reverse" {
					g.direction = 1
					g.currentValue = int(g.startValue)
				} else {
					g.currentValue = int(g.endValue)
				}
			}
		}
	}
}

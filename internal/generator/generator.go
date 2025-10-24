package generator

import (
	"fmt"
	"time"
)

const (
	DefaultNumericInterval = 100 * time.Millisecond
	DefaultBooleanInterval = 100 * time.Millisecond
)

type Kind string

const (
	KindStatic          Kind = "static"
	KindUniformRandom   Kind = "uniform_random"
	KindGaussianRandom  Kind = "gaussian_random"
	KindSine            Kind = "sine"
	KindSpike           Kind = "spike"
	KindRamp            Kind = "ramp"
	KindRandomWalk      Kind = "random_walk"
	KindBooleanStatic   Kind = "boolean_static"
	KindBooleanRandom   Kind = "boolean_random"
	KindBooleanPeriodic Kind = "boolean_periodic"
	KindBooleanPulse    Kind = "boolean_pulse"
)

type KindCategory int

const (
	CategoryNumeric KindCategory = iota
	CategoryBoolean
)

func (k Kind) Category() KindCategory {
	switch k {
	case KindBooleanStatic, KindBooleanRandom, KindBooleanPeriodic, KindBooleanPulse:
		return CategoryBoolean
	default:
		return CategoryNumeric
	}
}

func (k Kind) DisplayName() string {
	switch k {
	case KindStatic:
		return "静态值"
	case KindUniformRandom:
		return "均匀随机"
	case KindGaussianRandom:
		return "高斯随机"
	case KindSine:
		return "正弦波 + 噪声"
	case KindSpike:
		return "偶发尖峰"
	case KindRamp:
		return "渐变斜坡"
	case KindRandomWalk:
		return "随机游走"
	case KindBooleanStatic:
		return "静态值"
	case KindBooleanRandom:
		return "随机翻转"
	case KindBooleanPeriodic:
		return "周期翻转"
	case KindBooleanPulse:
		return "脉冲模式"
	default:
		return "未知"
	}
}

type Config struct {
	Name            string                   `json:"name" yaml:"name"`
	Kind            Kind                     `json:"kind" yaml:"kind"`
	UpdateInterval  time.Duration            `json:"update_interval" yaml:"update_interval"`
	Static          *StaticConfig            `json:"static,omitempty" yaml:"static,omitempty"`
	UniformRandom   *UniformRandomConfig     `json:"uniform_random,omitempty" yaml:"uniform_random,omitempty"`
	GaussianRandom  *GaussianRandomConfig    `json:"gaussian_random,omitempty" yaml:"gaussian_random,omitempty"`
	Sine            *SineConfig              `json:"sine,omitempty" yaml:"sine,omitempty"`
	Spike           *SpikeConfig             `json:"spike,omitempty" yaml:"spike,omitempty"`
	Ramp            *RampConfig              `json:"ramp,omitempty" yaml:"ramp,omitempty"`
	RandomWalk      *RandomWalkConfig        `json:"random_walk,omitempty" yaml:"random_walk,omitempty"`
	BooleanStatic   *BooleanStaticConfig     `json:"boolean_static,omitempty" yaml:"boolean_static,omitempty"`
	BooleanRandom   *BooleanRandomFlipConfig `json:"boolean_random,omitempty" yaml:"boolean_random,omitempty"`
	BooleanPeriodic *BooleanPeriodicConfig   `json:"boolean_periodic,omitempty" yaml:"boolean_periodic,omitempty"`
	BooleanPulse    *BooleanPulseConfig      `json:"boolean_pulse,omitempty" yaml:"boolean_pulse,omitempty"`
}

func (c *Config) Validate() error {
	switch c.Kind.Category() {
	case CategoryNumeric:
		switch c.Kind {
		case KindStatic:
			if c.Static == nil {
				return fmt.Errorf("缺少静态值配置")
			}
		case KindUniformRandom:
			if c.UniformRandom == nil {
				return fmt.Errorf("缺少均匀随机配置")
			}
			if c.UniformRandom.Min > c.UniformRandom.Max {
				c.UniformRandom.Min, c.UniformRandom.Max = c.UniformRandom.Max, c.UniformRandom.Min
			}
		case KindGaussianRandom:
			if c.GaussianRandom == nil {
				return fmt.Errorf("缺少高斯随机配置")
			}
			if c.GaussianRandom.StdDev < 0 {
				c.GaussianRandom.StdDev = -c.GaussianRandom.StdDev
			}
		case KindSine:
			if c.Sine == nil {
				return fmt.Errorf("缺少正弦波配置")
			}
		case KindSpike:
			if c.Spike == nil {
				return fmt.Errorf("缺少尖峰配置")
			}
			if c.Spike.SpikeProbability < 0 {
				c.Spike.SpikeProbability = 0
			}
			if c.Spike.SpikeProbability > 1 {
				c.Spike.SpikeProbability = 1
			}
			if c.Spike.SpikeDuration <= 0 {
				c.Spike.SpikeDuration = 1
			}
		case KindRamp:
			if c.Ramp == nil {
				return fmt.Errorf("缺少斜坡配置")
			}
			if c.Ramp.Step == 0 {
				c.Ramp.Step = 1
			}
		case KindRandomWalk:
			if c.RandomWalk == nil {
				return fmt.Errorf("缺少随机游走配置")
			}
			if c.RandomWalk.StepMin == 0 {
				c.RandomWalk.StepMin = 1
			}
			if c.RandomWalk.StepMax < c.RandomWalk.StepMin {
				c.RandomWalk.StepMax = c.RandomWalk.StepMin
			}
		default:
			return fmt.Errorf("不支持的生成器类型: %s", c.Kind)
		}
	case CategoryBoolean:
		switch c.Kind {
		case KindBooleanStatic:
			if c.BooleanStatic == nil {
				return fmt.Errorf("缺少布尔静态配置")
			}
		case KindBooleanRandom:
			if c.BooleanRandom == nil {
				return fmt.Errorf("缺少随机翻转配置")
			}
			if c.BooleanRandom.Probability < 0 {
				c.BooleanRandom.Probability = 0
			}
			if c.BooleanRandom.Probability > 1 {
				c.BooleanRandom.Probability = 1
			}
		case KindBooleanPeriodic:
			if c.BooleanPeriodic == nil {
				return fmt.Errorf("缺少周期翻转配置")
			}
			if c.BooleanPeriodic.Period <= 0 {
				c.BooleanPeriodic.Period = time.Second
			}
		case KindBooleanPulse:
			if c.BooleanPulse == nil {
				return fmt.Errorf("缺少脉冲配置")
			}
			if c.BooleanPulse.Period <= 0 {
				c.BooleanPulse.Period = time.Second
			}
			if c.BooleanPulse.DutyCycle < 0 {
				c.BooleanPulse.DutyCycle = 0
			}
			if c.BooleanPulse.DutyCycle > 1 {
				c.BooleanPulse.DutyCycle = 1
			}
		default:
			return fmt.Errorf("不支持的布尔生成器类型: %s", c.Kind)
		}
	}

	if c.UpdateInterval < 0 {
		c.UpdateInterval = 0
	}

	return nil
}

func (c Config) Interval(defaultInterval time.Duration) time.Duration {
	if c.UpdateInterval <= 0 {
		return defaultInterval
	}
	return c.UpdateInterval
}

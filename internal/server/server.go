package server

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/cto-new/modbus-simulator/internal/config"
	"github.com/cto-new/modbus-simulator/internal/generator"
	"github.com/cto-new/modbus-simulator/internal/register"
	"github.com/goburrow/serial"
	"github.com/tbrandon/mbserver"
)

var (
	errAlreadyRunning      = errors.New("服务器已在运行")
	errNotRunning          = errors.New("服务器未启动")
	errUnsupportedProtocol = errors.New("不支持的协议类型")
)

type Server struct {
	mu         sync.Mutex
	cfg        config.ServerConfig
	store      *register.Store
	mbServer   *mbserver.Server
	cancel     context.CancelFunc
	generators []*generatorRunner
	running    bool
	logFunc    func(string)
}

type generatorRunner struct {
	start  func(context.Context)
	cancel context.CancelFunc
}

func New(cfg config.ServerConfig, logFunc func(string)) (*Server, error) {
	if err := validateServerConfig(&cfg); err != nil {
		return nil, err
	}

	if logFunc == nil {
		logFunc = func(message string) {
			log.Println(message)
		}
	}

	return &Server{
		cfg:     cfg,
		store:   register.NewStore(),
		logFunc: logFunc,
	}, nil
}

func (s *Server) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return errAlreadyRunning
	}

	s.store = register.NewStore()
	s.mbServer = mbserver.NewServer()
	s.generators = nil

	s.registerStoreHooks()
	s.registerFunctionHandlers()

	if err := s.setupGenerators(); err != nil {
		s.mbServer.Close()
		s.mbServer = nil
		return fmt.Errorf("初始化数据生成器失败: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel

	for _, runner := range s.generators {
		runnerCtx, runnerCancel := context.WithCancel(ctx)
		runner.cancel = runnerCancel
		go runner.start(runnerCtx)
	}

	s.logFunc(fmt.Sprintf("启动从站 '%s' (协议: %s, SlaveID: %d)", s.cfg.Name, strings.ToUpper(string(s.cfg.Protocol)), s.cfg.SlaveID))

	switch s.cfg.Protocol {
	case config.ProtocolTCP:
		addr := fmt.Sprintf("%s:%d", s.cfg.TCP.Address, s.cfg.TCP.Port)
		go func() {
			if err := s.mbServer.ListenTCP(addr); err != nil {
				s.logFunc(fmt.Sprintf("TCP 服务器错误: %v", err))
			}
		}()
		s.logFunc(fmt.Sprintf("TCP 监听地址: %s", addr))

	case config.ProtocolRTU:
		serialCfg := toSerialConfig(s.cfg.RTU)
		go func() {
			if err := s.mbServer.ListenRTU(serialCfg); err != nil {
				s.logFunc(fmt.Sprintf("RTU 服务器错误: %v", err))
			}
		}()
		s.logFunc(fmt.Sprintf("RTU 串口: %s @%d bps", serialCfg.Address, serialCfg.BaudRate))

	default:
		s.cancel()
		s.mbServer.Close()
		s.mbServer = nil
		return errUnsupportedProtocol
	}

	s.running = true
	return nil
}

func (s *Server) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return errNotRunning
	}

	if s.cancel != nil {
		s.cancel()
	}

	for _, runner := range s.generators {
		if runner.cancel != nil {
			runner.cancel()
		}
	}

	s.generators = nil

	if s.mbServer != nil {
		s.mbServer.Close()
		s.mbServer = nil
	}

	s.running = false
	s.logFunc(fmt.Sprintf("从站 '%s' 已停止", s.cfg.Name))
	return nil
}

func (s *Server) IsRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

func (s *Server) Config() config.ServerConfig {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg
}

func (s *Server) UpdateConfig(cfg config.ServerConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return fmt.Errorf("请先停止服务器再更新配置")
	}

	if err := validateServerConfig(&cfg); err != nil {
		return err
	}

	s.cfg = cfg
	return nil
}

func (s *Server) GetSnapshot(rt register.RegisterType) map[uint16]uint16 {
	return s.store.Snapshot(rt)
}

func (s *Server) SetValue(rt register.RegisterType, address uint16, value uint16) error {
	if !rt.IsWritable() {
		return fmt.Errorf("该寄存器类型不可写")
	}
	return s.store.SetUint16Value(rt, address, value)
}

func (s *Server) SetBooleanValue(rt register.RegisterType, address uint16, value bool) error {
	if !rt.IsWritable() {
		return fmt.Errorf("该寄存器类型不可写")
	}
	return s.store.SetBooleanValue(rt, address, value)
}

func (s *Server) registerStoreHooks() {
	s.store.AddBooleanHook(func(rt register.RegisterType, address uint16, value bool) {
		if s.mbServer == nil {
			return
		}

		byteValue := byte(0)
		if value {
			byteValue = 1
		}

		switch rt {
		case register.Coil:
			s.mbServer.Coils[address] = byteValue
		case register.DiscreteInput:
			s.mbServer.DiscreteInputs[address] = byteValue
		}
	})

	s.store.AddUintHook(func(rt register.RegisterType, address uint16, value uint16) {
		if s.mbServer == nil {
			return
		}

		switch rt {
		case register.InputRegister:
			s.mbServer.InputRegisters[address] = value
		case register.HoldingRegister:
			s.mbServer.HoldingRegisters[address] = value
		}
	})
}

func (s *Server) registerFunctionHandlers() {
	s.mbServer.RegisterFunctionHandler(5, s.handleWriteSingleCoil)
	s.mbServer.RegisterFunctionHandler(6, s.handleWriteHoldingRegister)
	s.mbServer.RegisterFunctionHandler(15, s.handleWriteMultipleCoils)
	s.mbServer.RegisterFunctionHandler(16, s.handleWriteMultipleHoldingRegisters)
}

func (s *Server) setupGenerators() error {
	for idx := range s.cfg.Registers {
		regCfg := s.cfg.Registers[idx]

		if err := regCfg.Block.Validate(); err != nil {
			return fmt.Errorf("寄存器块验证失败: %w", err)
		}

		if err := regCfg.Generator.Validate(); err != nil {
			return fmt.Errorf("生成器配置错误: %w", err)
		}

		var interval time.Duration
		if regCfg.Block.Type.IsBoolean() {
			interval = regCfg.Generator.Interval(generator.DefaultBooleanInterval)
		} else {
			interval = regCfg.Generator.Interval(generator.DefaultNumericInterval)
		}

		for offset := uint16(0); offset < regCfg.Block.Count; offset++ {
			address := regCfg.Block.Start + offset
			var startFunc func(context.Context)

			if regCfg.Block.Type.IsBoolean() {
				switch regCfg.Generator.Kind {
				case generator.KindBooleanStatic:
					gen := generator.NewBooleanStaticGenerator(s.store, regCfg.Block.Type, address, regCfg.Generator.BooleanStatic, interval)
					startFunc = gen.Start
				case generator.KindBooleanRandom:
					gen := generator.NewBooleanRandomFlipGenerator(s.store, regCfg.Block.Type, address, regCfg.Generator.BooleanRandom, interval)
					startFunc = gen.Start
				case generator.KindBooleanPeriodic:
					gen := generator.NewBooleanPeriodicGenerator(s.store, regCfg.Block.Type, address, regCfg.Generator.BooleanPeriodic, interval)
					startFunc = gen.Start
				case generator.KindBooleanPulse:
					gen := generator.NewBooleanPulseGenerator(s.store, regCfg.Block.Type, address, regCfg.Generator.BooleanPulse, interval)
					startFunc = gen.Start
				default:
					return fmt.Errorf("不支持的布尔生成器类型: %s", regCfg.Generator.Kind)
				}
			} else {
				switch regCfg.Generator.Kind {
				case generator.KindStatic:
					value := regCfg.Generator.Static.Value
					if int(offset) < len(regCfg.Generator.Static.Values) {
						value = regCfg.Generator.Static.Values[offset]
					}
					gen := generator.NewStaticGenerator(s.store, regCfg.Block.Type, address, value)
					startFunc = gen.Start
				case generator.KindUniformRandom:
					gen := generator.NewUniformRandomGenerator(s.store, regCfg.Block.Type, address, regCfg.Generator.UniformRandom, interval)
					startFunc = gen.Start
				case generator.KindGaussianRandom:
					gen := generator.NewGaussianRandomGenerator(s.store, regCfg.Block.Type, address, regCfg.Generator.GaussianRandom, interval)
					startFunc = gen.Start
				case generator.KindSine:
					gen := generator.NewSineGenerator(s.store, regCfg.Block.Type, address, regCfg.Generator.Sine, interval)
					startFunc = gen.Start
				case generator.KindSpike:
					gen := generator.NewSpikeGenerator(s.store, regCfg.Block.Type, address, regCfg.Generator.Spike, interval)
					startFunc = gen.Start
				case generator.KindRamp:
					gen := generator.NewRampGenerator(s.store, regCfg.Block.Type, address, regCfg.Generator.Ramp, interval)
					startFunc = gen.Start
				case generator.KindRandomWalk:
					gen := generator.NewRandomWalkGenerator(s.store, regCfg.Block.Type, address, regCfg.Generator.RandomWalk, interval)
					startFunc = gen.Start
				default:
					return fmt.Errorf("不支持的生成器类型: %s", regCfg.Generator.Kind)
				}
			}

			s.generators = append(s.generators, &generatorRunner{start: startFunc})
		}
	}

	return nil
}

func (s *Server) handleWriteSingleCoil(_ *mbserver.Server, frame mbserver.Framer) ([]byte, *mbserver.Exception) {
	addr, value := registerAddressAndValue(frame)
	coilValue := value != 0
	if err := s.store.SetBooleanValue(register.Coil, uint16(addr), coilValue); err != nil {
		return nil, &mbserver.IllegalDataAddress
	}
	return frame.GetData()[0:4], &mbserver.Success
}

func (s *Server) handleWriteMultipleCoils(_ *mbserver.Server, frame mbserver.Framer) ([]byte, *mbserver.Exception) {
	addr, numRegs, _ := registerAddressAndNumber(frame)
	valuesBytes := frame.GetData()[5:]

	if len(valuesBytes) == 0 {
		return nil, &mbserver.IllegalDataAddress
	}

	bools := make([]bool, numRegs)
	for i := 0; i < numRegs; i++ {
		byteIndex := i / 8
		bitIndex := uint(i % 8)
		if byteIndex >= len(valuesBytes) {
			break
		}
		bools[i] = ((valuesBytes[byteIndex] >> bitIndex) & 0x01) == 0x01
	}

	if err := s.store.SetBooleans(register.Coil, uint16(addr), bools); err != nil {
		return nil, &mbserver.IllegalDataAddress
	}

	return frame.GetData()[0:4], &mbserver.Success
}

func (s *Server) handleWriteHoldingRegister(_ *mbserver.Server, frame mbserver.Framer) ([]byte, *mbserver.Exception) {
	addr, value := registerAddressAndValue(frame)
	if err := s.store.SetUint16Value(register.HoldingRegister, uint16(addr), value); err != nil {
		return nil, &mbserver.IllegalDataAddress
	}
	return frame.GetData()[0:4], &mbserver.Success
}

func (s *Server) handleWriteMultipleHoldingRegisters(_ *mbserver.Server, frame mbserver.Framer) ([]byte, *mbserver.Exception) {
	addr, numRegs, _ := registerAddressAndNumber(frame)
	valueBytes := frame.GetData()[5:]

	if len(valueBytes)/2 < numRegs {
		return nil, &mbserver.IllegalDataAddress
	}

	values := bytesToUint16(valueBytes)
	if err := s.store.SetUint16(register.HoldingRegister, uint16(addr), values[:numRegs]); err != nil {
		return nil, &mbserver.IllegalDataAddress
	}

	return frame.GetData()[0:4], &mbserver.Success
}

func validateServerConfig(cfg *config.ServerConfig) error {
	if cfg.Name == "" {
		cfg.Name = fmt.Sprintf("从站-%d", cfg.SlaveID)
	}

	if cfg.SlaveID == 0 {
		cfg.SlaveID = 1
	}

	switch cfg.Protocol {
	case config.ProtocolTCP:
		if cfg.TCP == nil {
			cfg.TCP = &config.TCPConfig{Address: "0.0.0.0", Port: 502}
		}
		if cfg.TCP.Address == "" {
			cfg.TCP.Address = "0.0.0.0"
		}
		if cfg.TCP.Port <= 0 {
			cfg.TCP.Port = 502
		}

	case config.ProtocolRTU:
		if cfg.RTU == nil {
			return fmt.Errorf("缺少串口配置")
		}
		if cfg.RTU.Device == "" {
			return fmt.Errorf("串口设备路径不能为空")
		}
		if cfg.RTU.BaudRate == 0 {
			cfg.RTU.BaudRate = 9600
		}
		if cfg.RTU.DataBits == 0 {
			cfg.RTU.DataBits = 8
		}
		if cfg.RTU.StopBits == 0 {
			cfg.RTU.StopBits = 1
		}
		cfg.RTU.Parity = strings.ToUpper(cfg.RTU.Parity)
		if cfg.RTU.Parity == "" {
			cfg.RTU.Parity = "N"
		}
		if !strings.Contains("NEO", cfg.RTU.Parity) {
			return fmt.Errorf("串口校验位必须是 N/E/O")
		}

	default:
		return errUnsupportedProtocol
	}

	return nil
}

func toSerialConfig(cfg *config.RTUConfig) *serial.Config {
	return &serial.Config{
		Address:  cfg.Device,
		BaudRate: cfg.BaudRate,
		DataBits: cfg.DataBits,
		StopBits: cfg.StopBits,
		Parity:   cfg.Parity,
		Timeout:  500 * time.Millisecond,
	}
}

func registerAddressAndNumber(frame mbserver.Framer) (register int, numRegs int, endRegister int) {
	data := frame.GetData()
	register = int(binary.BigEndian.Uint16(data[0:2]))
	numRegs = int(binary.BigEndian.Uint16(data[2:4]))
	endRegister = register + numRegs
	return register, numRegs, endRegister
}

func registerAddressAndValue(frame mbserver.Framer) (int, uint16) {
	data := frame.GetData()
	register := int(binary.BigEndian.Uint16(data[0:2]))
	value := binary.BigEndian.Uint16(data[2:4])
	return register, value
}

func bytesToUint16(src []byte) []uint16 {
	values := make([]uint16, len(src)/2)
	for i := range values {
		values[i] = binary.BigEndian.Uint16(src[i*2 : (i+1)*2])
	}
	return values
}

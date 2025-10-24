package register

import (
	"errors"
	"sync"
)

const MaxRegisterAddress = 65535

var (
	errInvalidRange     = errors.New("无效的寄存器地址范围")
	errInvalidValueType = errors.New("寄存器类型与值类型不匹配")
)

func validateRange(start uint16, count uint16) error {
	if count == 0 {
		return errInvalidRange
	}
	if int(start)+int(count) > MaxRegisterAddress+1 {
		return errInvalidRange
	}
	return nil
}

type booleanHook func(RegisterType, uint16, bool)
type uintHook func(RegisterType, uint16, uint16)

type Store struct {
	mu               sync.RWMutex
	coils            map[uint16]bool
	discreteInputs   map[uint16]bool
	inputRegisters   map[uint16]uint16
	holdingRegisters map[uint16]uint16
	boolHooks        []booleanHook
	uIntHooks        []uintHook
}

func NewStore() *Store {
	return &Store{
		coils:            make(map[uint16]bool),
		discreteInputs:   make(map[uint16]bool),
		inputRegisters:   make(map[uint16]uint16),
		holdingRegisters: make(map[uint16]uint16),
		boolHooks:        make([]booleanHook, 0),
		uIntHooks:        make([]uintHook, 0),
	}
}

func (s *Store) GetBooleans(rt RegisterType, start uint16, count uint16) ([]bool, error) {
	if !rt.IsBoolean() {
		return nil, errInvalidValueType
	}
	if err := validateRange(start, count); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]bool, count)

	var source map[uint16]bool

	switch rt {
	case Coil:
		source = s.coils
	case DiscreteInput:
		source = s.discreteInputs
	}

	for i := uint16(0); i < count; i++ {
		addr := start + i
		result[i] = source[addr]
	}

	return result, nil
}

type boolUpdate struct {
	address uint16
	value   bool
}

type uintUpdate struct {
	address uint16
	value   uint16
}

func (s *Store) SetBooleans(rt RegisterType, start uint16, values []bool) error {
	if !rt.IsBoolean() {
		return errInvalidValueType
	}
	if err := validateRange(start, uint16(len(values))); err != nil {
		return err
	}

	updates := make([]boolUpdate, len(values))

	s.mu.Lock()

	var target map[uint16]bool

	switch rt {
	case Coil:
		target = s.coils
	case DiscreteInput:
		target = s.discreteInputs
	}

	for i, v := range values {
		addr := start + uint16(i)
		target[addr] = v
		updates[i] = boolUpdate{address: addr, value: v}
	}

	s.mu.Unlock()

	s.dispatchBooleanHooks(rt, updates)

	return nil
}

func (s *Store) GetUint16(rt RegisterType, start uint16, count uint16) ([]uint16, error) {
	if rt.IsBoolean() {
		return nil, errInvalidValueType
	}
	if err := validateRange(start, count); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]uint16, count)

	var source map[uint16]uint16

	switch rt {
	case InputRegister:
		source = s.inputRegisters
	case HoldingRegister:
		source = s.holdingRegisters
	}

	for i := uint16(0); i < count; i++ {
		addr := start + i
		result[i] = source[addr]
	}

	return result, nil
}

func (s *Store) SetUint16(rt RegisterType, start uint16, values []uint16) error {
	if rt.IsBoolean() {
		return errInvalidValueType
	}
	if err := validateRange(start, uint16(len(values))); err != nil {
		return err
	}

	updates := make([]uintUpdate, len(values))

	s.mu.Lock()

	var target map[uint16]uint16

	switch rt {
	case InputRegister:
		target = s.inputRegisters
	case HoldingRegister:
		target = s.holdingRegisters
	}

	for i, v := range values {
		addr := start + uint16(i)
		target[addr] = v
		updates[i] = uintUpdate{address: addr, value: v}
	}

	s.mu.Unlock()

	s.dispatchUintHooks(rt, updates)

	return nil
}

func (s *Store) SetUint16Value(rt RegisterType, address uint16, value uint16) error {
	return s.SetUint16(rt, address, []uint16{value})
}

func (s *Store) SetBooleanValue(rt RegisterType, address uint16, value bool) error {
	return s.SetBooleans(rt, address, []bool{value})
}

func (s *Store) AddBooleanHook(h booleanHook) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.boolHooks = append(s.boolHooks, h)
}

func (s *Store) AddUintHook(h uintHook) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.uIntHooks = append(s.uIntHooks, h)
}

func (s *Store) dispatchBooleanHooks(rt RegisterType, updates []boolUpdate) {
	if len(updates) == 0 {
		return
	}

	hooks := s.booleanHooksSnapshot()
	for _, hook := range hooks {
		for _, upd := range updates {
			hook(rt, upd.address, upd.value)
		}
	}
}

func (s *Store) dispatchUintHooks(rt RegisterType, updates []uintUpdate) {
	if len(updates) == 0 {
		return
	}

	hooks := s.uintHooksSnapshot()
	for _, hook := range hooks {
		for _, upd := range updates {
			hook(rt, upd.address, upd.value)
		}
	}
}

func (s *Store) booleanHooksSnapshot() []booleanHook {
	s.mu.RLock()
	defer s.mu.RUnlock()

	hooks := make([]booleanHook, len(s.boolHooks))
	copy(hooks, s.boolHooks)
	return hooks
}

func (s *Store) uintHooksSnapshot() []uintHook {
	s.mu.RLock()
	defer s.mu.RUnlock()

	hooks := make([]uintHook, len(s.uIntHooks))
	copy(hooks, s.uIntHooks)
	return hooks
}

func (s *Store) Snapshot(rt RegisterType) map[uint16]uint16 {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make(map[uint16]uint16)

	switch rt {
	case Coil:
		for addr, value := range s.coils {
			if value {
				result[addr] = 1
			}
		}
	case DiscreteInput:
		for addr, value := range s.discreteInputs {
			if value {
				result[addr] = 1
			}
		}
	case InputRegister:
		for addr, value := range s.inputRegisters {
			result[addr] = value
		}
	case HoldingRegister:
		for addr, value := range s.holdingRegisters {
			result[addr] = value
		}
	}

	return result
}

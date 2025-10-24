package register

type RegisterType int

const (
	Coil RegisterType = iota
	DiscreteInput
	InputRegister
	HoldingRegister
)

func (rt RegisterType) String() string {
	switch rt {
	case Coil:
		return "线圈 (Coils)"
	case DiscreteInput:
		return "离散输入 (Discrete Inputs)"
	case InputRegister:
		return "输入寄存器 (Input Registers)"
	case HoldingRegister:
		return "保持寄存器 (Holding Registers)"
	default:
		return "未知"
	}
}

func (rt RegisterType) IsBoolean() bool {
	return rt == Coil || rt == DiscreteInput
}

func (rt RegisterType) IsWritable() bool {
	return rt == Coil || rt == HoldingRegister
}

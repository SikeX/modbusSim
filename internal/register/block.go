package register

import "fmt"

type Block struct {
	Type  RegisterType `json:"type" yaml:"type"`
	Start uint16       `json:"start" yaml:"start"`
	Count uint16       `json:"count" yaml:"count"`
}

func (b Block) Validate() error {
	if b.Count == 0 {
		return fmt.Errorf("寄存器数量必须大于 0")
	}
	if int(b.Start)+int(b.Count) > MaxRegisterAddress+1 {
		return fmt.Errorf("寄存器地址超出范围")
	}
	return nil
}

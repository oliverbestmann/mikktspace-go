package internal

type OptionInt uint32

const OptionNone OptionInt = 0xffffffff

func (o OptionInt) IsSet() bool {
	return o != OptionNone
}

func (o OptionInt) Get() uint32 {
	if o == OptionNone {
		panic("value not set")
	}
	return uint32(o)
}

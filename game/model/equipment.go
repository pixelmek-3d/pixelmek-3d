package model

const (
	MASC_COOLDOWN      float64 = 10.0
	MASC_VELOCITY_MULT float64 = 1.33333
	MASC_ACCEL_MULT    float64 = 2.0
)

type EquipmentType int

const (
	EQUIP_NONE EquipmentType = iota
	EQUIP_WEAPON
	EQUIP_MASC
)

var EquipmentTypeMap map[string]EquipmentType = map[string]EquipmentType{
	"masc": EQUIP_MASC,
}

type ModelEquipmentType struct {
	EquipmentType
}

func (t EquipmentType) String() string {
	for tName, tType := range EquipmentTypeMap {
		if t == tType {
			return tName
		}
	}
	return ""
}

type Equipment interface {
	Type() EquipmentType
	Destroyed() bool
	SetDestroyed(bool)
	Active() bool
	SetActive(bool)
	Cooldown() float64
	MaxCooldown() float64
	DecreaseCooldown(float64)
	TriggerCooldown()
}

type EquipmentModel struct {
	eType       EquipmentType
	destroyed   bool
	active      bool
	cooldown    float64
	maxCooldown float64
}

func (e *EquipmentModel) Type() EquipmentType {
	return e.eType
}

func (e *EquipmentModel) Destroyed() bool {
	return e.destroyed
}

func (e *EquipmentModel) SetDestroyed(isDestroyed bool) {
	e.destroyed = isDestroyed
}

func (e *EquipmentModel) Active() bool {
	return e.active
}

func (e *EquipmentModel) SetActive(active bool) {
	e.active = active
}

func (e *EquipmentModel) Cooldown() float64 {
	return e.cooldown
}
func (e *EquipmentModel) MaxCooldown() float64 {
	return e.maxCooldown
}

func (e *EquipmentModel) DecreaseCooldown(decreaseBy float64) {
	if e.cooldown > 0 && decreaseBy > 0 {
		e.cooldown -= decreaseBy
	}
	if e.cooldown < 0 {
		e.cooldown = 0
	}
}
func (e *EquipmentModel) TriggerCooldown() {
	e.cooldown = e.MaxCooldown()
}

func NewMASC() Equipment {
	return &EquipmentModel{
		eType:       EQUIP_MASC,
		maxCooldown: MASC_COOLDOWN,
	}
}

func GetMASC(equipment []Equipment) (Equipment, bool) {
	for _, e := range equipment {
		if e.Type() == EQUIP_MASC && !e.Destroyed() {
			return e, true
		}
	}
	return nil, false
}

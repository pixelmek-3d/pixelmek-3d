package model

const (
	MASC_VELOCITY_MULT float64 = 1.33333
	MASC_ACCEL_MULT    float64 = 2.0
)

type EquipmentType int

const (
	NO_EQUIP EquipmentType = iota
	MASC
)

var EquipmentTypeMap map[string]EquipmentType = map[string]EquipmentType{
	"masc": MASC,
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

type ModelEquipment struct {
	destroyed bool
	active    bool
}

func (e *ModelEquipment) Destroyed() bool {
	return e.destroyed
}

func (e *ModelEquipment) SetDestroyed(isDestroyed bool) {
	e.destroyed = isDestroyed
}

func (e *ModelEquipment) Active() bool {
	return e.active
}

func (e *ModelEquipment) SetActive(active bool) {
	e.active = active
}

type Equipment struct {
	ModelEquipment
	Type EquipmentType
}

func GetMasc(equipment []*Equipment) (*Equipment, bool) {
	for _, e := range equipment {
		if e.Type == MASC && !e.destroyed {
			return e, true
		}
	}
	return nil, false
}

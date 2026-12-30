package model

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
}

func (e *ModelEquipment) Destroyed() bool {
	return e.destroyed
}

func (e *ModelEquipment) SetDestroyed(isDestroyed bool) {
	e.destroyed = isDestroyed
}

type Equipment struct {
	ModelEquipment
	Type EquipmentType
}

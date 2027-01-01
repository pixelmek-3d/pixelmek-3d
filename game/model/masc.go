package model

const (
	MASC_VELOCITY_MULT float64 = 1.33333
	MASC_ACCEL_MULT    float64 = 2.0
	MASC_COOLDOWN      float64 = 10.0
	MASC_COOLDOWN_MIN  float64 = 2.0
	MASC_COOLDOWN_MULT float64 = 2.0
)

type MASC struct {
	*EquipmentModel
}

func NewMASC() *MASC {
	return &MASC{
		&EquipmentModel{
			eType:       EQUIP_MASC,
			maxCooldown: MASC_COOLDOWN * MASC_COOLDOWN_MULT,
		},
	}
}

func (e *MASC) TriggerCooldown() {
	// set MASC cooldown based on how long it was active for, plus a fraction of that usage
	cooldown := e.activeTime * MASC_COOLDOWN_MULT
	if cooldown < MASC_COOLDOWN_MIN {
		// minimum cooldown if it was only engaged for a short time
		cooldown = MASC_COOLDOWN_MIN
	}
	e.cooldown = cooldown
}

func GetMASC(equipment []Equipment) (*MASC, bool) {
	for _, e := range equipment {
		if m, ok := e.(*MASC); ok && !e.Destroyed() {
			return m, true
		}
	}
	return nil, false
}

func EngageMASC(u Unit) {
	if masc, ok := GetMASC(u.Equipment()); ok && !masc.active {
		masc.SetActive(true)
		u.SetTargetVelocity(u.TargetVelocity() * MASC_VELOCITY_MULT)
	}
}

func DisengageMASC(u Unit) {
	if masc, ok := GetMASC(u.Equipment()); ok && masc.active {
		masc.SetActive(false)
		masc.TriggerCooldown()
		u.SetTargetVelocity(u.TargetVelocity() / MASC_VELOCITY_MULT)
	}
}

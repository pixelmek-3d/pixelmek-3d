package model

import (
	"fmt"
	"math"

	"github.com/harbdog/raycaster-go"
	"github.com/harbdog/raycaster-go/geom"
	"github.com/harbdog/raycaster-go/geom3d"
	"github.com/jinzhu/copier"
	"github.com/pixelmek-3d/pixelmek-3d/game/resources"
)

type MechClass int

const (
	MECH_LIGHT MechClass = iota
	MECH_MEDIUM
	MECH_HEAVY
	MECH_ASSAULT
)

const (
	MECH_POWER_ON_SECONDS   float64 = 5.0
	MECH_TURN_RATE_FACTOR   float64 = (0.25 * geom.Pi) / TICKS_PER_SECOND
	MECH_TURRET_RATE_FACTOR float64 = 1.5 * MECH_TURN_RATE_FACTOR

	MECH_JUMP_JET_DURATION_SECONDS  float64 = 2.0
	MECH_JUMP_JET_ACCEL_PER_JET     float64 = 5.0 / METERS_PER_UNIT / TICKS_PER_SECOND / TICKS_PER_SECOND
	MECH_JUMP_JET_DELAY_SECONDS     float64 = 5.0
	MECH_JUMP_JET_RECHARGE_SECONDS  float64 = 5.0
	MECH_JUMP_JET_DIRECTIONAL_ANGLE float64 = geom.Pi / 8
)

type Mech struct {
	*UnitModel
	Resource      *ModelMechResource
	PowerOffTimer int
	PowerOnTimer  int
}

type StrideDirection uint

const (
	StrideUp StrideDirection = iota
	StrideDown
)

type StrideStomp int

const (
	StrideStompLeft  StrideStomp = -1
	StrideStompRight StrideStomp = 1
	StrideStompBoth  StrideStomp = 0
)

func NewMech(r *ModelMechResource) *Mech {
	m := &Mech{
		Resource: r,
		UnitModel: &UnitModel{
			name:               r.Name,
			variant:            r.Variant,
			unitType:           MechUnitType,
			anchor:             raycaster.AnchorBottom,
			armor:              r.Armor,
			structure:          r.Structure,
			heatSinks:          r.HeatSinks.Quantity,
			heatSinkType:       r.HeatSinks.Type.HeatSinkType,
			armament:           make([]Weapon, 0),
			ammunition:         NewAmmoStock(),
			hasTurret:          true,
			maxTurretExtent:    0.5 * geom.Pi,
			maxVelocity:        r.Speed * KPH_TO_VELOCITY,
			maxTurnRate:        MECH_TURN_RATE_FACTOR + (100 / r.Tonnage * MECH_TURN_RATE_FACTOR),
			maxTurretRate:      MECH_TURRET_RATE_FACTOR + (100 / r.Tonnage * MECH_TURRET_RATE_FACTOR),
			jumpJets:           r.JumpJets,
			maxJumpJetDuration: MECH_JUMP_JET_DURATION_SECONDS,
			powered:            POWER_ON,
		},
	}

	// calculate heat dissipation per tick
	m.heatDissipation = SECONDS_PER_TICK / 4 * float64(m.heatSinks) * float64(m.heatSinkType)

	// need to use the image size to find the unit collision conversion from pixels
	mechRelPath := fmt.Sprintf("%s/%s", MechResourceType, r.Image)
	mechImg := resources.GetSpriteFromFile(mechRelPath)
	width, height := mechImg.Bounds().Dx(), mechImg.Bounds().Dy()
	width = width / 6 // all mech images are required to be six columns of images in a sheet
	scale := ConvertHeightToScale(r.Height, height, r.HeightPxGap)
	collisionRadius, collisionHeight := ConvertOffsetFromPx(
		r.CollisionPxRadius, r.CollisionPxHeight, width, height, scale,
	)
	cockpitPxX, cockpitPxY := r.CockpitPxOffset[0], r.CockpitPxOffset[1]
	cockpitOffX, cockpitOffY := ConvertOffsetFromPx(cockpitPxX, cockpitPxY, width, height, scale)

	m.pxWidth, m.pxHeight = width, height
	m.pxScale = scale
	m.collisionRadius = collisionRadius
	m.collisionHeight = collisionHeight
	m.cockpitOffset = &geom.Vector2{X: cockpitOffX, Y: cockpitOffY}

	return m
}

func (e *Mech) CloneUnit() Unit {
	eClone := &Mech{}
	copier.Copy(eClone, e)

	// weapons needs to be cloned since copier does not handle them automatically
	eClone.armament = make([]Weapon, 0, len(e.armament))
	for _, weapon := range e.armament {
		eClone.AddArmament(weapon.Clone())
	}

	return eClone
}

func (e *Mech) Clone() Entity {
	return e.CloneUnit()
}

func (e *Mech) Tech() TechBase {
	return e.Resource.Tech.TechBase
}

func (e *Mech) Class() MechClass {
	switch tonnage := e.Tonnage(); {
	case tonnage < 40:
		return MECH_LIGHT
	case tonnage < 60:
		return MECH_MEDIUM
	case tonnage < 80:
		return MECH_HEAVY
	default:
		return MECH_ASSAULT
	}
}

func (e *Mech) Tonnage() float64 {
	return e.Resource.Tonnage
}

func (e *Mech) MaxArmorPoints() float64 {
	return e.Resource.Armor
}

func (e *Mech) MaxStructurePoints() float64 {
	return e.Resource.Structure
}

func (e *Mech) SetPowered(powered UnitPowerStatus) {
	switch powered {
	case POWER_ON:
		if e.powered != POWER_ON && e.powered != POWER_ON_IN_PROGRESS {
			// initiate power up sequence
			e.powered = POWER_ON_IN_PROGRESS
			e.PowerOnTimer = int(MECH_POWER_ON_SECONDS * TICKS_PER_SECOND)
		}
	case POWER_OFF_MANUAL, POWER_OFF_HEAT:
		if e.powered != POWER_OFF_MANUAL && e.powered != POWER_OFF_HEAT {
			// initiate power down sequence
			e.powered = powered
			e.PowerOffTimer = int(UNIT_POWER_OFF_SECONDS * TICKS_PER_SECOND)
		}
	}
}

func (e *Mech) Update() bool {
	isOverHeated := e.OverHeated()
	if e.powered == POWER_ON {
		// if heat is too high, auto shutdown
		if isOverHeated {
			e.SetPowered(POWER_OFF_HEAT)
		}
	} else {
		switch {
		case e.PowerOffTimer > 0:
			// continue power down sequence
			e.PowerOffTimer--

		case isOverHeated:
			// continue cooling down
			break

		case e.powered == POWER_OFF_HEAT &&
			!isOverHeated && e.PowerOffTimer == 0:
			// set power on sequence to begin automatically after overheat status is cleared
			e.SetPowered(POWER_ON)

		case e.PowerOnTimer > 0:
			// continue power on sequence
			e.PowerOnTimer--
			if e.PowerOnTimer <= 0 {
				// power on sequence completed
				e.powered = POWER_ON
			}
		}
	}

	if e.powered != POWER_ON {
		// ensure certain values are reset when not powered on
		e.SetJumpJetsActive(false)
		e.SetTargetVelocity(0)
		e.SetTargetVelocityZ(0)
		e.SetTargetHeading(e.heading)
		e.SetTargetPitch(e.pitch)
		e.SetTargetTurretAngle(e.turretAngle)
	}

	if e.jumpJetsActive {
		// consume jump jet charge
		e.jumpJetDuration += SECONDS_PER_TICK
		if e.jumpJetDuration < e.maxJumpJetDuration {
			jAcceleration := MECH_JUMP_JET_ACCEL_PER_JET * float64(e.jumpJets)
			if e.jumpJetsDirectional {
				// adjust jump jet vector amount using directional jet angle
				jLine3d := geom3d.Line3dFromAngle(0, 0, 0, e.jumpJetHeading, MECH_JUMP_JET_DIRECTIONAL_ANGLE, jAcceleration)
				if e.jumpJetVector == nil {
					// initialize jump vector based on current ground velocity and heading
					vLine3d := geom3d.Line3dFromBaseAngle(0, 0, 0, e.heading, 0, e.velocity)
					e.jumpJetVector = &vLine3d
				}
				e.jumpJetVector = Line3dAddVector3(e.jumpJetVector, &geom3d.Vector3{X: jLine3d.X2, Y: jLine3d.Y2, Z: jLine3d.Z2})
				e.SetTargetVelocityZ(e.jumpJetVector.Z2)
			} else {
				// jump jets non-directional, jet straight up
				if e.jumpJetVector == nil {
					// initialize jump vector based on current ground velocity and heading
					vLine3d := geom3d.Line3dFromBaseAngle(0, 0, 0, e.heading, 0, e.velocity)
					e.jumpJetVector = &vLine3d
				}
				e.jumpJetVector = Line3dAddVector3(e.jumpJetVector, &geom3d.Vector3{X: 0, Y: 0, Z: jAcceleration})
				e.SetTargetVelocityZ(e.jumpJetVector.Z2)
			}
		} else {
			e.jumpJetDuration = e.maxJumpJetDuration
			e.SetJumpJetsActive(false)
		}

		// set jump jet recharge delay that will count down after back on solid ground
		e.jumpJetDelay = MECH_JUMP_JET_DELAY_SECONDS
	} else {
		jVelocity := Line3dDistanceXY(e.jumpJetVector)
		if e.positionZ > 0 {
			if jVelocity != 0 {
				// reduce jump jet velocity in air while jets inactive
				// for simplicity, using gravity and unit tonnage as factor of resistance
				deltaV := 0.5 * GRAVITY_UNITS_PTT * (e.Tonnage() / 100)
				if jVelocity > 0 {
					deltaV = -deltaV
				}

				zeroV := math.Abs(deltaV) > math.Abs(jVelocity)
				if zeroV {
					jVelocity = 0
				} else {
					jVelocity += deltaV
				}
			}
		} else if e.jumpJetVector != nil {
			// back on solid ground, set land velocity based on jump jet directional force and clear jump jet vector
			jHeading := e.jumpJetVector.Heading()
			e.velocity = jVelocity * math.Cos(ClampAngle(jHeading-e.heading))
			jVelocity = 0
			e.jumpJetVector = nil
		} else if e.jumpJetDuration > 0 {
			// recharge jump jets when back on solid ground after some delay
			if e.jumpJetDelay > 0 {
				e.jumpJetDelay -= SECONDS_PER_TICK
				if e.jumpJetDelay < 0 {
					e.jumpJetDelay = 0
				}
			} else {
				e.jumpJetDuration -= SECONDS_PER_TICK / MECH_JUMP_JET_RECHARGE_SECONDS
				if e.jumpJetDuration < 0 {
					e.jumpJetDuration = 0
				}
			}
		}

		if e.jumpJetVector != nil {
			// update jump jet vector for XY-only velocity change
			jLine2d := geom.LineFromAngle(e.jumpJetVector.X1, e.jumpJetVector.Y1, e.jumpJetVector.Heading(), jVelocity)
			e.jumpJetVector.X2 = jLine2d.X2
			e.jumpJetVector.Y2 = jLine2d.Y2
		}
	}

	if e.needsUpdate() {
		e.UnitModel.update()
	} else {
		return false
	}

	if e.targetVelocity != e.velocity {
		// TODO: move velocity toward target by amount allowed by calculated acceleration
		var deltaV, newV float64
		if e.targetVelocity > e.velocity {
			deltaV = 0.0002 // FIXME: testing
		} else {
			deltaV = -0.0002 // FIXME: testing
		}

		if masc, ok := GetMASC(e.Equipment()); ok && masc.Active() && !masc.Destroyed() {
			// increase acceleration/deceleration rate when MASC is active
			deltaV *= MASC_ACCEL_MULT
		}

		newV = e.velocity + deltaV
		if (deltaV > 0 && e.targetVelocity >= 0 && newV > e.targetVelocity) ||
			(deltaV < 0 && e.targetVelocity <= 0 && newV < e.targetVelocity) {
			// bound velocity changes to target velocity
			newV = e.targetVelocity
		}

		e.velocity = newV
	}

	if e.targetVelocityZ != e.velocityZ || e.positionZ > 0 {
		// TODO: move vertical velocity toward target by amount allowed by calculated vertical acceleration
		var zDeltaV, zNewV float64
		if e.targetVelocityZ > 0 {
			zDeltaV = 0.005 // FIXME: testing
		} else if e.positionZ > 0 {
			zDeltaV = -GRAVITY_UNITS_PTT // TODO: model gravity multiplier into map yaml
		}

		zNewV = e.velocityZ + zDeltaV

		if zDeltaV > 0 && e.targetVelocityZ > 0 && zNewV > e.targetVelocityZ {
			// bound velocity changes to target velocity (for jump jets, ascent only)
			zNewV = e.targetVelocityZ
		}
		if e.positionZ <= 0 && zNewV < 0 {
			// negative velocity returns to zero when back on the ground
			zNewV = 0
		}

		if zNewV > 0 && e.positionZ >= CEILING_JUMP {
			// restrict jump height
			zNewV = 0
		}

		e.velocityZ = zNewV
	}

	// position update needed
	return true
}

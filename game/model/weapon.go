package model

import (
	"fmt"
	"math"
	"reflect"
	"slices"

	"github.com/harbdog/raycaster-go/geom"
	"github.com/harbdog/raycaster-go/geom3d"
	"github.com/pixelmek-3d/pixelmek-3d/game/resources"
)

type WeaponType int

const (
	ENERGY WeaponType = iota
	BALLISTIC
	MISSILE
)

var WeaponTypeMap map[string]WeaponType = map[string]WeaponType{
	"energy":    ENERGY,
	"ballistic": BALLISTIC,
	"missile":   MISSILE,
}

func (t WeaponType) String() string {
	for tName, tType := range WeaponTypeMap {
		if t == tType {
			return tName
		}
	}
	return ""
}

type WeaponClassification int

const (
	WEAPON_CLASS_UNDEFINED WeaponClassification = iota
	ENERGY_LASER
	ENERGY_PPC
	ENERGY_FLAMER
	BALLISTIC_MACHINEGUN
	BALLISTIC_AUTOCANNON
	BALLISTIC_LBX_AC
	BALLISTIC_GAUSS
	MISSILE_LRM
	MISSILE_SRM
)

type WeaponFireMode int

const (
	CHAIN_FIRE WeaponFireMode = iota
	GROUP_FIRE
)

type WeaponGroup uint

const (
	WEAPON_GROUP_NONE WeaponGroup = iota
	WEAPON_GROUP_1
	WEAPON_GROUP_2
	WEAPON_GROUP_3
	WEAPON_GROUP_4
	WEAPON_GROUP_5
	WEAPON_GROUP_MAX = WEAPON_GROUP_5
)

const (
	weaponSummaryPadding = 12
)

type Weapon interface {
	File() string
	Name() string
	ShortName() string
	Summary() string
	Tech() TechBase
	Type() WeaponType
	Classification() WeaponClassification
	Location() Location
	Tonnage() float64
	Damage() float64
	Heat() float64
	Distance() float64
	Velocity() float64
	Cooldown() float64
	MaxCooldown() float64
	DecreaseCooldown(float64)
	TriggerCooldown()

	Offset() *geom.Vector2
	AmmoPerTon() int
	AmmoBin() *AmmoBin
	SetAmmoBin(ammoBin *AmmoBin)
	Projectile() Projectile
	ProjectileCount() int
	ProjectileDelay() float64
	ProjectileSpread() float64
	SpawnProjectile(angle, pitch float64, spawnedBy Unit) *Projectile
	SpawnProjectileToward(convergencePoint *geom3d.Vector3, spawnedBy Unit) *Projectile

	Destroyed() bool
	SetDestroyed(isDestroyed bool)

	Audio() string
	Clone() Weapon
	Parent() Entity
}

func ListWeaponFilenames() ([]string, error) {
	weaponFilenames := make([]string, 0, 64)
	weaponFiles, err := resources.ReadDir(WeaponResourceType, true)
	if err != nil {
		return weaponFilenames, err
	}

	for _, f := range weaponFiles {
		if f.IsDir() {
			continue
		}
		weaponFilenames = append(weaponFilenames, f.Name())
	}

	return weaponFilenames, nil
}

func WeaponEqualsWeapon(w1, w2 Weapon) bool {
	if reflect.TypeOf(&w1).Elem() != reflect.TypeOf(&w2).Elem() {
		return false
	}
	return w1.Tech() == w2.Tech() && w1.Type() == w2.Type() &&
		w1.ShortName() == w2.ShortName() && w1.File() == w2.File()
}

func WeaponAmmoCount(w Weapon) int {
	ammoBin := w.AmmoBin()
	if ammoBin == nil {
		return math.MaxInt
	}
	return ammoBin.AmmoCount()
}

func weaponSummary(w Weapon) string {
	s := ""
	pad := weaponSummaryPadding

	pCount := w.ProjectileCount()
	pDamage := w.Damage()
	if pCount > 1 {
		pDamage /= float64(pCount)
		s += fmt.Sprintf("%-*s%0.1fx%d\n", pad, "Damage:", pDamage, pCount)
	} else {
		s += fmt.Sprintf("%-*s%0.1f\n", pad, "Damage:", pDamage)
	}

	s += fmt.Sprintf("%-*s%0.1f\n", pad, "Heat:", w.Heat())
	s += fmt.Sprintf("%-*s%0.0fm\n", pad, "Range:", w.Distance())
	s += fmt.Sprintf("%-*s%0.1fs\n", pad, "Cooldown:", w.MaxCooldown())
	return s
}

// WeaponPosition3D gets the X, Y and Z axis offsets needed for weapon projectile spawned from a 2-D sprite reference
func WeaponPosition3D(e Unit, weaponOffX, weaponOffY float64) *geom3d.Vector3 {
	unitPosition := e.Pos()
	wX, wY, wZ := unitPosition.X, unitPosition.Y, e.PosZ()+weaponOffY

	if weaponOffX == 0 {
		// no X/Y position adjustments needed
		return &geom3d.Vector3{X: wX, Y: wY, Z: wZ}
	}

	// calculate X,Y based on player orientation angle perpendicular to angle of view
	offAngle := e.TurretAngle() + geom.Pi/2

	// create line segment using offset angle and X offset to determine 3D position offset of X/Y
	offLine := geom.LineFromAngle(0, 0, offAngle, weaponOffX)
	wX, wY = wX+offLine.X2, wY+offLine.Y2

	return &geom3d.Vector3{X: wX, Y: wY, Z: wZ}
}

func HeadingPitchTowardPoint3D(source, target *geom3d.Vector3) (float64, float64) {
	var heading, pitch float64
	convergenceLine3d := &geom3d.Line3d{
		X1: source.X, Y1: source.Y, Z1: source.Z,
		X2: target.X, Y2: target.Y, Z2: target.Z,
	}
	heading, pitch = convergenceLine3d.Heading(), convergenceLine3d.Pitch()
	return heading, pitch
}

func AddWeaponToGroup(w Weapon, g WeaponGroup, weaponGroups [][]Weapon) [][]Weapon {
	if !slices.Contains(weaponGroups[g], w) {
		weaponGroups[g] = append(weaponGroups[g], w)
	}
	return weaponGroups
}

func RemoveWeaponFromGroup(w Weapon, g WeaponGroup, weaponGroups [][]Weapon) [][]Weapon {
	if slices.Contains(weaponGroups[g], w) {
		weaponsInGroup := weaponGroups[g]
		weaponGroups[g] = make([]Weapon, 0, len(weaponGroups[g])-1)
		for _, chkWeapon := range weaponsInGroup {
			if chkWeapon != w {
				weaponGroups[g] = append(weaponGroups[g], chkWeapon)
			}
		}
	}
	return weaponGroups
}

func GetWeaponsForGroup(g WeaponGroup, weaponGroups [][]Weapon, armament []Weapon) []Weapon {
	if g == WEAPON_GROUP_NONE {
		// get all weapons not in any group
		weapons := make([]Weapon, 0, len(armament))
		for _, w := range armament {
			groupsForWeapon := GetGroupsForWeapon(w, weaponGroups)
			if len(groupsForWeapon) == 0 {
				weapons = append(weapons, w)
			}
		}
		return weapons
	}
	return weaponGroups[g]
}

func GetGroupsForWeapon(w Weapon, weaponGroups [][]Weapon) []WeaponGroup {
	groupsForWeapon := make([]WeaponGroup, 0, len(weaponGroups))
	if w == nil {
		return groupsForWeapon
	}

	for g, weapons := range weaponGroups {
		for _, gWeapon := range weapons {
			if w == gWeapon {
				groupsForWeapon = append(groupsForWeapon, WeaponGroup(g))
			}
		}
	}

	return groupsForWeapon
}

func IsWeaponInGroup(w Weapon, g WeaponGroup, weaponGroups [][]Weapon) bool {
	if w == nil || int(g) >= len(weaponGroups) {
		return false
	}

	groupsForWeapon := GetGroupsForWeapon(w, weaponGroups)
	if g == WEAPON_GROUP_NONE {
		return len(groupsForWeapon) == 0
	}
	return slices.Contains(groupsForWeapon, g)
}

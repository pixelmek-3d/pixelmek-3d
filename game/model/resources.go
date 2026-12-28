package model

import (
	"bytes"
	"fmt"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/pixelmek-3d/pixelmek-3d/game/resources"
	"github.com/speakeasy-api/openapi/overlay/loader"
	openapiyaml "go.yaml.in/yaml/v3"
	"gopkg.in/yaml.v3"

	log "github.com/sirupsen/logrus"
)

const YAMLExtension string = ".yaml"

const (
	UnitsResourceType       string = "units"
	MechResourceType        string = "mechs"
	VehicleResourceType     string = "vehicles"
	VTOLResourceType        string = "vtols"
	InfantryResourceType    string = "infantry"
	EmplacementResourceType string = "emplacements"
	ProjectileResourceType  string = "projectiles"
	EffectsResourceType     string = "effects"
	WeaponResourceType      string = "weapons"
	EnergyResourceType      string = "energy"
	MissileResourceType     string = "missile"
	BallisticResourceType   string = "ballistic"
)

type ModelResources struct {
	Mechs            map[string]*ModelMechResource
	Vehicles         map[string]*ModelVehicleResource
	VTOLs            map[string]*ModelVTOLResource
	Infantry         map[string]*ModelInfantryResource
	Emplacements     map[string]*ModelEmplacementResource
	EnergyWeapons    map[string]*ModelEnergyWeaponResource
	MissileWeapons   map[string]*ModelMissileWeaponResource
	BallisticWeapons map[string]*ModelBallisticWeaponResource
}

type ModelMechResource struct {
	File              string                   `yaml:"-"`
	Name              string                   `yaml:"name" validate:"required"`
	Variant           string                   `yaml:"variant" validate:"required"`
	Image             string                   `yaml:"image" validate:"required"`
	Tech              ModelTech                `yaml:"tech" validate:"required"`
	Tonnage           float64                  `yaml:"tonnage" validate:"gt=0,lte=200"`
	Height            float64                  `yaml:"height" validate:"gt=0"`
	HeightPxGap       int                      `yaml:"heightGapPx" validate:"gte=0"`
	Speed             float64                  `yaml:"speed" validate:"gt=0,lte=250"`
	JumpJets          int                      `yaml:"jumpJets" validate:"gte=0,lte=20"`
	Armor             float64                  `yaml:"armor" validate:"gte=0"`
	Structure         float64                  `yaml:"structure" validate:"gt=0"`
	CollisionPxRadius int                      `yaml:"collisionRadiusPx" validate:"gt=0"`
	CollisionPxHeight int                      `yaml:"collisionHeightPx" validate:"gt=0"`
	CockpitPxOffset   [2]int                   `yaml:"cockpitOffsetPx" validate:"required"`
	HeatSinks         *ModelResourceHeatSinks  `yaml:"heatSinks"`
	Armament          []*ModelResourceArmament `yaml:"armament"`
	Ammo              []*ModelResourceAmmo     `yaml:"ammo"`
}

type ModelVehicleResource struct {
	File              string                   `yaml:"-"`
	Name              string                   `yaml:"name" validate:"required"`
	Variant           string                   `yaml:"variant" validate:"required"`
	Image             string                   `yaml:"image" validate:"required"`
	ImageSheet        *ModelResourceImageSheet `yaml:"imageSheet"`
	Tech              ModelTech                `yaml:"tech" validate:"required"`
	Tonnage           float64                  `yaml:"tonnage" validate:"gt=0,lte=200"`
	Height            float64                  `yaml:"height" validate:"gt=0"`
	HeightPxGap       int                      `yaml:"heightGapPx" validate:"gte=0"`
	Speed             float64                  `yaml:"speed" validate:"gt=0,lte=250"`
	Armor             float64                  `yaml:"armor" validate:"gte=0"`
	Structure         float64                  `yaml:"structure" validate:"gt=0"`
	CollisionPxRadius int                      `yaml:"collisionRadiusPx" validate:"gt=0"`
	CollisionPxHeight int                      `yaml:"collisionHeightPx" validate:"gt=0"`
	CockpitPxOffset   [2]int                   `yaml:"cockpitOffsetPx" validate:"required"`
	HeatSinks         *ModelResourceHeatSinks  `yaml:"heatSinks"`
	Armament          []*ModelResourceArmament `yaml:"armament"`
	Ammo              []*ModelResourceAmmo     `yaml:"ammo"`
}

type ModelVTOLResource struct {
	File              string                   `yaml:"-"`
	Name              string                   `yaml:"name" validate:"required"`
	Variant           string                   `yaml:"variant" validate:"required"`
	Image             string                   `yaml:"image" validate:"required"`
	ImageSheet        *ModelResourceImageSheet `yaml:"imageSheet"`
	Tech              ModelTech                `yaml:"tech" validate:"required"`
	Tonnage           float64                  `yaml:"tonnage" validate:"gt=0,lte=100"`
	Height            float64                  `yaml:"height" validate:"gt=0"`
	HeightPxGap       int                      `yaml:"heightGapPx" validate:"gte=0"`
	Speed             float64                  `yaml:"speed" validate:"gt=0,lte=250"`
	Armor             float64                  `yaml:"armor" validate:"gte=0"`
	Structure         float64                  `yaml:"structure" validate:"gt=0"`
	CollisionPxRadius int                      `yaml:"collisionRadiusPx" validate:"gt=0"`
	CollisionPxHeight int                      `yaml:"collisionHeightPx" validate:"gt=0"`
	CockpitPxOffset   [2]int                   `yaml:"cockpitOffsetPx"`
	HeatSinks         *ModelResourceHeatSinks  `yaml:"heatSinks"`
	Armament          []*ModelResourceArmament `yaml:"armament"`
	Ammo              []*ModelResourceAmmo     `yaml:"ammo"`
}

type ModelInfantryResource struct {
	File              string                   `yaml:"-"`
	Name              string                   `yaml:"name" validate:"required"`
	Variant           string                   `yaml:"variant" validate:"required"`
	Image             string                   `yaml:"image" validate:"required"`
	ImageSheet        *ModelResourceImageSheet `yaml:"imageSheet"`
	Tech              ModelTech                `yaml:"tech" validate:"required"`
	Height            float64                  `yaml:"height" validate:"gt=0"`
	HeightPxGap       int                      `yaml:"heightGapPx" validate:"gte=0"`
	Speed             float64                  `yaml:"speed" validate:"gt=0,lte=250"`
	JumpJets          int                      `yaml:"jumpJets" validate:"gte=0,lte=20"`
	Armor             float64                  `yaml:"armor" validate:"gte=0"`
	Structure         float64                  `yaml:"structure" validate:"gt=0"`
	CollisionPxRadius int                      `yaml:"collisionRadiusPx" validate:"gt=0"`
	CollisionPxHeight int                      `yaml:"collisionHeightPx" validate:"gt=0"`
	CockpitPxOffset   [2]int                   `yaml:"cockpitOffsetPx" validate:"required"`
	Armament          []*ModelResourceArmament `yaml:"armament"`
	Ammo              []*ModelResourceAmmo     `yaml:"ammo"`
}

type ModelEmplacementResource struct {
	File              string                   `yaml:"-"`
	Name              string                   `yaml:"name" validate:"required"`
	Variant           string                   `yaml:"variant" validate:"required"`
	Image             string                   `yaml:"image" validate:"required"`
	ImageSheet        *ModelResourceImageSheet `yaml:"imageSheet"`
	Tech              ModelTech                `yaml:"tech" validate:"required"`
	Height            float64                  `yaml:"height" validate:"gt=0"`
	HeightPxGap       int                      `yaml:"heightGapPx" validate:"gte=0"`
	Armor             float64                  `yaml:"armor" validate:"gte=0"`
	Structure         float64                  `yaml:"structure" validate:"gt=0"`
	CollisionPxRadius int                      `yaml:"collisionRadiusPx" validate:"gt=0"`
	CollisionPxHeight int                      `yaml:"collisionHeightPx" validate:"gt=0"`
	CockpitPxOffset   [2]int                   `yaml:"cockpitOffsetPx" validate:"required"`
	Armament          []*ModelResourceArmament `yaml:"armament"`
	Ammo              []*ModelResourceAmmo     `yaml:"ammo"`
}

type ModelEnergyWeaponResource struct {
	File            string                   `yaml:"-"`
	Name            string                   `yaml:"name" validate:"required"`
	ShortName       string                   `yaml:"short" validate:"required"`
	Tech            ModelTech                `yaml:"tech" validate:"required"`
	Tonnage         float64                  `yaml:"tonnage" validate:"gt=0,lte=100"`
	Damage          float64                  `yaml:"damage" validate:"gt=0"`
	Heat            float64                  `yaml:"heat" validate:"gte=0"`
	Distance        float64                  `yaml:"distance" validate:"gt=0"`
	ExtremeDistance float64                  `yaml:"extremeDistance" validate:"gte=0"`
	Velocity        float64                  `yaml:"velocity" validate:"gt=0"`
	Cooldown        float64                  `yaml:"cooldown" validate:"gt=0"`
	ProjectileCount int                      `yaml:"projectileCount" validate:"gt=0"`
	ProjectileDelay float64                  `yaml:"projectileDelay" validate:"gte=0"`
	Projectile      *ModelProjectileResource `yaml:"projectile"`
	Audio           string                   `yaml:"audio" validate:"required"`
}

type ModelMissileWeaponResource struct {
	File            string                    `yaml:"-"`
	Name            string                    `yaml:"name" validate:"required"`
	ShortName       string                    `yaml:"short" validate:"required"`
	Tech            ModelTech                 `yaml:"tech" validate:"required"`
	Tonnage         float64                   `yaml:"tonnage" validate:"gt=0,lte=100"`
	Damage          float64                   `yaml:"damage" validate:"gt=0"`
	Heat            float64                   `yaml:"heat" validate:"gte=0"`
	Distance        float64                   `yaml:"distance" validate:"gt=0"`
	ExtremeDistance float64                   `yaml:"extremeDistance" validate:"gte=0"`
	Velocity        float64                   `yaml:"velocity" validate:"gt=0"`
	Cooldown        float64                   `yaml:"cooldown" validate:"gt=0"`
	AmmoPerTon      int                       `yaml:"ammoPerTon" validate:"gte=0"`
	ProjectileCount int                       `yaml:"projectileCount" validate:"gt=0"`
	ProjectileDelay float64                   `yaml:"projectileDelay" validate:"gte=0"`
	Projectile      *ModelProjectileResource  `yaml:"projectile"`
	LockOn          *ModelMissileWeaponLockOn `yaml:"lockOn,omitempty"`
	Audio           string                    `yaml:"audio" validate:"required"`
}

type ModelBallisticWeaponResource struct {
	File             string                   `yaml:"-"`
	Name             string                   `yaml:"name" validate:"required"`
	ShortName        string                   `yaml:"short" validate:"required"`
	Tech             ModelTech                `yaml:"tech" validate:"required"`
	Tonnage          float64                  `yaml:"tonnage" validate:"gt=0,lte=100"`
	Damage           float64                  `yaml:"damage" validate:"gt=0"`
	Heat             float64                  `yaml:"heat" validate:"gte=0"`
	Distance         float64                  `yaml:"distance" validate:"gt=0"`
	ExtremeDistance  float64                  `yaml:"extremeDistance" validate:"gte=0"`
	Velocity         float64                  `yaml:"velocity" validate:"gt=0"`
	Cooldown         float64                  `yaml:"cooldown" validate:"gt=0"`
	AmmoPerTon       int                      `yaml:"ammoPerTon" validate:"gte=0"`
	ProjectileCount  int                      `yaml:"projectileCount" validate:"gt=0"`
	ProjectileDelay  float64                  `yaml:"projectileDelay" validate:"gte=0"`
	ProjectileSpread float64                  `yaml:"projectileSpread" validate:"gte=0"`
	Projectile       *ModelProjectileResource `yaml:"projectile"`
	Audio            string                   `yaml:"audio" validate:"required"`
}

type ModelProjectileResource struct {
	Image             string                   `yaml:"image" validate:"required"`
	ImageSheet        *ModelResourceImageSheet `yaml:"imageSheet"`
	CollisionPxRadius int                      `yaml:"collisionRadiusPx" validate:"gt=0"`
	CollisionPxHeight int                      `yaml:"collisionHeightPx" validate:"gt=0"`
	Diameter          float64                  `yaml:"diameter" validate:"gt=0"`
	ImpactEffect      *ModelEffectResource     `yaml:"impactEffect"`
}

type ModelMissileWeaponLockOn struct {
	LockRequired bool    `yaml:"lockRequired"`
	TurnRate     float64 `yaml:"turnRate" validate:"gt=0"`
	GroupRadius  float64 `yaml:"groupRadius" validate:"gt=0"`
}

type ModelEffectResource struct {
	Image      string                   `yaml:"image" validate:"required"`
	ImageSheet *ModelResourceImageSheet `yaml:"imageSheet"`
	Diameter   float64                  `yaml:"diameter" validate:"gt=0"`
	Audio      string                   `yaml:"audio" validate:"required"`
	RandAudio  []string                 `yaml:"randAudio"`
}

type ModelResourceImageSheet struct {
	Columns        int             `yaml:"columns" validate:"gt=0"`
	Rows           int             `yaml:"rows" validate:"gt=0"`
	AnimationRate  int             `yaml:"animationRate" validate:"gte=0"`
	AngleFacingRow map[float64]int `yaml:"angleFacingRow"`
	StaticIndex    int             `yaml:"staticIndex" validate:"gte=0"`
}

type ModelResourceHeatSinks struct {
	Quantity int               `yaml:"quantity" validate:"gte=0"`
	Type     ModelHeatSinkType `yaml:"type" validate:"required"`
}

type ModelResourceArmament struct {
	Weapon   string          `yaml:"weapon" validate:"required"`
	Type     ModelWeaponType `yaml:"type" validate:"required"`
	Location ModelLocation   `yaml:"location" validate:"required"`
	Offset   [2]int          `yaml:"offsetPx" validate:"required"`
}

type ModelResourceAmmo struct {
	Type      ModelAmmoType `yaml:"type" validate:"required"`
	ForWeapon string        `yaml:"forWeapon"`
	Tons      float64       `yaml:"tons" validate:"gt=0"`
}

// Unmarshals into TechBase
func (t *ModelTech) UnmarshalText(b []byte) error {
	str := strings.Trim(string(b), `"`)

	switch str {
	case COMMON.String():
		t.TechBase = COMMON
	case CLAN.String():
		t.TechBase = CLAN
	case IS.String():
		t.TechBase = IS
	default:
		return fmt.Errorf("unknown tech value '%s', must be one of: [%s, %s, %s]", str, CLAN.String(), IS.String(), COMMON.String())
	}

	return nil
}

// Unmarshals into HeatSinkType
func (t *ModelHeatSinkType) UnmarshalText(b []byte) error {
	str := strings.Trim(string(b), `"`)

	single, double := "single", "double"

	switch str {
	case single:
		t.HeatSinkType = SINGLE
	case double:
		t.HeatSinkType = DOUBLE
	default:
		return fmt.Errorf("unknown heat sink type value '%s', must be one of: [%s, %s]", str, single, double)
	}

	return nil
}

// Unmarshals into WeaponType
func (t *ModelWeaponType) UnmarshalText(b []byte) error {
	str := strings.Trim(string(b), `"`)

	switch str {
	case ENERGY.String():
		t.WeaponType = ENERGY
	case BALLISTIC.String():
		t.WeaponType = BALLISTIC
	case MISSILE.String():
		t.WeaponType = MISSILE
	default:
		return fmt.Errorf(
			"unknown weapon type value '%s', must be one of: [%s, %s, %s]", str, ENERGY.String(), BALLISTIC.String(), MISSILE.String(),
		)
	}

	return nil
}

// Unmarshals into Location
func (t *ModelLocation) UnmarshalText(b []byte) error {
	str := strings.Trim(string(b), `"`)

	locationFound := false
	for l, name := range locationNames {
		if str == name {
			t.Location = l
			locationFound = true
			break
		}
	}
	if !locationFound {
		return fmt.Errorf("unknown location value '%s'", str)
	}
	return nil
}

// Unmarshals into AmmoType
func (t *ModelAmmoType) UnmarshalText(b []byte) error {
	str := strings.Trim(string(b), `"`)

	ballistic, lrm, srm, ssrm := "ballistic", "lrm", "srm", "streak_srm"

	switch str {
	case ballistic:
		t.AmmoType = AMMO_BALLISTIC
	case lrm:
		t.AmmoType = AMMO_LRM
	case srm:
		t.AmmoType = AMMO_SRM
	case ssrm:
		t.AmmoType = AMMO_STREAK_SRM
	default:
		return fmt.Errorf(
			"unknown ammo type value '%s', must be one of: [%s, %s, %s, %s]", str, ballistic, lrm, srm, ssrm,
		)
	}

	return nil
}

func LoadModelResources() (*ModelResources, error) {
	resources := &ModelResources{}

	err := resources.loadWeaponResources()
	if err != nil {
		log.Fatal(err)
		return nil, err
	}

	err = resources.loadUnitResources()
	if err != nil {
		log.Fatal(err)
		return nil, err
	}

	return resources, nil
}

func TrimExtension(fileName string) string {
	return strings.TrimSuffix(fileName, filepath.Ext(fileName))
}

// ReadResourceFileWithOverlay reads a yaml or json resource data file
// and returns the extended content if it is an overlay, otherwise returns the file content
func ReadResourceFileWithOverlay(filePath string) ([]byte, error) {
	fileContents, err := resources.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	overlay, err := loader.LoadOverlayFromReader(bytes.NewReader(fileContents))
	if err != nil {
		return nil, fmt.Errorf("[%s] failed to parse overlay: %w", filePath, err)
	}
	if overlay.Version == "" && overlay.Extends == "" {
		return fileContents, nil
	}
	if overlay.Extends == "" {
		return nil, fmt.Errorf("[%s] overlay does not specify an extends path", filePath)
	}

	extendsPath := path.Clean(path.Join(path.Dir(filePath), overlay.Extends))
	extendsContents, err := resources.ReadFile(extendsPath)
	if err != nil {
		return nil, fmt.Errorf("[%s] failed to read extended resource %q: %w", filePath, extendsPath, err)
	}

	spec, err := loader.LoadSpecificationFromReader(bytes.NewReader(extendsContents))
	if err != nil {
		return nil, fmt.Errorf("[%s] failed to parse extended resource %q: %w", filePath, extendsPath, err)
	}
	if err := overlay.ApplyTo(spec); err != nil {
		return nil, fmt.Errorf("[%s] failed to apply overlay: %w", filePath, err)
	}

	result, err := openapiyaml.Marshal(spec)
	if err != nil {
		return nil, fmt.Errorf("[%s] failed to marshal overlay resource: %w", filePath, err)
	}
	return result, nil
}

func (r *ModelResources) loadUnitResources() error {
	// load and validate all units
	v := validator.New()

	unitsTypes, err := resources.ReadDir(UnitsResourceType, false)
	if err != nil {
		return err
	}

	for _, t := range unitsTypes {
		if !t.IsDir() {
			// only folders with unit type name expected
			continue
		}

		unitType := t.Name()
		unitTypePath := path.Join(UnitsResourceType, unitType)
		unitFiles, err := resources.ReadDir(unitTypePath, true)
		if err != nil {
			return err
		}

		// initialize map for each recognized unit type
		switch unitType {
		case MechResourceType:
			r.Mechs = make(map[string]*ModelMechResource, len(unitFiles))

		case VehicleResourceType:
			r.Vehicles = make(map[string]*ModelVehicleResource, len(unitFiles))

		case VTOLResourceType:
			r.VTOLs = make(map[string]*ModelVTOLResource, len(unitFiles))

		case InfantryResourceType:
			r.Infantry = make(map[string]*ModelInfantryResource, len(unitFiles))

		case EmplacementResourceType:
			r.Emplacements = make(map[string]*ModelEmplacementResource, len(unitFiles))
		}

		for _, u := range unitFiles {
			if u.IsDir() {
				continue
			}

			fileName := u.Name()
			filePath := path.Join(unitTypePath, fileName)
			unitYaml, err := ReadResourceFileWithOverlay(filePath)
			if err != nil {
				return err
			}

			switch unitType {
			case MechResourceType:
				m := &ModelMechResource{}
				err = yaml.Unmarshal(unitYaml, m)
				if err != nil {
					return fmt.Errorf("[%s] %s", filePath, err.Error())
				}

				err = v.Struct(m)
				if err != nil {
					return fmt.Errorf("[%s] %s", filePath, err.Error())
				}

				m.File = fileName
				r.Mechs[TrimExtension(fileName)] = m

			case VehicleResourceType:
				m := &ModelVehicleResource{}
				err = yaml.Unmarshal(unitYaml, m)
				if err != nil {
					return fmt.Errorf("[%s] %s", filePath, err.Error())
				}

				err = v.Struct(m)
				if err != nil {
					return fmt.Errorf("[%s] %s", filePath, err.Error())
				}

				m.File = fileName
				r.Vehicles[TrimExtension(fileName)] = m

			case VTOLResourceType:
				m := &ModelVTOLResource{}
				err = yaml.Unmarshal(unitYaml, m)
				if err != nil {
					return fmt.Errorf("[%s] %s", filePath, err.Error())
				}

				err = v.Struct(m)
				if err != nil {
					return fmt.Errorf("[%s] %s", filePath, err.Error())
				}

				m.File = fileName
				r.VTOLs[TrimExtension(fileName)] = m

			case InfantryResourceType:
				m := &ModelInfantryResource{}
				err = yaml.Unmarshal(unitYaml, m)
				if err != nil {
					return fmt.Errorf("[%s] %s", filePath, err.Error())
				}

				err = v.Struct(m)
				if err != nil {
					return fmt.Errorf("[%s] %s", filePath, err.Error())
				}

				m.File = fileName
				r.Infantry[TrimExtension(fileName)] = m

			case EmplacementResourceType:
				m := &ModelEmplacementResource{}
				err = yaml.Unmarshal(unitYaml, m)
				if err != nil {
					return fmt.Errorf("[%s] %s", filePath, err.Error())
				}

				err = v.Struct(m)
				if err != nil {
					return fmt.Errorf("[%s] %s", filePath, err.Error())
				}

				m.File = fileName
				r.Emplacements[TrimExtension(fileName)] = m
			}
		}
	}

	return nil
}

func (r *ModelResources) loadWeaponResources() error {
	// load and validate all weapons, projectiles and impact efffects
	v := validator.New()

	weaponsTypes, err := resources.ReadDir(WeaponResourceType, false)
	if err != nil {
		return err
	}

	for _, t := range weaponsTypes {
		if !t.IsDir() {
			// only folders with weapon type name expected
			continue
		}

		weaponType := t.Name()
		weaponTypePath := path.Join(WeaponResourceType, weaponType)
		weaponFiles, err := resources.ReadDir(weaponTypePath, true)
		if err != nil {
			return err
		}

		// initialize map for each recognized weapon type
		switch weaponType {
		case EnergyResourceType:
			r.EnergyWeapons = make(map[string]*ModelEnergyWeaponResource, len(weaponFiles))
		case MissileResourceType:
			r.MissileWeapons = make(map[string]*ModelMissileWeaponResource, len(weaponFiles))
		case BallisticResourceType:
			r.BallisticWeapons = make(map[string]*ModelBallisticWeaponResource, len(weaponFiles))
		}

		for _, u := range weaponFiles {
			if u.IsDir() {
				continue
			}

			fileName := u.Name()
			weaponFilePath := path.Join(weaponTypePath, fileName)
			weaponYaml, err := resources.ReadFile(weaponFilePath)
			if err != nil {
				return err
			}

			switch weaponType {
			case EnergyResourceType:
				m := &ModelEnergyWeaponResource{}
				err = yaml.Unmarshal(weaponYaml, m)
				if err != nil {
					return err
				}

				err = v.Struct(m)
				if err != nil {
					return fmt.Errorf("[%s] %s", weaponFilePath, err.Error())
				}

				m.File = fileName
				r.EnergyWeapons[TrimExtension(fileName)] = m

			case MissileResourceType:
				m := &ModelMissileWeaponResource{}
				err = yaml.Unmarshal(weaponYaml, m)
				if err != nil {
					return err
				}

				err = v.Struct(m)
				if err != nil {
					return fmt.Errorf("[%s] %s", weaponFilePath, err.Error())
				}

				m.File = fileName
				r.MissileWeapons[TrimExtension(fileName)] = m

			case BallisticResourceType:
				m := &ModelBallisticWeaponResource{}
				err = yaml.Unmarshal(weaponYaml, m)
				if err != nil {
					return err
				}

				err = v.Struct(m)
				if err != nil {
					return fmt.Errorf("[%s] %s", weaponFilePath, err.Error())
				}

				m.File = fileName
				r.BallisticWeapons[TrimExtension(fileName)] = m

			}
		}
	}

	return nil
}

func (r *ModelResources) GetMechResource(unit string) (*ModelMechResource, error) {
	if m, ok := r.Mechs[unit]; ok {
		return m, nil
	}
	return nil, fmt.Errorf("mech unit resource does not exist %s", unit)
}

// GetMechResourceList gets mech resources as sorted list
func (r *ModelResources) GetMechResourceList() []*ModelMechResource {
	resourceList := make([]*ModelMechResource, 0, len(r.Mechs))
	for _, v := range r.Mechs {
		resourceList = append(resourceList, v)
	}

	sort.Slice(resourceList, func(i, j int) bool {
		rI, rJ := resourceList[i], resourceList[j]
		return rI.Name < rJ.Name || (rI.Name == rJ.Name && rI.Variant < rJ.Variant)
	})

	return resourceList
}

func (r *ModelResources) GetVehicleResource(unit string) (*ModelVehicleResource, error) {
	if m, ok := r.Vehicles[unit]; ok {
		return m, nil
	}
	return nil, fmt.Errorf("vehicle unit resource does not exist %s", unit)
}

// GetVehicleResourceList gets vehicle resources as sorted list
func (r *ModelResources) GetVehicleResourceList() []*ModelVehicleResource {
	resourceList := make([]*ModelVehicleResource, 0, len(r.Mechs))
	for _, v := range r.Vehicles {
		resourceList = append(resourceList, v)
	}

	sort.Slice(resourceList, func(i, j int) bool {
		rI, rJ := resourceList[i], resourceList[j]
		return rI.Name < rJ.Name || (rI.Name == rJ.Name && rI.Variant < rJ.Variant)
	})

	return resourceList
}

func (r *ModelResources) GetVTOLResource(unit string) (*ModelVTOLResource, error) {
	if m, ok := r.VTOLs[unit]; ok {
		return m, nil
	}
	return nil, fmt.Errorf("vtol unit resource does not exist %s", unit)
}

// GetVTOLResourceList gets vtol resources as sorted list
func (r *ModelResources) GetVTOLResourceList() []*ModelVTOLResource {
	resourceList := make([]*ModelVTOLResource, 0, len(r.VTOLs))
	for _, v := range r.VTOLs {
		resourceList = append(resourceList, v)
	}

	sort.Slice(resourceList, func(i, j int) bool {
		rI, rJ := resourceList[i], resourceList[j]
		return rI.Name < rJ.Name || (rI.Name == rJ.Name && rI.Variant < rJ.Variant)
	})

	return resourceList
}

func (r *ModelResources) GetInfantryResource(unit string) (*ModelInfantryResource, error) {
	if m, ok := r.Infantry[unit]; ok {
		return m, nil
	}
	return nil, fmt.Errorf("infantry unit resource does not exist %s", unit)
}

// GetInfantryResourceList gets infantry resources as sorted list
func (r *ModelResources) GetInfantryResourceList() []*ModelInfantryResource {
	resourceList := make([]*ModelInfantryResource, 0, len(r.Infantry))
	for _, v := range r.Infantry {
		resourceList = append(resourceList, v)
	}

	sort.Slice(resourceList, func(i, j int) bool {
		rI, rJ := resourceList[i], resourceList[j]
		return rI.Name < rJ.Name || (rI.Name == rJ.Name && rI.Variant < rJ.Variant)
	})

	return resourceList
}

func (r *ModelResources) GetEmplacementResource(unit string) (*ModelEmplacementResource, error) {
	if m, ok := r.Emplacements[unit]; ok {
		return m, nil
	}
	return nil, fmt.Errorf("emplacement unit resource does not exist %s", unit)
}

// GetEmplacementResourceList gets emplacement resources as sorted list
func (r *ModelResources) GetEmplacementResourceList() []*ModelEmplacementResource {
	resourceList := make([]*ModelEmplacementResource, 0, len(r.Emplacements))
	for _, v := range r.Emplacements {
		resourceList = append(resourceList, v)
	}

	sort.Slice(resourceList, func(i, j int) bool {
		rI, rJ := resourceList[i], resourceList[j]
		return rI.Name < rJ.Name || (rI.Name == rJ.Name && rI.Variant < rJ.Variant)
	})

	return resourceList
}

func (r *ModelResources) GetEnergyWeaponResource(weapon string) (*ModelEnergyWeaponResource, error) {
	if m, ok := r.EnergyWeapons[weapon]; ok {
		return m, nil
	}
	return nil, fmt.Errorf("energy weapon resource does not exist %s", weapon)
}

func (r *ModelResources) GetMissileWeaponResource(weapon string) (*ModelMissileWeaponResource, error) {
	if m, ok := r.MissileWeapons[weapon]; ok {
		return m, nil
	}
	return nil, fmt.Errorf("missile weapon resource does not exist %s", weapon)
}

func (r *ModelResources) GetBallisticWeaponResource(weapon string) (*ModelBallisticWeaponResource, error) {
	if m, ok := r.BallisticWeapons[weapon]; ok {
		return m, nil
	}
	return nil, fmt.Errorf("ballistic weapon resource does not exist %s", weapon)
}

func ConvertHeightToScale(unitHeight float64, imageHeight, heightPxGap int) float64 {
	pxRatio := float64(imageHeight) / float64(imageHeight-heightPxGap)
	return pxRatio * unitHeight / METERS_PER_UNIT
}

func ConvertDiameterToScale(diameter float64, imageHeight, heightPx int) float64 {
	pxRatio := float64(imageHeight) / float64(heightPx)
	return pxRatio * diameter / METERS_PER_UNIT
}

func ConvertOffsetFromPx(xPx, yPx, width, height int, scaleY float64) (offX float64, offY float64) {
	// scale given based on height, calculate scale for width for images that are not 1:1
	scaleX := scaleY * float64(width) / float64(height)
	offX = (scaleX * float64(xPx)) / float64(width)
	offY = (scaleY * float64(yPx)) / float64(height)
	return
}

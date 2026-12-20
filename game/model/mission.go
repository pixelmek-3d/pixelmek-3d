package model

import (
	"fmt"
	"path"

	"github.com/pixelmek-3d/pixelmek-3d/game/resources"

	"github.com/go-playground/validator/v10"
	"github.com/go-youtils/stopwatch"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/harbdog/raycaster-go/geom"
	"gopkg.in/yaml.v3"

	log "github.com/sirupsen/logrus"
)

type Mission struct {
	missionMap   *Map
	missionTimer *stopwatch.Stopwatch
	Title        string               `yaml:"title" validate:"required"`
	Briefing     string               `yaml:"briefing" validate:"required"`
	MapPath      string               `yaml:"map" validate:"required"`
	MusicPath    string               `yaml:"music"`
	DropZone     *DropZone            `yaml:"dropZone"`
	Lighting     *MapLighting         `yaml:"lighting,omitempty"`
	FloorBox     *GradientTexture     `yaml:"floorBox,omitempty"`
	SkyBox       *GradientTexture     `yaml:"skyBox,omitempty"`
	NavPoints    []*NavPoint          `yaml:"navPoints"`
	Objectives   *MissionObjectives   `yaml:"objectives" validate:"required"`
	Teams        map[int]*MissionTeam `yaml:"teams,omitempty"`
	Mechs        []MissionUnit        `yaml:"mechs"`
	Vehicles     []MissionUnit        `yaml:"vehicles"`
	Infantry     []MissionUnit        `yaml:"infantry"`
	VTOLs        []MissionFlyingUnit  `yaml:"vtols"`
	Emplacements []MissionStaticUnit  `yaml:"emplacements"`

	// AI Pathing is initialized after map is loaded
	Pathing *Pathing `yaml:"-"`

	// spawnPoints used only in Instant Action for now
	SpawnPoints []*SpawnPoint `yaml:"-"`
}

func NewMissionFromMapPath(mapPath string) (*Mission, error) {
	m := newMission()
	m.MapPath = mapPath
	err := m.loadMissionMap()
	if err != nil {
		return nil, err
	}
	return m, nil
}

func NewMissionFromMap(missionMap *Map) (*Mission, error) {
	m := newMission()
	m.missionMap = missionMap
	err := m.loadMissionMap()
	if err != nil {
		return nil, err
	}
	return m, nil
}

func newMission() *Mission {
	m := &Mission{}
	m.missionTimer = stopwatch.NewStopwatch()
	return m
}

func (m *Mission) Map() *Map {
	return m.missionMap
}

func (m *Mission) TimerPause() {
	m.missionTimer.Stop()
}

func (m *Mission) TimerStart() {
	m.missionTimer.Start()
}

func (m *Mission) TimerSeconds() float64 {
	return m.missionTimer.Seconds()
}

type DropZone struct {
	Position    [2]float64      `yaml:"position"`
	Heading     float64         `yaml:"heading"`
	PowerStatus UnitPowerStatus `yaml:"powerStatus"`
}

type SpawnPoint struct {
	Position [2]float64 `yaml:"position"`
}

type MissionObjectives struct {
	Destroy []*MissionDestroyObjectives `yaml:"destroy"`
	Protect []*MissionProtectObjectives `yaml:"protect"`
	Nav     *MissionNavObjectives       `yaml:"nav"`
}

type MissionDestroyObjectives struct {
	All  bool   `yaml:"all,omitempty"`
	Unit string `yaml:"unit,omitempty"`

	// Enemy waves objective used only in Instant Action for now
	Waves *UnitWaves `yaml:"-"`
}

type UnitWaves struct {
	Units []Unit `yaml:"-"`
}

type MissionProtectObjectives struct {
	Unit string `yaml:"unit,omitempty"`
}

type MissionNavObjectives struct {
	Visit   []*MissionNavVisit   `yaml:"visit,omitempty"`
	Dustoff []*MissionNavDustoff `yaml:"dustoff,omitempty"`
}

type MissionNavVisit struct {
	Name string `yaml:"name" validate:"required"`
}

type MissionNavDustoff struct {
	Name string `yaml:"name" validate:"required"`
}

type MissionGuardArea struct {
	Position [2]float64 `yaml:"position"`
	Radius   float64    `yaml:"radius"`
}

type MissionTeam struct {
	Camo string `yaml:"camo"`
}

func (m *Mission) TeamCamo(team int) string {
	if missionTeam, ok := m.Teams[team]; ok && missionTeam != nil {
		return missionTeam.Camo
	}
	return ""
}

type MissionUnitInterface interface {
	GetUnit() string
	GetPosition() geom.Vector2
}

type MissionUnitModels interface {
	Mech | Vehicle | Infantry
}

type MissionUnit struct {
	ID         string           `yaml:"id"`
	Team       int              `yaml:"team"`
	Unit       string           `yaml:"unit" validate:"required"`
	Position   [2]float64       `yaml:"position" validate:"required"`
	Heading    float64          `yaml:"heading"`
	PatrolPath [][2]float64     `yaml:"patrolPath"`
	GuardArea  MissionGuardArea `yaml:"guardArea"`
	GuardUnit  string           `yaml:"guardUnit"`

	PowerConditions UnitPowerConditions `yaml:"powerConditions"`
}

func (m MissionUnit) GetUnit() string {
	return m.Unit
}

func (m MissionUnit) GetPosition() geom.Vector2 {
	return geom.Vector2{X: m.Position[0], Y: m.Position[1]}
}

type MissionFlyingUnitModels interface {
	VTOL
}

type MissionFlyingUnit struct {
	ID         string           `yaml:"id"`
	Team       int              `yaml:"team"`
	Unit       string           `yaml:"unit" validate:"required"`
	Position   [2]float64       `yaml:"position" validate:"required"`
	ZPosition  float64          `yaml:"zPosition" validate:"required"`
	Heading    float64          `yaml:"heading"`
	PatrolPath [][2]float64     `yaml:"patrolPath"`
	GuardArea  MissionGuardArea `yaml:"guardArea"`
	GuardUnit  string           `yaml:"guardUnit"`

	PowerConditions UnitPowerConditions `yaml:"powerConditions"`
}

func (m MissionFlyingUnit) GetUnit() string {
	return m.Unit
}

func (m MissionFlyingUnit) GetPosition() geom.Vector2 {
	return geom.Vector2{X: m.Position[0], Y: m.Position[1]}
}

type MissionStaticUnitModels interface {
	Emplacement
}

type MissionStaticUnit struct {
	ID       string     `yaml:"id"`
	Team     int        `yaml:"team"`
	Unit     string     `yaml:"unit" validate:"required"`
	Position [2]float64 `yaml:"position" validate:"required"`
	Heading  float64    `yaml:"heading"`
}

func (m MissionStaticUnit) GetUnit() string {
	return m.Unit
}

func (m MissionStaticUnit) GetPosition() geom.Vector2 {
	return geom.Vector2{X: m.Position[0], Y: m.Position[1]}
}

const NavVisitDistance float64 = 100 / METERS_PER_UNIT

type NavObjective int

const (
	NavNonObjective NavObjective = iota
	NavVisitObjective
	NavDustoffObjective
)

type NavPoint struct {
	Name     string     `yaml:"name" validate:"required"`
	Position [2]float64 `yaml:"position" validate:"required"`

	image     *ebiten.Image
	visited   bool
	objective NavObjective
}

func (n *NavPoint) Pos() geom.Vector2 {
	return geom.Vector2{X: n.Position[0], Y: n.Position[1]}
}

func (n *NavPoint) Image() *ebiten.Image {
	return n.image
}

func (n *NavPoint) SetImage(image *ebiten.Image) {
	n.image = image
}

func (n *NavPoint) Visited() bool {
	return n.visited
}

func (n *NavPoint) SetVisited(visited bool) {
	n.visited = visited
}

func (n *NavPoint) Objective() NavObjective {
	return n.objective
}

func (n *NavPoint) SetObjective(objective NavObjective) {
	n.objective = objective
}

func MissionTitle(missionFile string) (string, error) {
	v := validator.New()
	missionPath := path.Join("missions", missionFile)
	missionYaml, err := resources.ReadFile(missionPath)
	if err != nil {
		return "", err
	}
	m := newMission()
	err = yaml.Unmarshal(missionYaml, m)
	if err != nil {
		return "", err
	}
	// TODO: create common schema validation function
	err = v.Struct(m)
	if err != nil {
		return "", fmt.Errorf("[%s] %s", missionPath, err.Error())
	}
	return m.Title, nil
}

func LoadMission(missionFile string) (*Mission, error) {
	v := validator.New()
	missionPath := path.Join("missions", missionFile)

	missionYaml, err := resources.ReadFile(missionPath)
	if err != nil {
		return nil, err
	}

	m := newMission()
	err = yaml.Unmarshal(missionYaml, m)
	if err != nil {
		return nil, err
	}
	// TODO: create common schema validation function
	err = v.Struct(m)
	if err != nil {
		return nil, fmt.Errorf("[%s] %s", missionPath, err.Error())
	}

	// TODO: verify things that reference id/names of other things in the mission yaml, such as:
	//       navPointVisited is defined as a navPoint name, and unitDestroyed defined as a unit id

	// load mission map
	err = m.loadMissionMap()
	if err != nil {
		return nil, err
	}

	return m, nil
}

func (m *Mission) loadMissionMap() error {
	if m.missionMap == nil {
		var err error
		m.missionMap, err = LoadMap(m.MapPath)
		if err != nil {
			log.Error("Error loading map: ", m.MapPath)
			return err
		}
	}

	// initialize map pathing
	m.Pathing = initPathing(m)

	// apply any defaults from map
	if m.MusicPath == "" && m.missionMap.MusicPath != "" {
		m.MusicPath = m.missionMap.MusicPath
	}

	if m.DropZone == nil {
		if m.missionMap.DropZone.Position == [2]float64{0, 0} {
			// generate random dropzone when not provided
			rngPos, rngHeading := randPlayerSpawnLocation(m.missionMap)
			m.DropZone = &DropZone{
				Position:    [2]float64{rngPos.X, rngPos.Y},
				Heading:     rngHeading,
				PowerStatus: POWER_OFF_MANUAL,
			}
		} else {
			m.DropZone = &m.missionMap.DropZone
		}
	}

	// apply optional overrides to map
	if m.Lighting != nil {
		m.missionMap.Lighting = *m.Lighting
	}
	if m.FloorBox != nil {
		m.missionMap.FloorBox = *m.FloorBox
	}
	if m.SkyBox != nil {
		m.missionMap.SkyBox = *m.SkyBox
	}
	return nil
}

func randPlayerSpawnLocation(missionMap *Map) (geom.Vector2, float64) {
	// generate random spawn point and heading outside some min distance from edge of map
	rng := NewRNG()
	rH := rng.RandFloat64In(0, geom.Pi2)

	// set some minimium offset distance from edge of map, taking into account very small maps
	w, h := missionMap.Size()
	offX, offY := 25, 25
	if offX > w/4 {
		offX = w / 4
	}
	if offY > h/4 {
		offY = h / 4
	}
	minX, maxX := offX, w-offX
	minY, maxY := offY, h-offY

	rX := rng.RandIntIn(minX, maxX)
	rY := rng.RandIntIn(minY, maxY)
	for missionMap.IsWallAt(0, rX, rY) {
		// location is in a wall, re-roll
		rX = rng.RandIntIn(minX, maxX)
		rY = rng.RandIntIn(minY, maxY)
	}
	return geom.Vector2{X: float64(rX) + 0.5, Y: float64(rY) + 0.5}, rH
}

func ListMissionFilenames() ([]string, error) {
	missionFilenames := make([]string, 0, 64)
	missionsPath := "missions"
	missionFiles, err := resources.ReadDir(missionsPath, true)
	if err != nil {
		return missionFilenames, err
	}

	for _, f := range missionFiles {
		if f.IsDir() {
			continue
		}
		missionFilenames = append(missionFilenames, f.Name())
	}

	return missionFilenames, nil
}

func (o *MissionObjectives) Text() string {
	oText := ""
	if len(o.Destroy) > 0 {
		for _, destroy := range o.Destroy {
			if destroy.All {
				oText += "Destroy All Enemies\n"
				break
			}
			oText += "Destroy " + destroy.Unit + "\n"
		}
	}

	if len(o.Protect) > 0 {
		for _, protect := range o.Protect {
			oText += "Protect " + protect.Unit + "\n"
		}
	}

	if o.Nav != nil {
		if len(o.Nav.Visit) > 0 {
			for _, visit := range o.Nav.Visit {
				oText += "Visit Nav " + visit.Name + "\n"
			}
		}
		if len(o.Nav.Dustoff) > 0 {
			for _, dustoff := range o.Nav.Dustoff {
				oText += "Dustoff Nav " + dustoff.Name + "\n"
			}
		}
	}

	return oText
}

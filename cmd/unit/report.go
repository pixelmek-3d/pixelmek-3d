package unit

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/pixelmek-3d/pixelmek-3d/game/model"
	"github.com/pixelmek-3d/pixelmek-3d/game/resources"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

func init() {
	reportCmd.Flags().StringVarP(&outPath, "output", "o", "", "[required] report output path")
}

const (
	NAME       = "Name"
	VARIANT    = "Variant"
	TYPE       = "Type"
	TECH       = "Tech"
	TONS       = "Tons"
	SPEED      = "Top Speed"
	JUMP_JETS  = "Jump Jets"
	HEAT_SINKS = "Heat Sinks"
)

var headers = []string{NAME, VARIANT, TYPE, TECH, TONS, SPEED, JUMP_JETS, HEAT_SINKS}

func unitRowData(u model.Unit) map[string]string {
	return map[string]string{
		NAME:       u.Name(),
		VARIANT:    u.Variant(),
		TYPE:       u.UnitType().String(),
		TECH:       u.Tech().String(),
		TONS:       floatString(u.Tonnage()),
		SPEED:      floatString(u.MaxVelocity() * model.VELOCITY_TO_KPH),
		JUMP_JETS:  intString(u.JumpJets()),
		HEAT_SINKS: intString(u.HeatSinks()),
	}
}

var (
	outPath   string
	reportCmd = &cobra.Command{
		Use:   "report [UNIT_FILE]",
		Short: "Create unit statistics CSV report",
		Run: func(cmd *cobra.Command, args []string) {
			// initialize game resources without running the actual game loop
			resources.InitResources()
			r, err := model.LoadModelResources()
			if err != nil {
				log.Fatal(err)
			}

			// expand tilde as home directory
			if strings.HasPrefix(outPath, "~/") {
				dirname, _ := os.UserHomeDir()
				outPath = filepath.Join(dirname, outPath[2:])
			}
			if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
				log.Fatal(err)
			}

			// create report file
			file, err := os.Create(filepath.Join(outPath, "unit_report.csv"))
			if err != nil {
				log.Fatal(err)
			}
			defer file.Close()

			// initialize writer and write header row
			writer := csv.NewWriter(file)
			defer writer.Flush()
			if err := writer.Write(headers); err != nil {
				log.Fatal(err)
			}

			// gather all units by type
			unitListByType := map[model.UnitType][]model.Unit{
				model.MechUnitType: make([]model.Unit, 0, len(r.Mechs)),
			}
			for _, r := range r.Mechs {
				u := model.NewMech(r)
				unitListByType[u.UnitType()] = append(unitListByType[u.UnitType()], u)
			}
			for _, r := range r.Vehicles {
				u := model.NewVehicle(r)
				unitListByType[u.UnitType()] = append(unitListByType[u.UnitType()], u)
			}
			for _, r := range r.VTOLs {
				u := model.NewVTOL(r)
				unitListByType[u.UnitType()] = append(unitListByType[u.UnitType()], u)
			}
			for _, r := range r.Infantry {
				u := model.NewInfantry(r)
				unitListByType[u.UnitType()] = append(unitListByType[u.UnitType()], u)
			}
			for _, r := range r.Emplacements {
				u := model.NewEmplacement(r)
				unitListByType[u.UnitType()] = append(unitListByType[u.UnitType()], u)
			}

			// gather unit data to write to each row
			records := make([]map[string]string, 0, len(r.Mechs)+len(r.Vehicles)+len(r.VTOLs)+len(r.Infantry)+len(r.Emplacements))
			for _, uType := range []model.UnitType{model.MechUnitType, model.VehicleUnitType, model.VTOLUnitType, model.InfantryUnitType, model.EmplacementUnitType} {
				uList := unitListByType[uType]
				slices.SortFunc(uList, unitSortFunc)
				for _, u := range uList {
					// TODO: filter out unit files with underscore prefix
					// if strings.HasPrefix(w.File(), "_") {
					// 	continue
					// }
					rowData := unitRowData(u)
					records = append(records, rowData)
				}
			}

			// write row data records
			for _, record := range records {
				row := make([]string, len(headers))
				for i, header := range headers {
					row[i] = record[header]
				}
				if err := writer.Write(row); err != nil {
					log.Fatal(err)
				}
			}

			log.Infof("Unit report created: %s", file.Name())
		},
	}
)

func unitSortFunc(a, b model.Unit) int {
	// sort based on unit name and variant
	if a.Name() == b.Name() {
		// sort "Prime" variant before all others
		aPrime := strings.Contains(a.Variant(), "Prime")
		bPrime := strings.Contains(b.Variant(), "Prime")
		switch {
		case aPrime && !bPrime:
			return -1
		case bPrime && !aPrime:
			return 1
		default:
			return strings.Compare(a.Variant(), b.Variant())
		}
	}
	return strings.Compare(a.Name(), b.Name())
}

func floatString(f float64) string {
	s := fmt.Sprintf("%0.2f", f)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(s, "0")
		s = strings.TrimRight(s, ".")
	}
	return s
}

func intString(i int) string {
	return fmt.Sprintf("%d", i)
}

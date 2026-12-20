package cmd

import (
	mapcmd "github.com/pixelmek-3d/pixelmek-3d/cmd/map"
	"github.com/pixelmek-3d/pixelmek-3d/cmd/mission"
	"github.com/pixelmek-3d/pixelmek-3d/cmd/unit"
	"github.com/pixelmek-3d/pixelmek-3d/cmd/validate"
	"github.com/pixelmek-3d/pixelmek-3d/cmd/weapon"
	"github.com/pixelmek-3d/pixelmek-3d/game"
	"github.com/pixelmek-3d/pixelmek-3d/game/resources"
	"github.com/spf13/cobra"
	globalViper "github.com/spf13/viper"
)

func init() {
	rootCmd.AddCommand(mapcmd.MapCmd)
	rootCmd.AddCommand(mission.MissionCmd)
	rootCmd.AddCommand(unit.UnitCmd)
	rootCmd.AddCommand(weapon.WeaponCmd)
	rootCmd.AddCommand(validate.ValidateCmd)
}

var rootCmd = &cobra.Command{
	Use:     "pixelmek-3d",
	Version: game.Version,
	Short:   "PixelMek 3D is an unofficial BattleTech raycasted game",
	Long: `PixelMek 3D is an unofficial BattleTech raycasted game using community contributed pixel mech artwork.
		   Available at https://github.com/pixelmek-3d/pixelmek-3d`,
	Run: func(cmd *cobra.Command, args []string) {
		// run the game
		g := game.NewGame()
		g.Run()
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	cobra.MousetrapHelpText = "" // enable application to be run with double-click
	cobra.OnInitialize(resources.InitConfig)

	// global flags that are not persisted in config file
	rootCmd.PersistentFlags().Bool(game.PARAM_KEY_SKIP_INTRO, false, "skip intro scenes")
	globalViper.BindPFlag(game.PARAM_KEY_SKIP_INTRO, rootCmd.PersistentFlags().Lookup(game.PARAM_KEY_SKIP_INTRO))
	globalViper.SetDefault(game.PARAM_KEY_SKIP_INTRO, false)

	rootCmd.PersistentFlags().Bool(game.PARAM_KEY_BENCHMARK, false, "developer benchmark mode")
	globalViper.BindPFlag(game.PARAM_KEY_BENCHMARK, rootCmd.PersistentFlags().Lookup(game.PARAM_KEY_BENCHMARK))
	globalViper.SetDefault(game.PARAM_KEY_BENCHMARK, false)

	rootCmd.PersistentFlags().Bool(game.PARAM_KEY_IGNORE_PLAYER, false, "developer debug ignore player")
	globalViper.BindPFlag(game.PARAM_KEY_IGNORE_PLAYER, rootCmd.PersistentFlags().Lookup(game.PARAM_KEY_IGNORE_PLAYER))
	globalViper.SetDefault(game.PARAM_KEY_IGNORE_PLAYER, false)

	rootCmd.PersistentFlags().Bool(game.PARAM_KEY_DEBUG, false, "developer debug mode")
	globalViper.BindPFlag(game.PARAM_KEY_DEBUG, rootCmd.PersistentFlags().Lookup(game.PARAM_KEY_DEBUG))
	globalViper.SetDefault(game.PARAM_KEY_DEBUG, false)
}

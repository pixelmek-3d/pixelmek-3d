/*
 * Copyright (c) 2022-2026 - Eric Harbeston. All Rights Reserved.
 *
 * PixelMek 3D is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 2 of the License, or
 * (at your option) any later version.
 *
 * PixelMek 3D is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with PixelMek 3D. If not, see <http://www.gnu.org/licenses/>.
 */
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

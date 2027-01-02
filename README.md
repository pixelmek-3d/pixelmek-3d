![Walking Timberwolf](docs/images/timber_wolf.apng)

# PixelMek 3D
PixelMek 3D is an unofficial BattleTech raycasted game using community contributed pixel mech artwork.
It is written in the [Go programming language](https://go.dev/) using the
[Ebitengine 2D game engine](https://ebitengine.org/).

## Running PixelMek 3D

PixelMek 3D can be run from pre-compiled binaries or directly from the source code.

### Release binaries

The easiest way to run PixelMek 3D is to download the appropriate pre-compiled binary for your
operating system from the [Releases](https://github.com/pixelmek-3d/pixelmek-3d/releases) page.

### Source code

To run the program from source, you will first need to download or use git to clone
the source code. The source code is also available in the `Assets` section of the
[Releases](https://github.com/pixelmek-3d/pixelmek-3d/releases) page.

Required Software to run from source:

- Git - <https://git-scm.com/>
- Go - <https://go.dev/>

> [!NOTE]
> The current minimum required version of Go can be found in [go.mod](./go.mod)
> near the top of the file (e.g. `go X.Y`).

> [!IMPORTANT]
> Some operating systems may require additional dependencies to be installed to run from source code.
> Refer to the Ebitengine installation documentation: <https://ebitengine.org/en/documents/install.html>

Run the following command from the root project directory containing the `main.go` file:

```bash
go run .
```

## Controls

Controls can be remapped in game, the following are the default keyboard and mouse controls.

**Movement**:
- `W A S D` - Throttle Up/Down, Rotate Left/Right
- `Space` - Jump Jets (if equipped)
- `Mouse Motion` - Turret Twist/Pitch
- `Backspace` - Throttle Reverse
- `X` - Throttle Stop
- `Left Alt` - If equipped with `MASC`, hold for temporary boost to acceleration and top speed

**Combat**:
- `Q` - Target Crosshairs
- `E` - Target Nearest
- `T`/`R` - Target Next/Previous
- `Mouse Left Button` - Fire Selected Weapon/Group
- `Mouse Right Button` - Select Next Weapon/Group
- `Backslash` - Group Fire Toggle
- `1-5` - Select Weapon Group Number
- `Shift + 1-5` - Set Weapon Group Number on Selected

**Utility**:
- `Z` - Zoom Toggle
- `N` - Cycle Nav Point
- `L` - Light Amplification
- `P` - Power Toggle
- `/` - Cycle Radar Range

## Copyright and License Information

PixelMek - Copyright (C) 2016 Eric Harbeston ([harbdog](https://github.com/harbdog))

This program is free software; you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation; either version 2 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU General Public License for more details.

_MechWarrior, BattleMech, ‘Mech, and AeroTech are registered trademarks of
The Topps Company, Inc. Original BattleTech material Copyright by Catalyst Game Labs
All Rights Reserved. Used without permission._

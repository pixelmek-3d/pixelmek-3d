package game

import (
	"fmt"
	"image/color"
	"math"
	"sort"
	"strings"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/harbdog/raycaster-go/geom"
	"github.com/pixelmek-3d/pixelmek-3d/game/model"
	"github.com/pixelmek-3d/pixelmek-3d/game/render/sprites"
	"github.com/pixelmek-3d/pixelmek-3d/game/resources"
	"github.com/tinne26/etxt"
)

type UnitMenu struct {
	*MenuModel
	purpose      UnitMenuPurpose
	selectedUnit model.Unit
	tickUpdaters []tickUpdater
}

type UnitMenuPurpose int

const (
	PlayerUnitMenu UnitMenuPurpose = iota
	FriendlyUnitMenu
	EnemyUnitMenu
)

type unitPageContainer struct {
	unitMenu         *UnitMenu
	widget           *widget.Container
	variantContainer *widget.Container
	flipBook         *widget.FlipBook
}

type unitPage struct {
	title    string
	content  *widget.Container
	unit     model.Unit
	variants []model.Unit
}

type UnitCardStyle int

const (
	UnitCardSelect UnitCardStyle = iota
	UnitCardLaunch
	UnitCardGame
	UnitCardDebrief
)

type UnitCard struct {
	*widget.Container
	style        UnitCardStyle
	res          *uiResources
	fontRenderer *etxt.Renderer
	unit         model.Unit
	unitContent  *widget.Container
	equipContent *widget.Container

	sprite         any
	spriteImg      *ebiten.Image
	spriteImgScale float64
	humanScaleImg  *ebiten.Image
}

type unitCardWeapon struct {
	weapon   model.Weapon
	quantity int
}

func UnitMenuPurposeString(p UnitMenuPurpose) string {
	switch p {
	case PlayerUnitMenu:
		return "Player"
	case FriendlyUnitMenu:
		return "Ally"
	case EnemyUnitMenu:
		return "Enemy"
	}
	return ""
}

func createUnitMenu(g *Game, purpose UnitMenuPurpose) *UnitMenu {
	var ui *ebitenui.UI = &ebitenui.UI{}

	menu := &UnitMenu{
		MenuModel: &MenuModel{
			game:   g,
			ui:     ui,
			active: true,
		},
		purpose:      purpose,
		selectedUnit: nil,
	}

	menu.initResources()
	menu.initMenu()

	return menu
}

func (m *UnitMenu) initMenu() {
	m.MenuModel.initMenu()
	m.root.SetBackgroundImage(m.Resources().background)

	// menu title
	titleBar := unitTitleContainer(m)
	m.root.AddChild(titleBar)

	// unit selection
	selection := unitMenuSelectionContainer(m)
	m.root.AddChild(selection)

	// footer
	footer := unitMenuFooterContainer(m)
	m.root.AddChild(footer)
}

func (m *UnitMenu) Update() {
	for _, updater := range m.tickUpdaters {
		updater.update()
	}
	m.ui.Update()
}

func (m *UnitMenu) Draw(screen *ebiten.Image) {
	m.ui.Draw(screen)
}

func unitTitleContainer(m *UnitMenu) *widget.Container {
	res := m.Resources()

	title := "Unit Selection: " + UnitMenuPurposeString(m.purpose)

	c := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(res.panel.titleBar),
		widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(1),
			widget.GridLayoutOpts.Stretch([]bool{true}, []bool{true}),
			widget.GridLayoutOpts.Padding(&widget.Insets{
				Left:   m.Padding(),
				Right:  m.Padding(),
				Top:    m.Padding(),
				Bottom: m.Padding(),
			}))))

	c.AddChild(widget.NewText(
		widget.TextOpts.Text(title, res.text.bigTitleFace, res.text.idleColor),
		widget.TextOpts.Position(widget.TextPositionStart, widget.TextPositionCenter),
	))

	return c
}

func unitMenuFooterContainer(m *UnitMenu) *widget.Container {
	game := m.Game()
	res := m.Resources()

	c := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(res.panel.titleBar),
		widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(3),
			widget.GridLayoutOpts.Stretch([]bool{false, true, false}, []bool{false}),
			widget.GridLayoutOpts.Padding(&widget.Insets{
				Left:   m.Padding(),
				Right:  m.Padding(),
				Top:    m.Padding(),
				Bottom: m.Padding(),
			}))))

	back := widget.NewButton(
		widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{
			Stretch: true,
		})),
		widget.ButtonOpts.Image(res.button.image),
		widget.ButtonOpts.Text("Back", res.button.face, res.button.text),
		widget.ButtonOpts.TextPadding(res.button.padding),
		widget.ButtonOpts.ClickedHandler(func(args *widget.ButtonClickedEventArgs) {
			iScene, _ := game.scene.(MenuScene)
			iScene.back()
		}),
	)
	c.AddChild(back)

	c.AddChild(newBlankSeparator(m.Resources(), m.Padding(), widget.RowLayoutData{
		Stretch: true,
	}))

	next := widget.NewButton(
		widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{
			Stretch: true,
		})),
		widget.ButtonOpts.Image(res.button.image),
		widget.ButtonOpts.Text("Next", res.button.face, res.button.text),
		widget.ButtonOpts.TextPadding(res.button.padding),
		widget.ButtonOpts.ClickedHandler(func(args *widget.ButtonClickedEventArgs) {
			iScene, _ := game.scene.(MenuScene)
			iScene.next()
		}),
	)
	c.AddChild(next)

	return c
}

func unitMenuSelectionContainer(m *UnitMenu) widget.PreferredSizeLocateableWidget {
	res := m.Resources()
	game := m.Game()

	chassisList := []string{}
	chassisMap := make(map[string][]model.Unit, 32)
	for _, unitResource := range game.resources.GetMechResourceList() {
		chassis := unitResource.Name
		_, found := chassisMap[chassis]
		if !found {
			chassisList = append(chassisList, chassis)
			chassisMap[chassis] = make([]model.Unit, 0, 4)
		}
		unit := game.createModelMechFromResource(unitResource)
		if m.purpose == PlayerUnitMenu || m.purpose == FriendlyUnitMenu {
			unit.SetTeam(-1)
		}
		chassisMap[chassis] = append(chassisMap[chassis], unit)
	}

	c := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Padding(&widget.Insets{
				Left:  m.Spacing(),
				Right: m.Spacing(),
			}),
			widget.GridLayoutOpts.Columns(2),
			widget.GridLayoutOpts.Stretch([]bool{false, true}, []bool{true}),
			widget.GridLayoutOpts.Spacing(m.Spacing(), 0),
		)))

	// sort by weight and then chassis name
	sort.Slice(chassisList, func(i, j int) bool {
		unitA, unitB := chassisMap[chassisList[i]][0], chassisMap[chassisList[j]][0]
		if unitA.Tonnage() == unitB.Tonnage() {
			return unitA.Name() < unitB.Name()
		}
		return unitA.Tonnage() < unitB.Tonnage()
	})

	// sort within chassis by variant designation (except Prime comes first)
	for _, variantList := range chassisMap {
		sort.Slice(variantList, func(i, j int) bool {
			unitA, unitB := variantList[i], variantList[j]

			if strings.HasSuffix(strings.ToLower(unitA.Variant()), "prime") {
				return true
			} else if strings.HasSuffix(strings.ToLower(unitB.Variant()), "prime") {
				return false
			}
			return unitA.Variant() < unitB.Variant()
		})
	}

	pages := make([]any, 0, 1+len(chassisMap))

	// add entry for random unit
	randomUnitPage := unitSelectionPage(m, nil, []model.Unit{})
	pages = append(pages, randomUnitPage)

	for _, chassis := range chassisList {
		unitList := chassisMap[chassis]
		unitPage := unitSelectionPage(m, unitList[0], unitList)
		pages = append(pages, unitPage)
	}

	pageContainer := newUnitPageContainer(m)

	pageList := widget.NewList(
		widget.ListOpts.Entries(pages),
		widget.ListOpts.EntryLabelFunc(func(e any) string {
			return e.(*unitPage).title
		}),
		widget.ListOpts.ScrollContainerImage(res.list.image),
		widget.ListOpts.SliderParams(&widget.SliderParams{
			TrackImage:    res.list.track,
			HandleImage:   res.list.handle,
			MinHandleSize: res.list.handleSize,
			TrackPadding:  res.list.trackPadding,
		}),
		widget.ListOpts.EntryColor(res.list.entry),
		widget.ListOpts.EntryFontFace(res.list.face),
		widget.ListOpts.EntryTextPadding(res.list.entryPadding),
		widget.ListOpts.HideHorizontalSlider(),
		widget.ListOpts.EntryTextPosition(widget.TextPositionStart, widget.TextPositionCenter),
		widget.ListOpts.EntrySelectedHandler(func(args *widget.ListEntrySelectedEventArgs) {
			nextPage := args.Entry.(*unitPage)
			pageContainer.setPage(nextPage)
			m.Root().RequestRelayout()

			m.selectedUnit = nextPage.unit
		}))

	c.AddChild(pageList)

	c.AddChild(pageContainer.widget)

	pageList.SetSelectedEntry(pages[0])

	return c
}

func newUnitPageContainer(m *UnitMenu) *unitPageContainer {
	res := m.Resources()

	c := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(res.panel.image),
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Padding(res.panel.padding),
			widget.RowLayoutOpts.Spacing(m.Spacing()))),
	)

	variantContainer := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Padding(&widget.Insets{
				Left:  0,
				Right: 0,
			}),
			widget.GridLayoutOpts.Columns(2),
			widget.GridLayoutOpts.Stretch([]bool{true, false}, []bool{false}),
			widget.GridLayoutOpts.Spacing(m.Spacing(), 0),
		)))
	c.AddChild(variantContainer)

	flipBook := widget.NewFlipBook(
		widget.FlipBookOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{
			Stretch: true,
		}))),
	)
	c.AddChild(flipBook)

	return &unitPageContainer{
		unitMenu:         m,
		widget:           c,
		variantContainer: variantContainer,
		flipBook:         flipBook,
	}
}

func (p *unitPageContainer) setPage(page *unitPage) {
	p.variantContainer.RemoveChildren()
	m := p.unitMenu
	res := m.Resources()

	// update page unit content to current unit
	page.setUnit(m, page.unit)

	// show unit chassis name
	chassisName := "Random"
	if page.unit != nil {
		chassisName = page.unit.Name()
	}
	chassisText := widget.NewText(widget.TextOpts.Text(chassisName, res.text.face, res.text.idleColor))
	p.variantContainer.AddChild(chassisText)

	// show unit variant selection
	if page.unit != nil {
		comboVariants := []any{}
		for _, v := range page.variants {
			comboVariants = append(comboVariants, v)
		}

		variantCombo := newListComboButton(
			comboVariants,
			page.unit,
			func(e any) string {
				u := e.(model.Unit)
				if u != nil {
					return u.Variant()
				}
				return "?"
			},
			func(e any) string {
				u := e.(model.Unit)
				if u != nil {
					return u.Variant()
				}
				return "?"
			},
			func(args *widget.ListComboButtonEntrySelectedEventArgs) {
				u := args.Entry.(model.Unit)
				m.selectedUnit = u

				// update page content info
				page.setUnit(m, u)
			},
			res)

		p.variantContainer.AddChild(variantCombo)

		if len(comboVariants) <= 1 {
			// only allow variant selection if more than one to choose from
			variantCombo.GetWidget().Disabled = true
		}
	}
	p.variantContainer.RequestRelayout()

	p.flipBook.SetPage(page.content)
	p.flipBook.RequestRelayout()
}

func unitSelectionPage(_ *UnitMenu, unit model.Unit, variants []model.Unit) *unitPage {
	// create page stub container, not loading unit data until the page/variant is selected

	var unitName, unitTonnage string
	if unit == nil {
		unitName = "Random"
		unitTonnage = "??"
	} else {
		unitName = unit.Name()
		unitTonnage = fmt.Sprintf("%0.0f", unit.Tonnage())
	}

	page := &unitPage{
		title:    fmt.Sprintf("%s - %s", unitTonnage, unitName),
		content:  newPageContentContainer(),
		unit:     unit,
		variants: variants,
	}
	return page
}

func (p *unitPage) setUnit(m *UnitMenu, unit model.Unit) {
	p.content.RemoveChildren()
	p.unit = unit

	unitCard := createUnitCard(m.game, m.Resources(), unit, UnitCardSelect)
	m.setUnitCardUpdater(unitCard)
	p.content.AddChild(unitCard)
}

func createUnitCard(g *Game, res *uiResources, unit model.Unit, style UnitCardStyle) *UnitCard {
	cardContainer := widget.NewContainer(
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Stretch: true,
			}),
		),
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(1),
			widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, false, true}),
			widget.GridLayoutOpts.Spacing(0, 0)),
		),
	)
	// create and configure font renderer
	fontRenderer := etxt.NewRenderer()
	fontRenderer.SetCacheHandler(g.fonts.HUDFont.FontCache.NewHandler())
	fontRenderer.SetFont(g.fonts.HUDFont.Font)
	fontRenderer.SetColor(color.NRGBA{255, 255, 255, 255})

	unitCard := &UnitCard{
		Container:    cardContainer,
		style:        style,
		fontRenderer: fontRenderer,
		res:          res,
		unit:         unit,
	}

	// load human image to show next to unit for scale
	unitCard.humanScaleImg, _, _ = resources.NewImageFromFile("menu/human-scale.png")

	switch style {
	case UnitCardLaunch:
		// also show chassis name and variant header
		chassisVariant := "Random Mech"
		if unit != nil {
			chassisVariant = fmt.Sprintf("%s\n%s", unit.Name(), unit.Variant())
		}
		chassisText := widget.NewText(widget.TextOpts.Text(chassisVariant, res.text.titleFace, res.text.idleColor))
		cardContainer.AddChild(chassisText)
	case UnitCardGame, UnitCardDebrief:
		// also show chassis name and variant header
		chassisVariant := fmt.Sprintf("%s / %s", unit.Name(), unit.Variant())
		chassisText := widget.NewText(widget.TextOpts.Text(chassisVariant, res.text.face, res.text.idleColor))
		cardContainer.AddChild(chassisText)
	}

	unitTable := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Spacing(g.menu.Spacing()),
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
		)),
	)
	cardContainer.AddChild(unitTable)

	// show unit image graphic
	var sprite *sprites.Sprite
	var opts UnitSpriteOptions
	if g.mission != nil && unit != nil {
		opts = UnitSpriteOptions{Camo: g.mission.TeamCamo(unit.Team())}
	}

	switch interfaceType := unit.(type) {
	case *model.Mech:
		mSprite := g.CreateUnitSprite(unit, opts).(*sprites.MechSprite)
		sprite = mSprite.Sprite

		// TODO: create interface for Sprite like was done for Unit to make things better
		unitCard.sprite = mSprite
		mSprite.SetMechAnimation(sprites.MECH_ANIMATE_STRUT, false)
	case nil:
		// nil represents random unit selection
		sprite = nil
	default: // TODO: handle any unit type
		panic(fmt.Errorf("create unit card for unit type not implemented: %v", interfaceType))
	}

	var imageLabel widget.PreferredSizeLocateableWidget
	if sprite == nil {
		imageLabel = widget.NewLabel(widget.LabelOpts.Text("?", res.fonts.bigTitleFace, res.label.text))
	} else {
		// TODO: scale sprite image size based on unit height
		imageH := float64(g.screenHeight) / 5
		spriteW, spriteH := float64(sprite.Texture().Bounds().Dx()), float64(sprite.Texture().Bounds().Dy())
		imageScale := imageH / spriteH

		unitImage := ebiten.NewImage(int(spriteW*imageScale), int(spriteH*imageScale))
		imageLabel = widget.NewGraphic(
			widget.GraphicOpts.Image(unitImage),
		)

		unitCard.spriteImg = unitImage
		unitCard.spriteImgScale = sprite.Scale() * imageScale
	}
	unitTable.AddChild(imageLabel)

	if unit == nil {
		// no more content to add for random unit select
		return unitCard
	}

	// unit content container
	unitCard.unitContent = widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Padding(&widget.Insets{
				Left:  g.menu.Spacing(),
				Right: g.menu.Spacing(),
			}),
			widget.GridLayoutOpts.Columns(3),
			widget.GridLayoutOpts.Stretch([]bool{false, false, true}, []bool{false, false, false, false, false}),
			widget.GridLayoutOpts.Spacing(g.menu.Spacing(), g.menu.Spacing()/4),
		)))
	unitTable.AddChild(unitCard.unitContent)

	// unit specifications (tonnage, speed, jumpjets, armor, structure)
	unitCard.updateUnitContent()

	// armament summary container
	unitCard.equipContent = widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Spacing(0),
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
		)),
	)
	cardContainer.AddChild(unitCard.equipContent)

	// unit weapons and ammo
	unitCard.updateEquipmentContent()

	return unitCard
}

func (m *UnitMenu) setUnitCardUpdater(c *UnitCard) {
	// make sure only one unit card is set at a time
	newTickUpdaters := make([]tickUpdater, 0, len(m.tickUpdaters)+1)
	for _, updater := range m.tickUpdaters {
		if _, found := updater.(*UnitCard); found {
			continue
		}
		newTickUpdaters = append(newTickUpdaters, updater)
	}
	newTickUpdaters = append(newTickUpdaters, c)
	m.tickUpdaters = newTickUpdaters
}

func (c *UnitCard) update() {
	if c.sprite == nil || c.spriteImg == nil {
		return
	}

	var img *ebiten.Image

	switch c.sprite.(type) {
	case *sprites.MechSprite:
		mSprite := c.sprite.(*sprites.MechSprite)
		mSprite.Update(nil)
		img = mSprite.Texture()
	}
	if img == nil {
		return
	}

	w, h := float64(c.spriteImg.Bounds().Dx()), float64(c.spriteImg.Bounds().Dy())
	c.spriteImg.Clear()

	// draw a unit meter height scale
	offX := c.drawUnitHeightScale(c.spriteImg)

	// determine sprite translation so it renders at bottom center of sprite image space
	tW, tH := float64(img.Bounds().Dx())*c.spriteImgScale, float64(img.Bounds().Dy())*c.spriteImgScale
	tX, tY := offX+(w-tW)/2, (h - tH)

	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterNearest
	op.GeoM.Scale(c.spriteImgScale, c.spriteImgScale)
	op.GeoM.Translate(tX, tY)
	c.spriteImg.DrawImage(img, op)
}

func (c *UnitCard) updateUnitContent() {
	if c.unitContent == nil {
		return
	}

	unit := c.unit
	unitContent := c.unitContent
	res := c.res

	unitContent.RemoveChildren()

	armor, maxArmor := unit.ArmorPoints(), unit.MaxArmorPoints()
	structure, maxStructure := unit.StructurePoints(), unit.MaxStructurePoints()

	var armorString, structureString string
	switch c.style {
	case UnitCardGame, UnitCardDebrief:
		armorPercent, structurePercent := 100*armor/maxArmor, 100*structure/maxStructure
		armorString = fmt.Sprintf("%0.0f%% (%0.0f/%0.0f)", armorPercent, armor, maxArmor)
		structureString = fmt.Sprintf("%0.0f%% (%0.0f/%0.0f)", structurePercent, structure, maxStructure)
	default:
		armorString = fmt.Sprintf("%0.0f", maxArmor)
		structureString = fmt.Sprintf("%0.0f", maxStructure)
	}

	massString := fmt.Sprintf("%0.0f Tons", unit.Tonnage())
	massText := newUnitContentText(res, massString)
	massPipsImg := unitPipsRatingImage(res, uint(unit.Tonnage()), 10, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	massPips := widget.NewGraphic(
		widget.GraphicOpts.Image(massPipsImg),
	)
	unitContent.AddChild(newUnitContentText(res, "Mass:"))
	unitContent.AddChild(massPips)
	unitContent.AddChild(massText)

	firepower := unit.Firepower()
	firepowerString := fmt.Sprintf("%0.1f", firepower)
	firepowerText := newUnitContentText(res, firepowerString)
	firepowerPipsImg := unitPipsRatingImage(res, uint(firepower), 10, color.NRGBA{R: 200, G: 0, B: 0, A: 255})
	firepowerPips := widget.NewGraphic(
		widget.GraphicOpts.Image(firepowerPipsImg),
	)
	unitContent.AddChild(newUnitContentText(res, "Firepower:"))
	unitContent.AddChild(firepowerPips)
	unitContent.AddChild(firepowerText)

	topSpeedKph := unit.MaxVelocity() * model.VELOCITY_TO_KPH
	speedString := fmt.Sprintf("%0.1f kph", topSpeedKph)
	speedText := newUnitContentText(res, speedString)
	speedPipsImg := unitPipsRatingImage(res, uint(topSpeedKph), 20, color.NRGBA{R: 18, G: 255, B: 0, A: 255})
	speedPips := widget.NewGraphic(
		widget.GraphicOpts.Image(speedPipsImg),
	)
	unitContent.AddChild(newUnitContentText(res, "Top Speed:"))
	unitContent.AddChild(speedPips)
	unitContent.AddChild(speedText)

	armorText := newUnitContentText(res, armorString)
	armorPipsImg := unitPipsRatingImage(res, uint(armor), 30, color.NRGBA{R: 231, G: 195, B: 75, A: 255})
	armorPips := widget.NewGraphic(
		widget.GraphicOpts.Image(armorPipsImg),
	)
	unitContent.AddChild(newUnitContentText(res, "Armor:"))
	unitContent.AddChild(armorPips)
	unitContent.AddChild(armorText)

	structureText := newUnitContentText(res, structureString)
	structurePipsImg := unitPipsRatingImage(res, uint(structure), 30, color.NRGBA{R: 0, G: 205, B: 255, A: 255})
	structurePips := widget.NewGraphic(
		widget.GraphicOpts.Image(structurePipsImg),
	)
	unitContent.AddChild(newUnitContentText(res, "Structure:"))
	unitContent.AddChild(structurePips)
	unitContent.AddChild(structureText)

	if unit.JumpJets() > 0 {
		// TODO: jump jet distance instead of quantity
		jjString := fmt.Sprintf("%d", unit.JumpJets())
		jjText := newUnitContentText(res, jjString)
		jjPipsImg := unitPipsRatingImage(res, uint(unit.JumpJets()), 1, color.NRGBA{R: 255, G: 108, B: 0, A: 255})
		jjPips := widget.NewGraphic(
			widget.GraphicOpts.Image(jjPipsImg),
		)
		unitContent.AddChild(newUnitContentText(res, "Jump Jets:"))
		unitContent.AddChild(jjPips)
		unitContent.AddChild(jjText)
	}
}

func (c *UnitCard) updateEquipmentContent() {
	if c.equipContent == nil {
		return
	}

	unit := c.unit
	equipContent := c.equipContent
	res := c.res

	c.equipContent.RemoveChildren()

	// add equipment info for heat sinks and any other equipment (e.g. MASC)
	equipmentText := widget.NewText(
		widget.TextOpts.Text("Equipment:", res.text.face, res.text.idleColor),
		widget.TextOpts.Position(widget.TextPositionStart, widget.TextPositionCenter),
	)
	equipContent.AddChild(equipmentText)

	// heat sink info
	heatSinks := unit.HeatSinks()
	if heatSinks > 0 {
		// TODO: refactor equipment and weapon text/tooltip to reusable function

		// TODO: more heat sink data in tooltip (heat sink type)
		toolTipString := fmt.Sprintf("Heat Dissipation: %0.2f/s", unit.HeatDissipation()*model.TICKS_PER_SECOND)
		toolTip := widget.NewContainer(
			widget.ContainerOpts.BackgroundImage(res.toolTip.background),
			widget.ContainerOpts.Layout(widget.NewRowLayout(
				widget.RowLayoutOpts.Direction(widget.DirectionVertical),
				widget.RowLayoutOpts.Padding(res.toolTip.padding),
				widget.RowLayoutOpts.Spacing(2),
			)))
		toolTipText := widget.NewText(
			widget.TextOpts.Text(toolTipString, res.toolTip.monoFace, res.toolTip.color),
		)
		toolTip.AddChild(toolTipText)

		// TODO: single vs. double heat sinks
		heatSinkString := fmt.Sprintf("%dx %s", heatSinks, "Heat Sinks")
		heatSinkText := widget.NewText(
			widget.TextOpts.Text(heatSinkString, res.text.smallFace, res.text.idleColor),
			widget.TextOpts.Position(widget.TextPositionStart, widget.TextPositionCenter),
			widget.TextOpts.WidgetOpts(widget.WidgetOpts.ToolTip(widget.NewToolTip(
				widget.ToolTipOpts.Content(toolTip),
			))),
		)
		equipContent.AddChild(heatSinkText)
	}

	// equipment info
	for _, equip := range unit.Equipment() {
		// TODO: longer description for equipment type
		eTypeStr := strings.ToUpper(equip.Type().String())
		toolTipString := fmt.Sprintf("%s", eTypeStr)
		toolTip := widget.NewContainer(
			widget.ContainerOpts.BackgroundImage(res.toolTip.background),
			widget.ContainerOpts.Layout(widget.NewRowLayout(
				widget.RowLayoutOpts.Direction(widget.DirectionVertical),
				widget.RowLayoutOpts.Padding(res.toolTip.padding),
				widget.RowLayoutOpts.Spacing(2),
			)))
		toolTipText := widget.NewText(
			widget.TextOpts.Text(toolTipString, res.toolTip.monoFace, res.toolTip.color),
		)
		toolTip.AddChild(toolTipText)

		equipString := fmt.Sprintf("%s", eTypeStr)
		equipText := widget.NewText(
			widget.TextOpts.Text(equipString, res.text.smallFace, res.text.idleColor),
			widget.TextOpts.Position(widget.TextPositionStart, widget.TextPositionCenter),
			widget.TextOpts.WidgetOpts(widget.WidgetOpts.ToolTip(widget.NewToolTip(
				widget.ToolTipOpts.Content(toolTip),
			))),
		)
		equipContent.AddChild(equipText)
	}

	// add armament info for weapons and ammo
	armamentText := widget.NewText(
		widget.TextOpts.Text("Armament:", res.text.face, res.text.idleColor),
		widget.TextOpts.Position(widget.TextPositionStart, widget.TextPositionCenter),
	)
	equipContent.AddChild(armamentText)

	for _, weapon := range armamentSummary(unit) {
		weaponFull := weapon.weapon.Name()
		weaponShort := weapon.weapon.ShortName()
		weaponStats := weapon.weapon.Summary()

		// more weapon data in tooltip
		toolTipString := fmt.Sprintf("%dx %s\n\n%s", weapon.quantity, weaponFull, weaponStats)
		toolTip := widget.NewContainer(
			widget.ContainerOpts.BackgroundImage(res.toolTip.background),
			widget.ContainerOpts.Layout(widget.NewRowLayout(
				widget.RowLayoutOpts.Direction(widget.DirectionVertical),
				widget.RowLayoutOpts.Padding(res.toolTip.padding),
				widget.RowLayoutOpts.Spacing(2),
			)))
		toolTipText := widget.NewText(
			widget.TextOpts.Text(toolTipString, res.toolTip.monoFace, res.toolTip.color),
		)
		toolTip.AddChild(toolTipText)

		weaponString := fmt.Sprintf("%dx %s", weapon.quantity, weaponShort)
		weaponText := widget.NewText(
			widget.TextOpts.Text(weaponString, res.text.smallFace, res.text.idleColor),
			widget.TextOpts.Position(widget.TextPositionStart, widget.TextPositionCenter),
			widget.TextOpts.WidgetOpts(widget.WidgetOpts.ToolTip(widget.NewToolTip(
				widget.ToolTipOpts.Content(toolTip),
			))),
		)
		equipContent.AddChild(weaponText)
	}

	ammo := unit.Ammunition()
	var ammoBins []*model.AmmoBin
	if ammo != nil {
		ammoBins = ammo.AmmoBinList()
	}
	for _, ammoBin := range ammoBins {
		forWeapon := ammoBin.ForWeapon()
		ammoCount := ammoBin.AmmoCount()
		ammoMax := ammoBin.AmmoMax()

		ammoShort := ammoBin.AmmoType().ShortName()
		ammoFull := ammoBin.AmmoType().Name()
		if model.AMMO_BALLISTIC == ammoBin.AmmoType() {
			// ballistic ammo needs to show for weapon specific name
			ammoShort = forWeapon.ShortName()
			ammoFull = forWeapon.Name()
		}

		var ammoString, toolTipString string
		switch c.style {
		case UnitCardGame, UnitCardDebrief:
			// in-game show ammo and max ammo counts
			ammoString = fmt.Sprintf("%s Ammo (%d/%d)", ammoShort, ammoCount, ammoMax)
			toolTipString = fmt.Sprintf("Ammo for %s (%d/%d)", ammoFull, ammoCount, ammoMax)
		default:
			ammoString = fmt.Sprintf("%s Ammo (%d)", ammoShort, ammoMax)
			toolTipString = fmt.Sprintf("Ammo for %s (%d)", ammoFull, ammoMax)
		}

		toolTip := widget.NewContainer(
			widget.ContainerOpts.BackgroundImage(res.toolTip.background),
			widget.ContainerOpts.Layout(widget.NewRowLayout(
				widget.RowLayoutOpts.Direction(widget.DirectionVertical),
				widget.RowLayoutOpts.Padding(res.toolTip.padding),
				widget.RowLayoutOpts.Spacing(2),
			)))
		toolTipText := widget.NewText(
			widget.TextOpts.Text(toolTipString, res.toolTip.monoFace, res.toolTip.color),
		)
		toolTip.AddChild(toolTipText)

		ammoText := widget.NewText(
			widget.TextOpts.Text(ammoString, res.text.smallFace, res.text.idleColor),
			widget.TextOpts.Position(widget.TextPositionStart, widget.TextPositionCenter),
			widget.TextOpts.WidgetOpts(widget.WidgetOpts.ToolTip(widget.NewToolTip(
				widget.ToolTipOpts.Content(toolTip),
			))),
		)
		equipContent.AddChild(ammoText)
	}
}

func (c *UnitCard) updateContent(g *Game) {
	if c.unit == nil {
		return
	}

	switch c.style {
	case UnitCardGame:
		c.updateUnitContent()
		c.updateEquipmentContent()
	}
}

func (c *UnitCard) drawUnitHeightScale(img *ebiten.Image) float64 {
	h := float64(img.Bounds().Dy())

	// draw scale number text
	fontPxSize := h / 12
	if fontPxSize < 1 {
		fontPxSize = 1
	}
	c.fontRenderer.SetSize(fontPxSize)
	c.fontRenderer.SetAlign(etxt.Top | etxt.Left)
	c.fontRenderer.Draw(img, "20", 0, -1)
	c.fontRenderer.SetAlign(etxt.VertCenter | etxt.Left)
	c.fontRenderer.Draw(img, "10", 0, int(h/2))
	c.fontRenderer.SetAlign(etxt.Bottom | etxt.Left)
	c.fontRenderer.Draw(img, " m", 0, int(h+1))

	// adjust offset of left side of scale to fit number text
	offX := float32(math.Ceil(fontPxSize * 1.5))

	if c.humanScaleImg != nil {
		// draw human scale image
		humanScaleImgHeight := float64(c.humanScaleImg.Bounds().Dy())
		humanScale := (2.0 / model.METERS_PER_UNIT) * (h / humanScaleImgHeight)
		humanScaleH := humanScaleImgHeight * humanScale
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterPixelated
		op.GeoM.Scale(humanScale, humanScale)
		op.GeoM.Translate(float64(offX+10), h-humanScaleH)
		img.DrawImage(c.humanScaleImg, op)
	}

	// TODO: stroke thickness based on image size
	sT := float32(2)
	// vertical scale lines
	vector.StrokeLine(img, offX+sT/2, 0, offX+sT/2, float32(h), sT, color.White, false)

	// left horizontal indicator pips
	vector.StrokeLine(img, offX+sT, sT/2, offX+sT+6, sT/2, sT, color.White, false)
	vector.StrokeLine(img, offX+sT, float32(h/4)-sT/2, offX+sT+4, float32(h/4)-sT/2, sT, color.White, false)
	vector.StrokeLine(img, offX+sT, float32(h/2)-sT/2, offX+sT+6, float32(h/2)-sT/2, sT, color.White, false)
	vector.StrokeLine(img, offX+sT, float32(3*h/4)-sT/2, offX+sT+4, float32(3*h/4)-sT/2, sT, color.White, false)
	vector.StrokeLine(img, offX+sT, float32(h)-sT/2, offX+sT+6, float32(h)-sT/2, sT, color.White, false)

	return float64(offX)
}

func newUnitContentText(res *uiResources, str string) *widget.Text {
	return widget.NewText(
		widget.TextOpts.Text(str, res.text.smallFace, res.text.idleColor),
		widget.TextOpts.Position(widget.TextPositionStart, widget.TextPositionCenter),
	)
}

func armamentSummary(unit model.Unit) []*unitCardWeapon {
	if unit == nil {
		return []*unitCardWeapon{}
	}

	weaponSummaryList := make([]*unitCardWeapon, 0, len(unit.Armament()))
	for _, weapon := range unit.Armament() {
		name := weapon.Name()

		var foundSummary *unitCardWeapon
		for _, summary := range weaponSummaryList {
			if summary.weapon.Name() == name {
				foundSummary = summary
				break
			}
		}

		if foundSummary == nil {
			newSummary := &unitCardWeapon{
				weapon:   weapon,
				quantity: 1,
			}
			weaponSummaryList = append(weaponSummaryList, newSummary)
		} else {
			foundSummary.quantity += 1
		}
	}

	return weaponSummaryList
}

// unitPipsRatingImage creates a simple series of rectangular pips of a normalized size (`n / nStep` out of 10 pips)
func unitPipsRatingImage(res *uiResources, n, nStep uint, clr color.Color) *ebiten.Image {
	// min 0, max 10 pips
	nPips := geom.ClampInt(int(math.Round(float64(n)/float64(nStep))), 0, 10)

	// dynamic image size from menu size
	size := float64(res.menuSize) * (float64(1) / float64(30))
	w, h := int(size)*5, int(size)
	pipSpacing := float32(w) / 10

	img := ebiten.NewImage(w, h) // TODO: use the UI size to determine width/height

	for i := range nPips {
		vector.FillRect(img, float32(i)*pipSpacing+1, 1, pipSpacing-2, float32(h)-2, clr, false)
	}
	return img
}

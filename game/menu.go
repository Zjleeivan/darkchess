package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

// Menu 表示游戏菜单系统
type Menu struct {
	// 菜单状态
	activeMenu string // 当前激活的菜单项：'游戏', '选项', '帮助', ''

	// 菜单按钮矩形（用于点击检测）
	menuRects map[string]struct{ x, y, width, height int }

	// 引用游戏实例，用于回调
	game *Game
}

// 菜单配置
type MenuConfig struct {
	ID       string
	Text     string
	Options  []MenuOption
	Width    int
	Height   int
	Position int // 在菜单栏中的位置索引
}

// 菜单选项
type MenuOption struct {
	Text     string
	Action   func()
	IsToggle bool
	GetState func() bool
}

// 菜单配置常量
var (
	menuConfigs = map[string]MenuConfig{
		"游戏": {
			ID:   "游戏",
			Text: "游戏",
			Options: []MenuOption{
				{Text: "新游戏 (R)", Action: nil},
				{Text: "退出游戏 (ESC)", Action: nil},
			},
			Width:    80,
			Height:   25,
			Position: 0,
		},
		"选项": {
			ID:   "选项",
			Text: "选项",
			Options: []MenuOption{
				{Text: "非常简单", Action: nil, IsToggle: true, GetState: nil},
				{Text: "简单", Action: nil, IsToggle: true, GetState: nil},
				{Text: "中等", Action: nil, IsToggle: true, GetState: nil},
				{Text: "困难", Action: nil, IsToggle: true, GetState: nil},
				{Text: "非常困难", Action: nil, IsToggle: true, GetState: nil},
				{Text: "显示被吃子", Action: nil, IsToggle: true, GetState: nil},
				{Text: "防守模式", Action: nil, IsToggle: true, GetState: nil},
				{Text: "明棋模式", Action: nil, IsToggle: true, GetState: nil},
			},
			Width:    80,
			Height:   25,
			Position: 1,
		},
		"帮助": {
			ID:   "帮助",
			Text: "帮助",
			Options: []MenuOption{
				{Text: "游戏规则", Action: nil},
				{Text: "关于游戏", Action: nil},
			},
			Width:    80,
			Height:   25,
			Position: 2,
		},
	}

	// 难度名称映射
	difficultyNames = map[int]string{
		1: "非常简单",
		2: "简单",
		3: "中等",
		4: "困难",
		5: "非常困难",
	}
)

// NewMenu 创建新的菜单系统
func NewMenu(game *Game) *Menu {
	menu := &Menu{
		activeMenu: "",
		menuRects:  make(map[string]struct{ x, y, width, height int }),
		game:       game,
	}

	// 初始化菜单选项的动作
	menu.initMenuActions()

	return menu
}

// initMenuActions 初始化菜单选项的动作
func (m *Menu) initMenuActions() {
	// 游戏菜单选项
	menuConfigs["游戏"].Options[0].Action = m.game.restartGame
	menuConfigs["游戏"].Options[1].Action = m.game.quitGame

	// 选项菜单选项
	for i := 0; i < 5; i++ {
		diff := i + 1
		menuConfigs["选项"].Options[i].Action = func() {
			m.game.state.Difficulty = diff
			m.game.state.CurrentDifficulty = diff
			println("AI难度:", diff)
		}
		menuConfigs["选项"].Options[i].GetState = func() bool {
			return m.game.state.Difficulty == diff
		}
	}

	// 显示被吃子选项
	menuConfigs["选项"].Options[5].Action = func() {
		m.game.state.ShowCaptured = !m.game.state.ShowCaptured
		m.game.state.CurrentShowCaptured = m.game.state.ShowCaptured
		println("显示被吃棋子:", m.game.state.ShowCaptured)
	}
	menuConfigs["选项"].Options[5].GetState = func() bool {
		return m.game.state.ShowCaptured
	}

	// 防守模式选项
	menuConfigs["选项"].Options[6].Action = func() {
		m.game.state.DefenseMode = !m.game.state.DefenseMode
		m.game.state.CurrentDefenseMode = m.game.state.DefenseMode
		println("防守模式:", m.game.state.DefenseMode)
	}
	menuConfigs["选项"].Options[6].GetState = func() bool {
		return m.game.state.DefenseMode
	}

	// 明棋模式选项
	menuConfigs["选项"].Options[7].Action = func() {
		m.game.state.OpenChessMode = !m.game.state.OpenChessMode
		m.game.state.CurrentOpenChessMode = m.game.state.OpenChessMode
		println("明棋模式:", m.game.state.OpenChessMode)
	}
	menuConfigs["选项"].Options[7].GetState = func() bool {
		return m.game.state.OpenChessMode
	}

	// 帮助菜单选项
	menuConfigs["帮助"].Options[0].Action = m.game.showHelpDialog
	menuConfigs["帮助"].Options[1].Action = m.game.showAboutDialog
}

// Draw 绘制菜单
func (m *Menu) Draw(screen *ebiten.Image) {
	if screen == nil {
		return
	}

	menuHeight := MenuHeight
	menuStartY := 0

	// 绘制菜单栏背景
	m.drawMenuBar(screen, menuStartY, menuHeight)

	// 绘制分隔黑线
	m.drawSeparatorLine(screen, menuStartY, menuHeight)

	// 绘制菜单按钮
	m.drawMenuButtons(screen, menuStartY, menuHeight)

	// 绘制下拉菜单（如果有激活的菜单）
	if m.activeMenu != "" {
		m.drawDropdownMenu(screen)
	}
}

// drawMenuBar 绘制菜单栏背景
func (m *Menu) drawMenuBar(screen *ebiten.Image, startY, height int) {
	menuBg := ebiten.NewImage(m.game.SCREEN_WIDTH, height)
	menuBg.Fill(ColorWhite)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(0, float64(startY))
	screen.DrawImage(menuBg, op)
}

// drawSeparatorLine 绘制分隔线
func (m *Menu) drawSeparatorLine(screen *ebiten.Image, startY, height int) {
	line := ebiten.NewImage(m.game.SCREEN_WIDTH, 2)
	line.Fill(ColorBlack)

	lineOp := &ebiten.DrawImageOptions{}
	lineOp.GeoM.Translate(0, float64(startY+height))
	screen.DrawImage(line, lineOp)
}

// drawMenuButtons 绘制所有菜单按钮
func (m *Menu) drawMenuButtons(screen *ebiten.Image, startY, menuHeight int) {
	buttonWidth := 80
	buttonHeight := 25
	buttonMargin := 10
	buttonY := startY + (menuHeight-buttonHeight)/2
	buttonX := buttonMargin

	// 按位置排序菜单
	menusByPosition := make([]MenuConfig, len(menuConfigs))
	for _, config := range menuConfigs {
		menusByPosition[config.Position] = config
	}

	// 绘制每个菜单按钮
	for _, config := range menusByPosition {
		rect := struct{ x, y, width, height int }{
			x:      buttonX,
			y:      buttonY,
			width:  buttonWidth,
			height: buttonHeight,
		}

		// 保存矩形位置
		m.menuRects[config.ID] = rect

		// 确定按钮颜色
		bgColor := ColorGrayLight
		if m.activeMenu == config.ID {
			bgColor = ColorYellow
		}

		// 绘制按钮
		m.drawMenuButton(screen, rect, config.Text, bgColor)

		buttonX += buttonWidth + buttonMargin
	}
}

// drawMenuButton 绘制单个菜单按钮
func (m *Menu) drawMenuButton(screen *ebiten.Image, rect struct{ x, y, width, height int }, btnText string, bgColor color.RGBA) {
	// 绘制按钮背景
	btn := ebiten.NewImage(rect.width, rect.height)
	btn.Fill(bgColor)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(rect.x), float64(rect.y))
	screen.DrawImage(btn, op)

	// 绘制边框
	border := ebiten.NewImage(rect.width, rect.height)
	border.Fill(ColorBlack)

	borderOp := &ebiten.DrawImageOptions{}
	borderOp.GeoM.Translate(float64(rect.x), float64(rect.y))
	screen.DrawImage(border, borderOp)

	// 绘制圆角效果（简化）
	innerBtn := ebiten.NewImage(rect.width-4, rect.height-4)
	innerBtn.Fill(bgColor)

	innerOp := &ebiten.DrawImageOptions{}
	innerOp.GeoM.Translate(float64(rect.x+2), float64(rect.y+2))
	screen.DrawImage(innerBtn, innerOp)

	// 绘制文本
	textX := rect.x + rect.width/2 - 10
	textY := rect.y + rect.height/2
	m.game.renderer.DrawText(screen, btnText, textX, textY, ColorBlack, 16)
}

// drawDropdownMenu 绘制下拉菜单
func (m *Menu) drawDropdownMenu(screen *ebiten.Image) {
	if m.activeMenu == "" {
		return
	}

	config, exists := menuConfigs[m.activeMenu]
	if !exists {
		return
	}

	rect, exists := m.menuRects[m.activeMenu]
	if !exists {
		return
	}

	dropdownWidth := 180
	dropdownX := rect.x
	dropdownY := MenuHeight
	dropdownHeight := len(config.Options)*35 + 5

	// 绘制下拉菜单容器
	m.drawDropdownContainer(screen, dropdownX, dropdownY, dropdownWidth, dropdownHeight)

	// 绘制菜单选项
	for i, option := range config.Options {
		optionY := dropdownY + 5 + i*35

		// 确定选项文本
		optionText := option.Text
		if option.IsToggle && option.GetState != nil {
			prefix := "  "
			if option.GetState() {
				prefix = "√ "
			}
			optionText = prefix + optionText
		}

		// 绘制选项
		m.drawDropdownOption(screen, dropdownX, optionY, dropdownWidth, optionText)
	}
}

// drawDropdownContainer 绘制下拉菜单容器
func (m *Menu) drawDropdownContainer(screen *ebiten.Image, x, y, width, height int) {
	// 绘制背景
	dropdownRect := ebiten.NewImage(width, height)
	dropdownRect.Fill(ColorWhite)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(x), float64(y))
	screen.DrawImage(dropdownRect, op)

	// 绘制边框
	border := ebiten.NewImage(width, height)
	border.Fill(ColorBlack)

	borderOp := &ebiten.DrawImageOptions{}
	borderOp.GeoM.Translate(float64(x), float64(y))
	screen.DrawImage(border, borderOp)

	// 绘制内部背景
	innerRect := ebiten.NewImage(width-4, height-4)
	innerRect.Fill(ColorWhite)

	innerOp := &ebiten.DrawImageOptions{}
	innerOp.GeoM.Translate(float64(x+2), float64(y+2))
	screen.DrawImage(innerRect, innerOp)
}

// drawDropdownOption 绘制下拉菜单选项
func (m *Menu) drawDropdownOption(screen *ebiten.Image, dropdownX, optionY, dropdownWidth int, text string) {
	// 绘制选项背景
	optionRect := ebiten.NewImage(dropdownWidth-10, 30)
	optionRect.Fill(ColorGrayLight)

	optionOp := &ebiten.DrawImageOptions{}
	optionOp.GeoM.Translate(float64(dropdownX+5), float64(optionY))
	screen.DrawImage(optionRect, optionOp)

	// 绘制选项边框
	optionBorder := ebiten.NewImage(dropdownWidth-10, 30)
	optionBorder.Fill(ColorBlack)

	borderOp := &ebiten.DrawImageOptions{}
	borderOp.GeoM.Translate(float64(dropdownX+5), float64(optionY))
	screen.DrawImage(optionBorder, borderOp)

	// 绘制选项内部
	optionInner := ebiten.NewImage(dropdownWidth-14, 26)
	optionInner.Fill(ColorGrayLight)

	innerOp := &ebiten.DrawImageOptions{}
	innerOp.GeoM.Translate(float64(dropdownX+7), float64(optionY+2))
	screen.DrawImage(optionInner, innerOp)

	// 绘制选项文本
	textX := dropdownX + 15
	textY := optionY + 15
	m.game.renderer.DrawText(screen, text, textX, textY, ColorBlack, 14)
}

// HandleClick 处理菜单点击
func (m *Menu) HandleClick(x, y int) bool {
	// 检查是否在菜单栏范围内
	if y < MenuHeight {
		// 检查点击了哪个菜单按钮
		for menuID, rect := range m.menuRects {
			if rect.x <= x && x < rect.x+rect.width &&
				rect.y <= y && y < rect.y+rect.height {
				// 点击了菜单按钮
				m.activeMenu = menuID
				m.game.needsRedraw = true
				return true
			}
		}

		// 点击了菜单栏但不是按钮，关闭所有菜单
		if m.activeMenu != "" {
			m.activeMenu = ""
			m.game.needsRedraw = true
			return true
		}
	}

	// 如果显示了下拉菜单，检查是否点击了下拉菜单项
	if m.activeMenu != "" {
		config, exists := menuConfigs[m.activeMenu]
		if !exists {
			m.activeMenu = ""
			m.game.needsRedraw = true
			return true
		}

		rect, exists := m.menuRects[m.activeMenu]
		if !exists {
			m.activeMenu = ""
			m.game.needsRedraw = true
			return true
		}

		dropdownWidth := 180
		dropdownX := rect.x
		dropdownY := MenuHeight
		dropdownHeight := len(config.Options)*35 + 5

		// 检查是否点击了下拉菜单区域
		if dropdownX <= x && x < dropdownX+dropdownWidth &&
			dropdownY <= y && y < dropdownY+dropdownHeight {

			// 计算点击的选项索引
			optionHeight := 35
			optionIndex := (y - dropdownY - 5) / optionHeight

			if optionIndex >= 0 && optionIndex < len(config.Options) {
				option := config.Options[optionIndex]
				if option.Action != nil {
					option.Action()
				}
				m.activeMenu = ""
				m.game.needsRedraw = true
				return true
			}
		}

		// 点击了下拉菜单区域外，关闭菜单
		m.activeMenu = ""
		m.game.needsRedraw = true
		return true
	}

	return false
}

// GetActiveMenu 获取当前激活的菜单
func (m *Menu) GetActiveMenu() string {
	return m.activeMenu
}

// SetActiveMenu 设置激活的菜单
func (m *Menu) SetActiveMenu(menu string) {
	m.activeMenu = menu
}

package game

import (
	"image/color"
)

// 屏幕常量
const (
	SCREEN_WIDTH  = 750
	SCREEN_HEIGHT = 380
	FPS           = 30
	WindowTitle   = "中国象棋之暗棋--V1.0"
)

// 棋盘布局常量
const (
	SQUARE_SIZE    = 65
	PADDING        = 10
	BOARD_OFFSET_X = 40
	BOARD_OFFSET_Y = 60
)

// 字号常量
const (
	FontSizeSmall  = 12.0 // 小字号，用于坐标标签
	FontSizeMedium = 16.0 // 中字号，用于棋子文字
	FontSizeLarge  = 20.0 // 大字号，用于菜单和信息
)

// ==================== 颜色常量 ====================

// 颜色常量定义
var (
	// 基础色
	ColorWhite       = color.RGBA{255, 255, 255, 255}
	ColorBlack       = color.RGBA{0, 0, 0, 255}
	ColorTransparent = color.RGBA{0, 0, 0, 0}

	// 灰色系
	ColorGrayLight     = color.RGBA{180, 180, 180, 255}
	ColorGrayMedium    = color.RGBA{150, 150, 150, 255}
	ColorGrayDark      = color.RGBA{100, 100, 100, 255}
	ColorGrayVeryLight = color.RGBA{250, 250, 250, 255} // 浅灰色背景
	ColorGrayBorder    = color.RGBA{180, 180, 180, 255} // 边框灰色

	// 红色系
	ColorRed      = color.RGBA{200, 0, 0, 255}
	ColorRedDark  = color.RGBA{150, 0, 0, 255}
	ColorRedLight = color.RGBA{255, 100, 100, 255}

	// 蓝色系
	ColorBlue = color.RGBA{0, 0, 200, 255}

	// 黄色系
	ColorLightYellow = color.RGBA{255, 202, 152, 255}
	ColorGold        = color.RGBA{255, 215, 0, 255}
	ColorYellow      = color.RGBA{255, 255, 0, 255}

	// 高亮颜色
	ColorGreenHighlight    = color.RGBA{100, 255, 100, 150} // 选中棋子高亮
	ColorYellowHighlight   = color.RGBA{255, 255, 0, 100}   // 可能移动位置高亮
	ColorAISourceHighlight = color.RGBA{150, 150, 150, 180} // AI源格高亮
	ColorAITargetHighlight = color.RGBA{180, 180, 180, 250} // AI目标格高亮
)

// ==================== 菜单常量 ====================

// 菜单常量
const (
	MenuHeight     = 30
	MenuItemWidth  = 80 // 与drawSimpleMenu中的buttonWidth一致
	MenuItemHeight = 25
	MenuItemMargin = 10
)

// 菜单项定义
var MenuItems = []string{"游戏", "选项", "帮助"}

// 菜单项动作
const (
	MenuActionGame   = "game"
	MenuActionOption = "option"
	MenuActionHelp   = "help"
)

// ==================== 键盘快捷键常量 ====================

// 键盘快捷键常量
const (
	KeyRestart = "R"
	KeySave    = "Ctrl+S"
	KeyExit    = "Escape"
	//KeyUndo        = "Ctrl+Z"
	//KeyRedo        = "Ctrl+Y"
	//KeyToggleAI    = "A"
	//KeyToggleDebug = "D"
)

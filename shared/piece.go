package shared

import (
	"image/color"
)

var (
	ColorRed         = color.RGBA{200, 0, 0, 255}
	ColorBlack       = color.RGBA{0, 0, 0, 255}
	ColorLightYellow = color.RGBA{255, 202, 152, 255}
)

// 棋子类型常量
const (
	PieceGeneral  = "general"
	PieceAdvisor  = "advisor"
	PieceElephant = "elephant"
	PieceChariot  = "chariot"
	PieceHorse    = "horse"
	PieceCannon   = "cannon"
	PieceSoldier  = "soldier"
	PieceUnknown  = "unknown"
)

// 棋子等级映射
var PieceLevels = map[string]int{
	PieceGeneral:  7,
	PieceAdvisor:  6,
	PieceElephant: 5,
	PieceChariot:  4,
	PieceHorse:    3,
	PieceCannon:   2,
	PieceSoldier:  1,
	PieceUnknown:  0,
}

// 棋子中文名称映射
var PieceChineseNames = map[string]map[string]string{
	"black": {
		PieceGeneral:  "将",
		PieceAdvisor:  "士",
		PieceElephant: "象",
		PieceChariot:  "車",
		PieceHorse:    "馬",
		PieceCannon:   "包",
		PieceSoldier:  "卒",
	},
	"red": {
		PieceGeneral:  "帅",
		PieceAdvisor:  "仕",
		PieceElephant: "相",
		PieceChariot:  "車",
		PieceHorse:    "馬",
		PieceCannon:   "炮",
		PieceSoldier:  "兵",
	},
}

// Piece 表示一个棋子
type Piece struct {
	Color     string  // "red" 或 "black"
	PieceType string  // 棋子类型
	Level     int     // 棋子等级
	IsFaceUp  bool    // 是否正面朝上
	Row       int     // 行位置 (0-3)
	Col       int     // 列位置 (0-7)
	X         float64 // 屏幕X坐标
	Y         float64 // 屏幕Y坐标
}

// NewPiece 创建一个新棋子
func NewPiece(color, pieceType string, row, col int) *Piece {
	return &Piece{
		Color:     color,
		PieceType: pieceType,
		Level:     PieceLevels[pieceType],
		IsFaceUp:  false,
		Row:       row,
		Col:       col,
	}
}

// GetRow 获取行位置
func (p *Piece) GetRow() int {
	return p.Row
}

// GetCol 获取列位置
func (p *Piece) GetCol() int {
	return p.Col
}

// GetIsFaceUp 获取是否正面朝上
func (p *Piece) GetIsFaceUp() bool {
	return p.IsFaceUp
}

// GetPieceColor 获取棋子的颜色
func (p *Piece) GetPieceColor() color.RGBA {
	if p.Color == "red" {
		return ColorRed // 红色
	}
	return ColorBlack // 黑色
}

// GetBackColor 获取棋子背面颜色
func (p *Piece) GetBackColor() color.RGBA {
	return ColorLightYellow // 浅黄色
}

// GetChineseName 获取棋子的中文名称
func (p *Piece) GetChineseName() string {
	if names, ok := PieceChineseNames[p.Color]; ok {
		if name, ok := names[p.PieceType]; ok {
			return name
		}
	}
	return "?"
}

// MoveTo 移动棋子到新位置
func (p *Piece) MoveTo(row, col int) {
	p.Row = row
	p.Col = col
}

// Copy 复制棋子
func (p *Piece) Copy() *Piece {
	return &Piece{
		Color:     p.Color,
		PieceType: p.PieceType,
		Level:     p.Level,
		IsFaceUp:  p.IsFaceUp,
		Row:       p.Row,
		Col:       p.Col,
		X:         p.X,
		Y:         p.Y,
	}
}

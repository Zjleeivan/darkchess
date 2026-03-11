package main

import (
	"image/color"
	"log"
	"os"

	"github.com/golang/freetype/truetype"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"golang.org/x/image/font"
)

// ================== 全局常量与变量 ==================
// 颜色常量 (避免在 Draw 中重复创建对象)
var (
	colorBackground = color.RGBA{20, 20, 30, 255}
	colorWhite      = color.White
	colorCyan       = color.RGBA{0, 255, 255, 255}
)

// 字体资源
var (
	fontFaces = make(map[float64]font.Face)
	fontData  []byte
)

// ================== 字体管理 ==================
func initFonts() {
	fontPath := "ch.ttf"
	data, err := os.ReadFile(fontPath)
	if err != nil {
		log.Printf("无法读取字体文件 %s: %v", fontPath, err)
		return
	}
	fontData = data
}

func getFace(size float64) font.Face {
	if face, ok := fontFaces[size]; ok {
		return face
	}

	if len(fontData) == 0 {
		return nil
	}

	ttf, err := truetype.Parse(fontData)
	if err != nil {
		log.Printf("字体解析失败: %v", err)
		return nil
	}

	face := truetype.NewFace(ttf, &truetype.Options{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	fontFaces[size] = face
	return face
}

func DrawText(dst *ebiten.Image, msg string, x, y int, c color.Color, size float64) {
	face := getFace(size)
	if face == nil {
		return
	}
	text.Draw(dst, msg, face, x, y, c)
}

// ================== 游戏主体 ==================
type Game struct {
	needsRedraw bool
}

func (g *Game) Update() error {
	// 1. 监听鼠标点击事件
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		log.Println("鼠标点击，触发重绘")
		g.needsRedraw = true
		//g.setSpeed(30) // 提高帧率以响应操作
	}

	// 2. 如果不需要重绘，可以保持低功耗状态
	// (Update 逻辑极简，无额外开销)
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// ⭐️ 核心：如果不需要重绘，直接返回，不执行绘制逻辑
	if !g.needsRedraw {
		return
	}

	// 执行绘制
	screen.Fill(colorBackground)
	DrawText(screen, "游戏：选项：帮助", 50, 80, colorWhite, 48)
	DrawText(screen, "被吃子，玩家，AI，胜利", 50, 130, colorCyan, 24)
	DrawText(screen, "将士象車馬包卒帅仕相炮兵状态玩家", 50, 180, colorWhite, 16)

	g.needsRedraw = false // 重置标志
	//g.setSpeed(5)
}

func (g *Game) Layout(w, h int) (int, int) {
	return 640, 480
}

// setSpeed 操作时恢复高帧率 (响应性优先)
func (g *Game) setSpeed(tps int) {
	ebiten.SetTPS(tps) // 通常是 60 或 144
}

// ================== 主函数 ==================
func main() {
	// 1. 初始化资源
	initFonts()

	// 2. 配置 Ebitengine
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Ebiten 棋牌游戏 - 稳定版")
	ebiten.SetScreenClearedEveryFrame(false) // 关键：保留上一帧，配合惰性刷新
	ebiten.SetTPS(30)
	//ebiten.SetMSAA(4)
	// 3. 启动游戏
	game := &Game{
		needsRedraw: true, // 首次强制重绘
	}

	log.Println("游戏启动 (初始 TPS: 5)")
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal("游戏异常退出:", err)
	}
}

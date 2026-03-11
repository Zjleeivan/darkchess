package game

import (
	_ "embed"
	"image/color"
	"log"
	"math"

	"github.com/golang/freetype/truetype"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
	"golang.org/x/image/font"
)

// 内嵌字体
//
//go:embed ..\font\ch.ttf
var fontFileData []byte

// Renderer 负责渲染游戏界面
type Renderer struct {
	fontFaces map[float64]font.Face
	fontData  []byte
	game      *Game
}

// NewRenderer 创建新的渲染器
func NewRenderer(game *Game) *Renderer {
	r := &Renderer{
		fontFaces: make(map[float64]font.Face),
		game:      game,
	}
	r.initFonts()
	return r
}

func (r *Renderer) initFonts() {
	if len(fontFileData) == 0 {
		log.Fatal("嵌入的字体文件数据为空")
	}

	r.fontData = fontFileData

}

func (r *Renderer) getFace(size float64) font.Face {
	if face, ok := r.fontFaces[size]; ok {
		return face
	}

	if len(r.fontData) == 0 {
		return nil
	}

	ttf, err := truetype.Parse(r.fontData)
	if err != nil {
		log.Printf("字体解析失败: %v", err)
		return nil
	}

	face := truetype.NewFace(ttf, &truetype.Options{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	r.fontFaces[size] = face
	return face
}

// DrawBoard 绘制棋盘
func (r *Renderer) DrawBoard(screen *ebiten.Image, offsetX, offsetY, squareSize, rows, cols int, yOffset, xOffset []string) {
	// 绘制白色背景
	boardWidth := cols * squareSize
	boardHeight := rows * squareSize

	// 绘制棋盘背景
	boardRect := ebiten.NewImage(boardWidth, boardHeight)
	boardRect.Fill(ColorWhite)

	// 绘制棋盘背景
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(offsetX), float64(offsetY))
	screen.DrawImage(boardRect, op)

	// 绘制四周边框双红线
	// 外边框（只绘制边框，不填充）
	drawRectBorder(screen, offsetX-3, offsetY-3, boardWidth+4, boardHeight+4, ColorRed, 2)
	// 内边框
	drawRectBorder(screen, offsetX-1, offsetY-1, boardWidth, boardHeight, ColorRed, 1)

	// 绘制网格线
	// 绘制横线
	for row := 1; row < rows; row++ {
		y := offsetY + row*squareSize
		drawLine(screen, offsetX, y, offsetX+boardWidth, y, ColorRed, 1)
	}

	// 绘制竖线
	for col := 1; col < cols; col++ {
		x := offsetX + col*squareSize
		drawLine(screen, x, offsetY, x, offsetY+boardHeight, ColorRed, 1)
	}

	// 绘制坐标标签
	// 上方列坐标：1-8
	for c := 0; c < cols; c++ {
		x := offsetX + c*squareSize + squareSize/2
		y := offsetY - 15
		r.drawText(screen, xOffset[c], x, y, ColorRed, FontSizeSmall)
	}

	// 左侧行坐标：A-D
	for row := 0; row < rows; row++ {
		x := offsetX - 15
		y := offsetY + row*squareSize + squareSize/2
		r.drawText(screen, yOffset[row], x, y, ColorRed, FontSizeSmall)
	}
}

// DrawPieces 绘制棋子
func (r *Renderer) DrawPieces(screen *ebiten.Image, pieces []interface{}, offsetX, offsetY, squareSize int) {
	for _, piece := range pieces {
		if p, ok := piece.(interface {
			GetRow() int
			GetCol() int
			GetIsFaceUp() bool
			GetPieceColor() color.RGBA
			GetBackColor() color.RGBA
			GetChineseName() string
		}); ok {
			r.DrawPiece(screen, p, offsetX, offsetY, squareSize)
		}
	}
}

// DrawPiece 绘制单个棋子
func (r *Renderer) DrawPiece(screen *ebiten.Image, piece interface {
	GetRow() int
	GetCol() int
	GetIsFaceUp() bool
	GetPieceColor() color.RGBA
	GetBackColor() color.RGBA
	GetChineseName() string
}, offsetX, offsetY, squareSize int) {
	centerX := float64(offsetX + piece.GetCol()*squareSize + squareSize/2)
	centerY := float64(offsetY + piece.GetRow()*squareSize + squareSize/2)
	radius := float64(squareSize/2 - 5)

	if piece.GetIsFaceUp() {
		// 正面：绘制棋子
		pieceColor := piece.GetPieceColor()
		pieceName := piece.GetChineseName()

		// 使用Game的着色器画圆方法
		if r.game != nil {
			r.game.DrawCircle(screen, centerX, centerY, radius, pieceColor)
		} else {
			// 备用方案：使用原有的drawCircle函数
			drawCircle(screen, centerX, centerY, radius, pieceColor)
		}

		// 绘制棋子文字
		r.drawText(screen, pieceName, int(centerX)-9, int(centerY)+5, ColorWhite, 30)
	} else {
		// 背面：浅黄色圆形带边框
		backColor := piece.GetBackColor()
		// 如果棋子对象没有提供背面颜色，则使用默认的浅黄色
		if backColor == (color.RGBA{}) {
			backColor = ColorLightYellow
		}

		// 使用Game的着色器画圆方法绘制带边框的圆
		if r.game != nil {
			r.game.DrawBorder(screen, centerX, centerY, radius, 2, backColor, ColorGrayDark)
			//r.game.DrawCircle(screen, centerX, centerY, radius, backColor)
		} else {
			// 备用方案：使用原有的drawCircle函数
			drawCircle(screen, centerX, centerY, radius, backColor)
			// 绘制边框
			//drawCircleOutline(screen, centerX, centerY, radius, ColorGrayDark)
		}
	}
}

// DrawHighlight 绘制高亮
func (r *Renderer) DrawHighlight(screen *ebiten.Image, selectedPiece interface {
	GetRow() int
	GetCol() int
}, possibleMoves [][2]int, offsetX, offsetY, squareSize int) {
	// 高亮选中的棋子
	if selectedPiece != nil {
		x := offsetX + selectedPiece.GetCol()*squareSize + 1
		y := offsetY + selectedPiece.GetRow()*squareSize + 1
		drawRect(screen, x, y, squareSize-2, squareSize-2, ColorGreenHighlight)
	}

	// 高亮可能的移动位置
	for _, move := range possibleMoves {
		x := offsetX + move[1]*squareSize + 1
		y := offsetY + move[0]*squareSize + 1
		drawRect(screen, x, y, squareSize-2, squareSize-2, ColorYellowHighlight)
	}
}

// DrawAIMoveHighlight 绘制AI移动高亮
func (r *Renderer) DrawAIMoveHighlight(screen *ebiten.Image, highlight interface {
	GetSource() [2]int
	GetTarget() [2]int
}, offsetX, offsetY, squareSize int) {
	if highlight == nil {
		return
	}

	// 高亮源格（灰色）
	source := highlight.GetSource()
	sourceX := offsetX + source[1]*squareSize + 1
	sourceY := offsetY + source[0]*squareSize + 1
	drawRect(screen, sourceX, sourceY, squareSize-1, squareSize-1, ColorAISourceHighlight)

	// 高亮目标格（稍浅的灰色）
	target := highlight.GetTarget()
	targetX := offsetX + target[1]*squareSize + 1
	targetY := offsetY + target[0]*squareSize + 1
	drawRect(screen, targetX, targetY, squareSize-1, squareSize-1, ColorAITargetHighlight)
}

// DrawCapturedPieces 绘制被吃棋子（严格按照Python版本的逻辑）
func (r *Renderer) DrawCapturedPieces(screen *ebiten.Image, capturedPieces map[string][]interface{}, offsetX, offsetY, squareSize, screenWidth int) {
	// 计算被吃棋子区域位置（在棋盘右侧）
	capturedAreaX := offsetX + 8*squareSize + 10 // 8列
	capturedPieceSize := int(float64(squareSize) * 0.5)

	// 获取游戏状态以确定玩家和AI的颜色
	if r.game != nil && r.game.state != nil {
		playerColor := r.game.state.PlayerColor["player1"]
		aiColor := r.game.state.PlayerColor["ai"]

		if playerColor != "" && aiColor != "" {
			// 绘制红方被吃的棋子
			redCaptured := capturedPieces["red"]
			// 确定谁吃了红方棋子
			var redLabel string
			var redLabelColor color.RGBA
			if aiColor == "black" { // AI是黑方，吃了红方棋子
				redLabel = "AI吃"
				redLabelColor = ColorBlack
			} else { // 玩家是黑方，吃了红方棋子
				redLabel = "玩家吃"
				redLabelColor = ColorBlack
			}
			r.drawCapturedSide(screen, redCaptured, capturedAreaX, offsetY, redLabel, redLabelColor, capturedPieceSize)

			// 绘制黑方被吃的棋子
			blackCaptured := capturedPieces["black"]
			// 确定谁吃了黑方棋子
			var blackLabel string
			var blackLabelColor color.RGBA
			if aiColor == "red" { // AI是红方，吃了黑方棋子
				blackLabel = "AI吃"
				blackLabelColor = ColorRed
			} else { // 玩家是红方，吃了黑方棋子
				blackLabel = "玩家吃"
				blackLabelColor = ColorRed
			}
			r.drawCapturedSide(screen, blackCaptured, capturedAreaX+80, offsetY, blackLabel, blackLabelColor, capturedPieceSize)
		} else {
			// 游戏未开始，显示默认标签
			redCaptured := capturedPieces["red"]
			r.drawCapturedSide(screen, redCaptured, capturedAreaX, offsetY, "黑方吃", ColorBlack, capturedPieceSize)

			blackCaptured := capturedPieces["black"]
			r.drawCapturedSide(screen, blackCaptured, capturedAreaX+80, offsetY, "红方吃", ColorRed, capturedPieceSize)
		}
	} else {
		// 游戏未开始，显示默认标签
		redCaptured := capturedPieces["red"]
		r.drawCapturedSide(screen, redCaptured, capturedAreaX, offsetY, "黑方吃", ColorBlack, capturedPieceSize)

		blackCaptured := capturedPieces["black"]
		r.drawCapturedSide(screen, blackCaptured, capturedAreaX+80, offsetY, "红方吃", ColorRed, capturedPieceSize)
	}
}

// drawCapturedSide 绘制一方的被吃棋子，标签在顶部横写，显示数量（严格按照Python版本的逻辑）
func (r *Renderer) drawCapturedSide(screen *ebiten.Image, pieces []interface{}, startX, startY int, label string, labelColor color.RGBA, pieceSize int) {
	// 在标签文本后添加数量
	countText := label + "(" + itoa(len(pieces)) + ")"
	r.drawText(screen, countText, startX+5, startY-15, labelColor, FontSizeSmall)

	// 棋子起始位置（在标签下方）
	pieceStartX := startX
	pieceStartY := startY

	// 绘制棋子（2列8行）
	for i, piece := range pieces {
		if i >= 16 { // 最多显示16个
			// 显示省略号
			r.drawText(screen, "...", pieceStartX+pieceSize, pieceStartY+8*pieceSize, labelColor, FontSizeSmall)
			break
		}

		// 计算行列位置
		row := i / 2
		col := i % 2

		// 计算棋子位置
		x := pieceStartX + col*(pieceSize+2)
		y := pieceStartY + row*(pieceSize+2)

		// 绘制被吃的棋子
		centerX := float64(x + pieceSize/2)
		centerY := float64(y + pieceSize/2)
		radius := float64(pieceSize/2 - 1)

		if p, ok := piece.(interface {
			GetPieceColor() color.RGBA
			GetChineseName() string
		}); ok {
			pieceColor := p.GetPieceColor()
			// 使用Game的着色器画圆方法
			if r.game != nil {
				r.game.DrawCircle(screen, centerX, centerY, radius, pieceColor)
			} else {
				// 备用方案：使用原有的drawCircle函数
				drawCircle(screen, centerX, centerY, radius, pieceColor)
			}
			r.drawText(screen, p.GetChineseName(), int(centerX)-4, int(centerY)+2, ColorWhite, 18)
		}
	}
}

// DrawInfo 绘制信息区域
func (r *Renderer) DrawInfo(screen *ebiten.Image, state interface {
	GetPlayerColor(player string) string
	IsPlayerTurn() bool
	IsAITurn() bool
	GetTurnText() string
	GetTurnColor() string
}, infoAreaY, screenWidth int) {
	infoHeight := 40

	// 区域1：靠左的小字体状态信息（玩家/AI色块）
	// 只有当玩家和AI的颜色都已经确定时才显示色块
	player1Color := state.GetPlayerColor("player1")
	aiColor := state.GetPlayerColor("ai")
	if player1Color != "" && aiColor != "" {
		// 玩家信息
		playerText := "玩家"
		r.drawText(screen, playerText, 20, infoAreaY+infoHeight/2, ColorBlack, FontSizeMedium)

		// 玩家色块
		playerBlockSize := 20
		playerBlockX := 20 + 40 // 文字宽度大约40
		playerBlockY := infoAreaY + (infoHeight-playerBlockSize)/2

		// 玩家色块边框
		if state.IsPlayerTurn() {
			drawRect(screen, playerBlockX, playerBlockY, playerBlockSize, playerBlockSize, ColorGold)
		} else {
			drawRect(screen, playerBlockX, playerBlockY, playerBlockSize, playerBlockSize, ColorGrayBorder)
		}

		// 玩家色块内部
		playerColor := ColorRed
		if player1Color == "black" {
			playerColor = ColorBlack
		}
		drawRect(screen, playerBlockX+2, playerBlockY+2, playerBlockSize-4, playerBlockSize-4, playerColor)

		// 分隔符
		r.drawText(screen, "|", playerBlockX+playerBlockSize+10, infoAreaY+infoHeight/2, ColorBlack, FontSizeMedium)

		// AI信息
		aiText := "AI"
		aiTextX := playerBlockX + playerBlockSize + 20
		r.drawText(screen, aiText, aiTextX, infoAreaY+infoHeight/2, ColorBlack, FontSizeMedium)

		// AI色块
		aiBlockX := aiTextX + 25 // 文字宽度大约25

		// AI色块边框
		if state.IsAITurn() {
			drawRect(screen, aiBlockX, playerBlockY, playerBlockSize, playerBlockSize, ColorGold)
		} else {
			drawRect(screen, aiBlockX, playerBlockY, playerBlockSize, playerBlockSize, ColorGrayBorder)
		}

		// AI色块内部
		aiBlockColor := ColorRed
		if aiColor == "black" {
			aiBlockColor = ColorBlack
		}
		drawRect(screen, aiBlockX+2, playerBlockY+2, playerBlockSize-4, playerBlockSize-4, aiBlockColor)
	}

	// 区域2：居中的大字体主要提示信息
	turnText := state.GetTurnText()
	if turnText != "" {
		turnColor := ColorBlack
		if state.GetTurnColor() == "red" {
			turnColor = ColorRed
		}
		//玩家额外信息
		p_info := ""
		if r.game.state.PlayerColor["player1"] == r.game.state.Turn {
			p_info = r.game.player_info
		}
		r.drawText(screen, turnText+p_info, screenWidth/2, infoAreaY+infoHeight/2, turnColor, FontSizeLarge)
	} else {
		// 如果没有回合文本，显示默认提示
		if r.game != nil && r.game.state != nil && r.game.state.GameStarted && r.game.state.PlayerColor["player1"] == "" {
			// 游戏已开始但玩家颜色未确定，显示"玩家回合"
			r.drawText(screen, "玩家回合", screenWidth/2, infoAreaY+infoHeight/2, ColorBlack, FontSizeLarge)
		}
	}
}

// 辅助绘制函数

func drawRect(screen *ebiten.Image, x, y, width, height int, clr color.RGBA) {
	rect := ebiten.NewImage(width, height)
	rect.Fill(clr)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(x), float64(y))
	screen.DrawImage(rect, op)
}

func drawRectBorder(screen *ebiten.Image, x, y, width, height int, clr color.RGBA, borderWidth int) {
	// 绘制上边框
	drawRect(screen, x, y, width, borderWidth, clr)
	// 绘制下边框
	drawRect(screen, x, y+height-borderWidth, width, borderWidth, clr)
	// 绘制左边框
	drawRect(screen, x, y, borderWidth, height, clr)
	// 绘制右边框
	drawRect(screen, x+width-borderWidth, y, borderWidth, height, clr)
}

func drawLine(screen *ebiten.Image, x1, y1, x2, y2 int, clr color.RGBA, width int) {
	// 简化实现：对于水平或垂直线，直接绘制矩形
	if x1 == x2 {
		// 垂直线
		drawRect(screen, x1-width/2, y1, width, y2-y1, clr)
	} else if y1 == y2 {
		// 水平线
		drawRect(screen, x1, y1-width/2, x2-x1, width, clr)
	} else {
		// 斜线（棋盘不需要）
		// 简化实现：绘制一个矩形作为线
		dx := x2 - x1
		dy := y2 - y1
		length := int(math.Sqrt(float64(dx*dx + dy*dy)))

		if length == 0 {
			return
		}

		// 创建线图像
		line := ebiten.NewImage(length, width)
		line.Fill(clr)

		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(x1), float64(y1))

		// 旋转到正确角度
		angle := math.Atan2(float64(dy), float64(dx))
		op.GeoM.Rotate(angle)

		screen.DrawImage(line, op)
	}
}

func drawCircle(screen *ebiten.Image, centerX, centerY, radius float64, clr color.RGBA) {
	// 注意：这个函数现在是一个独立的辅助函数，无法直接访问Game实例
	// 我们需要修改调用这个函数的地方，改为使用Game的DrawCircle方法
	// 暂时保持原有实现，后续需要修改调用方
	diameter := int(radius * 2)
	circle := ebiten.NewImage(diameter, diameter)

	// 绘制带抗锯齿的圆形
	radiusSq := radius * radius
	for y := 0; y < diameter; y++ {
		for x := 0; x < diameter; x++ {
			dx := float64(x) - radius
			dy := float64(y) - radius
			distanceSq := dx*dx + dy*dy

			if distanceSq <= radiusSq {
				// 完全在圆内
				circle.Set(x, y, clr)
			} else if distanceSq <= radiusSq+1.0 {
				// 边缘像素，添加抗锯齿
				alpha := 1.0 - (distanceSq - radiusSq)
				if alpha > 0 {
					// 混合颜色
					r := uint8(float64(clr.R) * alpha)
					g := uint8(float64(clr.G) * alpha)
					b := uint8(float64(clr.B) * alpha)
					a := uint8(float64(clr.A) * alpha)
					circle.Set(x, y, color.RGBA{r, g, b, a})
				}
			}
		}
	}

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(centerX-radius, centerY-radius)
	screen.DrawImage(circle, op)
}

func drawCircleOutline(screen *ebiten.Image, centerX, centerY, radius float64, clr color.RGBA) {
	// 简化实现：绘制圆形边框
	// 注意：这个函数用于绘制棋子背面的边框
	// 由于Game的DrawCircle方法只绘制实心圆，我们保持原有实现
	diameter := int(radius * 2)
	circle := ebiten.NewImage(diameter, diameter)

	// 绘制圆形边框
	borderWidth := 2.0
	for y := 0; y < diameter; y++ {
		for x := 0; x < diameter; x++ {
			dx := float64(x) - radius
			dy := float64(y) - radius
			distance := math.Sqrt(dx*dx + dy*dy)
			if distance >= radius-borderWidth && distance <= radius {
				circle.Set(x, y, clr)
			}
		}
	}

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(centerX-radius, centerY-radius)
	screen.DrawImage(circle, op)
}
func (r *Renderer) drawText(dst *ebiten.Image, msg string, x, y int, c color.RGBA, size float64) {
	face := r.getFace(size)
	if face == nil {
		return
	}
	// 调整位置，使文本居中
	textX := x - 5 // 粗略居中调整
	textY := y + 5 // 粗略居中调整
	text.Draw(dst, msg, face, textX, textY, c)
}

func (r *Renderer) DrawText(dst *ebiten.Image, msg string, x, y int, c color.RGBA, size float64) {
	r.drawText(dst, msg, x, y, c, size)
}

// itoa 将整数转换为字符串的辅助函数
func itoa(n int) string {
	if n == 0 {
		return "0"
	}

	var buf [20]byte
	i := len(buf) - 1
	for n > 0 {
		buf[i] = byte('0' + n%10)
		n /= 10
		i--
	}
	return string(buf[i+1:])
}

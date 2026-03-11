package game

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/png"
	"log"
	"math/rand"
	"time"

	ai "darkchess/ai_v6"
	sh "darkchess/shared"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	//"github.com/hajimehoshi/ebiten/v2/text"
	//"golang.org/x/image/font/basicfont"
)

// Game 表示游戏主逻辑
type Game struct {
	board             *Board
	state             *GameState
	renderer          *Renderer
	menu              *Menu
	buttons           []interface{}
	needsRedraw       bool
	shouldQuit        bool // 标记是否应该退出游戏
	circle            *Circle
	SCREEN_WIDTH      int
	SCREEN_HEIGHT     int
	aiDelayFrames     int
	targetpos_pre     [2]int   // 上一次目标地的位置
	targetpos_sets    [][2]int // 目标位置集合
	player_info       string
	ai_targetpos_pre  [2]int   // 上一次ai目标地的位置
	ai_targetpos_sets [][2]int // ai目标位置集合
}

// 内嵌ebiten窗口图标文件
//
//go:embed ..\font\chess.png
var iconData []byte

func Main() {
	// 创建 reader
	reader := bytes.NewReader(iconData)
	img, err := png.Decode(reader)
	if err != nil {
		log.Printf("无法解析图标文件: %v", err)
		return
	}

	// 3. 设置窗口图标
	ebiten.SetWindowIcon([]image.Image{img})

	// 设置窗口属性
	ebiten.SetWindowSize(SCREEN_WIDTH, SCREEN_HEIGHT)
	ebiten.SetWindowTitle(WindowTitle)
	ebiten.SetRunnableOnUnfocused(true)
	//ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetScreenClearedEveryFrame(false) // 关键：保留上一帧，配合惰性刷新
	ebiten.SetTPS(FPS)

	// 创建游戏实例
	g := NewGame(SCREEN_WIDTH, SCREEN_HEIGHT)

	// 运行游戏
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}

}

// NewGame 创建新游戏
func NewGame(SCREEN_WIDTH, SCREEN_HEIGHT int) *Game {
	// 编译着色器
	circle, err := NewCircle()
	if err != nil {
		return nil
	}

	g := &Game{
		board:             NewBoard(),
		state:             NewGameState(),
		buttons:           []interface{}{},
		needsRedraw:       true,
		shouldQuit:        false,
		circle:            circle,
		SCREEN_WIDTH:      SCREEN_WIDTH,
		SCREEN_HEIGHT:     SCREEN_HEIGHT,
		targetpos_pre:     [2]int{-1, -1},
		targetpos_sets:    [][2]int{},
		player_info:       "",
		ai_targetpos_pre:  [2]int{-1, -1},
		ai_targetpos_sets: [][2]int{},
	}

	// 创建渲染器，传递Game实例
	g.renderer = NewRenderer(g)

	// 创建菜单系统
	g.menu = NewMenu(g)
	g.setupButtons()
	// 注意：这里不设置棋盘，等待用户点击"新游戏"按钮
	// g.board.SetupRandom()
	return g
}

// setupButtons 设置按钮
func (g *Game) setupButtons() {
	// 不再使用按钮，保持空数组
	g.buttons = []interface{}{}
}

// 统计二维坐标点出现的次数
func (g *Game) countPointOccurrences(points [][2]int, target [2]int) int {
	count := 0
	for _, point := range points {
		if point == target {
			count++
		}
	}
	return count
}

// === Game封装的画圆方法，供外部调用 ===
// DrawCircle 实心圆
func (g *Game) DrawCircle(screen *ebiten.Image, x, y, r float64, clr color.Color) {
	g.circle.Draw(screen, x, y, r, clr)
}

// DrawBorder 边框圆
func (g *Game) DrawBorder(screen *ebiten.Image, x, y, r, borderWidth float64,
	fillClr, borderClr color.Color) {
	g.circle.DrawBorder(screen, x, y, r, borderWidth, fillClr, borderClr)
}

// Update 更新游戏逻辑（优化版本）
func (g *Game) Update() error {
	// 检查是否应该退出游戏
	if g.shouldQuit {
		return ebiten.Termination
	}

	// 检测输入事件
	click := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	keyPress := inpututil.IsKeyJustPressed(ebiten.KeyR)

	// 2. 处理逻辑 (如果有输入)
	if click {
		x, y := ebiten.CursorPosition()
		g.handleMouseClick(x, y)
		g.needsRedraw = true // 标记需要重绘棋盘
		g.aiDelayFrames = 2
		return nil
	}

	if g.aiDelayFrames > 0 {
		g.aiDelayFrames--
		return nil
	}

	if keyPress {
		g.resetGameAction()
		g.needsRedraw = true
	}

	// 处理键盘快捷键
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}
	if ebiten.IsKeyPressed(ebiten.KeyControl) && inpututil.IsKeyJustPressed(ebiten.KeyS) {
		g.saveCurrentGame()
	}

	// 使用AI决策器决定行动
	g.aiMove()

	return nil
}

// Draw 绘制游戏（优化版本）
func (g *Game) Draw(screen *ebiten.Image) {
	if !g.needsRedraw {
		return
	}
	g.renderBoardToScreen(screen)
	g.needsRedraw = false // 重置标志
}

// renderBoardToScreen 渲染棋盘到屏幕
func (g *Game) renderBoardToScreen(screen *ebiten.Image) {

	// 清空背景
	screen.Fill(ColorGrayVeryLight) // 浅灰色背景

	// 绘制棋盘
	g.renderer.DrawBoard(screen, BOARD_OFFSET_X, BOARD_OFFSET_Y, SQUARE_SIZE, ROWS, COLS, YOffset, XOffset)

	// 绘制高亮
	if g.board.SelectedPiece != nil {
		g.renderer.DrawHighlight(screen, g.board.SelectedPiece, g.board.PossibleMoves, BOARD_OFFSET_X, BOARD_OFFSET_Y, SQUARE_SIZE)
	}

	// 绘制AI移动高亮
	if g.board.AIMoveHighlight != nil {
		g.renderer.DrawAIMoveHighlight(screen, g.board.AIMoveHighlight, BOARD_OFFSET_X, BOARD_OFFSET_Y, SQUARE_SIZE)
	}

	// 绘制棋子（如果游戏已开始且有棋子）
	if g.state.GameStarted && len(g.board.AllPieces) > 0 {
		pieces := make([]interface{}, len(g.board.AllPieces))
		for i, piece := range g.board.AllPieces {
			pieces[i] = piece
		}
		g.renderer.DrawPieces(screen, pieces, BOARD_OFFSET_X, BOARD_OFFSET_Y, SQUARE_SIZE)
	}

	// 绘制被吃棋子（在棋盘右侧）
	if g.state.GameStarted && g.state.CurrentShowCaptured {
		capturedPieces := make(map[string][]interface{})
		for color, pieces := range g.board.CapturedPieces {
			capturedPieces[color] = make([]interface{}, len(pieces))
			for i, piece := range pieces {
				capturedPieces[color][i] = piece
			}
		}
		// 被吃棋子显示在棋盘右侧
		g.renderer.DrawCapturedPieces(screen, capturedPieces, BOARD_OFFSET_X, BOARD_OFFSET_Y, SQUARE_SIZE, g.SCREEN_WIDTH)
	}

	// 绘制信息（在棋盘下方）
	infoAreaY := BOARD_OFFSET_Y + ROWS*SQUARE_SIZE + 10
	g.renderer.DrawInfo(screen, g.state, infoAreaY, g.SCREEN_WIDTH)

	// 绘制菜单
	g.menu.Draw(screen)

}

// Layout 设置布局
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return g.SCREEN_WIDTH, g.SCREEN_HEIGHT
}

// handleMouseClick 处理鼠标点击
func (g *Game) handleMouseClick(x, y int) {
	// 首先检查是否点击了菜单
	if g.menu.HandleClick(x, y) {
		return
	}

	// 检查是否点击按钮
	// for _, button := range g.buttons {
	// 	if button.IsClicked(x, y) {
	// 		if button.Action == "restart" {
	// 			g.resetGameAction()
	// 		}
	// 		return
	// 	}
	// }

	// 游戏结束时不能操作棋子
	if g.state.GameState == StateGameOver {
		return
	}

	// 游戏未开始时不能操作棋子
	if !g.state.GameStarted {
		return
	}

	// AI思考时不能操作
	if g.state.VsAI && g.state.IsAITurn() && g.state.AIThinking {
		return
	}

	// 检查是否点击棋盘区域
	if !(BOARD_OFFSET_X <= x && x < BOARD_OFFSET_X+COLS*SQUARE_SIZE &&
		BOARD_OFFSET_Y <= y && y < BOARD_OFFSET_Y+ROWS*SQUARE_SIZE) {
		g.board.SelectedPiece = nil
		g.board.PossibleMoves = [][2]int{}
		g.needsRedraw = true
		return
	}

	// 计算棋盘坐标
	col := (x - BOARD_OFFSET_X) / SQUARE_SIZE
	row := (y - BOARD_OFFSET_Y) / SQUARE_SIZE

	if !(0 <= row && row < ROWS && 0 <= col && col < COLS) {
		g.board.SelectedPiece = nil
		g.board.PossibleMoves = [][2]int{}
		g.needsRedraw = true
		return
	}

	clickedPiece := g.board.GetPiece(row, col)

	if g.board.SelectedPiece != nil {
		// 检查是否点击了可移动位置
		for _, move := range g.board.PossibleMoves {
			if move[0] == row && move[1] == col {
				targetPiece := clickedPiece
				if targetPiece != nil {
					g.board.CapturePiece(g.board.SelectedPiece, targetPiece)
					g.targetpos_sets = nil
				}
				// 判断是否走死棋
				if [2]int{g.board.SelectedPiece.Row, g.board.SelectedPiece.Col} == g.targetpos_pre {
					g.targetpos_sets = append(g.targetpos_sets, [2]int{row, col})
				} else {
					g.targetpos_sets = nil
				}
				//println(len(g.targetpos_sets), g.targetpos_pre[0], g.targetpos_pre[1])
				if !g.IsPositionUnderAttack(g.board.SelectedPiece.Row, g.board.SelectedPiece.Col) &&
					g.countPointOccurrences(g.targetpos_sets, [2]int{row, col}) > 3 {
					g.player_info = "-禁止走死棋"
					g.needsRedraw = true
					return
				}
				g.targetpos_pre = [2]int{row, col}
				g.player_info = ""
				g.board.MovePiece(g.board.SelectedPiece, row, col)
				g.needsRedraw = true
				g.board.SelectedPiece = nil
				g.board.PossibleMoves = [][2]int{}
				g.board.ClearAIMoveHighlight()
				g.state.SwitchTurn()
				g.state.CheckGameOver(g.board)
				return
			}
		}

		// 点击其他位置，取消选择
		g.board.SelectedPiece = nil
		g.board.PossibleMoves = [][2]int{}
		g.needsRedraw = true
		g.handleMouseClick(x, y) // 重新处理点击
		return
	}

	// 没有选中棋子，处理点击（严格按照Python版本的逻辑）
	if clickedPiece != nil {
		if !clickedPiece.IsFaceUp {
			g.targetpos_sets = nil
			// 翻牌逻辑
			if g.state.Turn == "" {
				// 第一次翻牌（严格按照Python版本的逻辑）
				clickedPiece.IsFaceUp = true
				firstColor := clickedPiece.Color
				g.state.PlayerColor["player1"] = firstColor
				opponentColor := "black"
				if firstColor == "black" {
					opponentColor = "red"
				}
				if g.state.VsAI {
					g.state.PlayerColor["ai"] = opponentColor
				}
				g.state.Turn = opponentColor
				g.needsRedraw = true
				g.board.ClearAIMoveHighlight()
				g.state.AIDebug("First flip: Player 1 is " + g.state.PlayerColor["player1"] + ". Next turn: " + g.state.Turn)
				if g.state.CheckGameOver(g.board) {
					g.state.AIDebug("Game Over detected immediately after first flip.")
				}
			} else if clickedPiece.Color == g.state.Turn {
				// 棋子颜色与当前回合匹配，正常翻牌
				clickedPiece.IsFaceUp = true
				g.needsRedraw = true
				g.board.ClearAIMoveHighlight()
				g.state.SwitchTurn()
				if g.state.CheckGameOver(g.board) {
					g.state.AIDebug("Game Over detected after flip by " + g.state.Winner + ".")
				}
			} else if g.state.Turn != "" {
				// 暗棋规则：可以翻任何未翻开的棋子
				clickedPiece.IsFaceUp = true
				g.needsRedraw = true
				g.board.ClearAIMoveHighlight()
				g.state.SwitchTurn()
				if g.state.CheckGameOver(g.board) {
					g.state.AIDebug("Game Over detected after flip by " + g.state.Winner + ".")
				}
			}
		} else {
			// 选择已翻开的棋子
			if g.state.Turn != "" && clickedPiece.Color == g.state.Turn {
				g.board.SelectedPiece = clickedPiece
				g.board.PossibleMoves = g.board.GetValidMoves(clickedPiece)
				g.needsRedraw = true
				g.board.ClearAIMoveHighlight()
			}
		}
	}
}

// resetGameAction 重置游戏动作
func (g *Game) resetGameAction() {
	g.restartGame()
}

// restartGame 重新开始游戏（应用当前菜单设置）
func (g *Game) restartGame() {
	// 应用当前菜单设置到游戏
	g.state.ApplyCurrentOptions()

	// 重置游戏状态
	g.state.Reset()
	g.state.GameStarted = true // 设置游戏已开始标志

	// 明棋模式特殊逻辑
	if g.state.CurrentOpenChessMode {
		g.state.AIDebug("明棋模式：左方16子为玩家明棋，右方16子为AI明棋")

		// 使用明棋模式设置棋盘
		g.board.SetupRandomWithOpenChess()
		g.setupButtons()
		// 重置高亮格子
		g.board.SelectedPiece = nil
		g.board.PossibleMoves = [][2]int{}
		g.board.ClearAIMoveHighlight()

		// 1. 随机确定玩家颜色
		rand.Seed(time.Now().UnixNano())
		playerColor := "red"
		if rand.Intn(2) == 1 {
			playerColor = "black"
		}
		aiColor := "black"
		if playerColor == "black" {
			aiColor = "red"
		}

		g.state.PlayerColor["player1"] = playerColor
		g.state.PlayerColor["ai"] = aiColor
		g.state.AIDebug("明棋模式：玩家为" + playerColor + "方，AI为" + aiColor + "方")

		// 2. 随机确定先手方
		firstPlayer := "player1"
		if rand.Intn(2) == 1 {
			firstPlayer = "ai"
		}
		if firstPlayer == "ai" {
			g.state.Turn = aiColor
			g.state.AIDebug("明棋模式：AI先手")
		} else {
			g.state.Turn = playerColor
			g.state.AIDebug("明棋模式：玩家先手")
		}

		// 3. 设置棋盘：左方16子为玩家明棋，右方16子为AI明棋
		// 将所有棋子设置为翻开状态，并根据位置分配颜色
		for _, piece := range g.board.AllPieces {
			piece.IsFaceUp = true
			// 根据列位置分配颜色：左半部分（列0-3）为玩家，右半部分（列4-7）为AI
			if piece.Col < 4 { // 左半部分
				piece.Color = playerColor
			} else { // 右半部分
				piece.Color = aiColor
			}
		}

		g.state.AIDebug("明棋模式：左方16子为玩家" + playerColor + "方明棋，右方16子为AI" + aiColor + "方明棋")
		g.state.AIDebug("明棋模式设置完成，进入正常游戏逻辑")
		g.needsRedraw = true // 设置重画标志
		return               // 明棋模式不需要执行后续的防守模式或正常模式逻辑
	}

	// 设置棋盘，启用调试模式（只在按新游戏按钮时检查调试文档）
	// 如果BoardDebug=true且存在调试文档，则加载文档；否则生成新棋盘
	loadedFromFile := false
	if BoardDebug {
		// 尝试从文件读取棋盘配置
		if g.loadBoardFromFile() {
			g.setupButtons()
			// 重置高亮格子
			g.board.SelectedPiece = nil
			g.board.PossibleMoves = [][2]int{}
			g.board.ClearAIMoveHighlight()
			g.state.AIDebug("从调试文件加载棋盘配置")
			loadedFromFile = true
		} else {
			// 如果文件不存在，继续正常生成棋盘
			g.board.SetupRandom()
			g.setupButtons()
			// 重置高亮格子
			g.board.SelectedPiece = nil
			g.board.PossibleMoves = [][2]int{}
			g.board.ClearAIMoveHighlight()
			g.state.AIDebug("调试文件不存在，生成新棋盘")
		}
	} else {
		// 正常生成棋盘
		g.board.SetupRandom()
		g.setupButtons()
		// 重置高亮格子
		g.board.SelectedPiece = nil
		g.board.PossibleMoves = [][2]int{}
		g.board.ClearAIMoveHighlight()
	}

	// 如果从文件加载，则使用保存的回合状态，不执行后续的回合分配逻辑
	if loadedFromFile {
		g.needsRedraw = true // 设置重画标志
		return
	}

	// 防守模式特殊逻辑
	if g.state.CurrentDefenseMode {
		g.state.AIDebug("防守模式：自动翻开特定棋子")

		// 1. 自动翻开左下角D1棋子作为玩家方
		// D1位置：行索引3（D），列索引0（1）
		d1Piece := g.board.GetPiece(3, 0)
		if d1Piece != nil {
			d1Piece.IsFaceUp = true
			playerColor := d1Piece.Color
			aiColor := "black"
			if playerColor == "black" {
				aiColor = "red"
			}

			g.state.PlayerColor["player1"] = playerColor
			g.state.PlayerColor["ai"] = aiColor
			g.state.AIDebug("防守模式：翻开D1位置棋子，玩家为" + playerColor + "方")
		} else {
			g.state.AIDebug("错误：D1位置没有棋子！")
			// 如果没有棋子，使用默认逻辑
			playerColor := "red"
			aiColor := "black"
			g.state.PlayerColor["player1"] = playerColor
			g.state.PlayerColor["ai"] = aiColor
		}

		// 2. 随机翻开一子（除B1,C1,D1,C2,D2,D3）
		// 禁止翻开的坐标：B1(1,0), C1(2,0), D1(3,0), C2(2,1), D2(3,1), D3(3,2)
		forbiddenPositions := [][2]int{{1, 0}, {2, 0}, {3, 0}, {2, 1}, {3, 1}, {3, 2}}

		// 获取所有未翻开且不在禁止位置的棋子
		availablePieces := []*sh.Piece{}
		for _, piece := range g.board.AllPieces {
			if !piece.IsFaceUp {
				isForbidden := false
				for _, pos := range forbiddenPositions {
					if piece.Row == pos[0] && piece.Col == pos[1] {
						isForbidden = true
						break
					}
				}
				if !isForbidden {
					availablePieces = append(availablePieces, piece)
				}
			}
		}

		if len(availablePieces) > 0 {
			// 随机翻开一个棋子
			rand.Seed(time.Now().UnixNano())
			pieceToFlip := availablePieces[rand.Intn(len(availablePieces))]
			pieceToFlip.IsFaceUp = true
			g.state.AIDebug("防守模式：随机翻开(" + YOffset[pieceToFlip.Row] + "," + XOffset[pieceToFlip.Col] + ")位置棋子")
		} else {
			g.state.AIDebug("警告：没有可翻开的棋子（除禁止位置外）")
		}

		// 3. 切换到玩家回合，正式开始游戏
		g.state.Turn = g.state.PlayerColor["player1"]
		g.state.AIDebug("防守模式：切换到玩家回合，玩家为" + g.state.PlayerColor["player1"] + "方")

	} else {
		// 正常模式逻辑
		// 随机决定谁先手：0-玩家先，1-AI先
		rand.Seed(time.Now().UnixNano())
		firstPlayer := rand.Intn(2) // 50%概率
		if firstPlayer == 1 {
			g.state.AIDebug("随机先手结果: AI先手")
		} else {
			g.state.AIDebug("随机先手结果: 玩家先手")
		}

		if firstPlayer == 1 { // AI先手
			g.state.AIDebug("AI先手，正在翻第一张牌...")
			// 游戏刚开始，所有棋子都未翻开，随机选择一个棋子
			pieceToFlip := g.board.AllPieces[rand.Intn(len(g.board.AllPieces))]
			pieceToFlip.IsFaceUp = true

			// 设置AI颜色为翻到的棋子颜色
			aiColor := pieceToFlip.Color
			playerColor := "black"
			if aiColor == "black" {
				playerColor = "red"
			}

			g.state.PlayerColor["ai"] = aiColor
			g.state.PlayerColor["player1"] = playerColor

			// 设置回合为玩家（因为AI已经翻完牌了）
			g.state.Turn = playerColor
		} else { // 玩家先手
			g.state.AIDebug("玩家先手")
			// 严格按照Python版本：不设置任何颜色或回合
			// 玩家需要点击棋子翻第一张牌来确定颜色
		}
	}

	g.needsRedraw = true // 设置重画标志
}

// quitGame 退出游戏
func (g *Game) quitGame() {
	g.shouldQuit = true // 设置退出标志
}

// showHelpDialog 显示帮助对话框
func (g *Game) showHelpDialog() {
	println("显示游戏规则帮助")
	g.menu.SetActiveMenu("")
	g.needsRedraw = true
}

// showAboutDialog 显示关于对话框
func (g *Game) showAboutDialog() {
	println("显示关于游戏")
	g.menu.SetActiveMenu("")
	g.needsRedraw = true
}

// aiMove AI移动（参考Python版本的ai_move方法）
func (g *Game) aiMove() {
	if g.state.GameState != StatePlaying || !g.state.IsAITurn() || g.state.AIThinking {
		return
	}

	g.state.AIThinking = true
	g.needsRedraw = true // 更新显示AI思考状态

	if g.state.AIDelay > 0 {
		time.Sleep(time.Duration(g.state.AIDelay) * time.Millisecond)
	}

	// 使用AI决策器决定行动
	aiColor := g.state.PlayerColor["ai"]

	// 创建副本，删除未翻开棋子的颜色和名称信息（参考Python版本）
	filteredPieces := []*sh.Piece{}
	filteredBoard := [ROWS][COLS]*sh.Piece{}

	for _, piece := range g.board.AllPieces {
		if piece.IsFaceUp {
			// 已翻开的棋子保留完整信息
			filteredPieces = append(filteredPieces, piece)
			filteredBoard[piece.Row][piece.Col] = piece
		} else {
			// 未翻开的棋子创建副本，删除颜色和类型信息
			hiddenPiece := sh.NewPiece("unknown", sh.PieceUnknown, piece.Row, piece.Col)
			hiddenPiece.IsFaceUp = false
			filteredPieces = append(filteredPieces, hiddenPiece)
			filteredBoard[piece.Row][piece.Col] = hiddenPiece
		}
	}

	decision := ai.GetAIDecision().DecideAction(
		aiColor,
		filteredPieces,
		filteredBoard,
		g.board.CapturedPieces,
		g.board.GetValidMoves,
		g.board.CanCapture,
		g.state.CurrentDifficulty,
	)

	// AI接口返回完整的决策信息
	actionType := decision.ActionType
	piece := decision.Piece   // AI应该返回棋子对象
	target := decision.Target // 目标位置或坐标
	sourceSquare := decision.SourceSquare
	targetSquare := decision.TargetSquare

	// 调试信息 - 添加坐标转换
	sourceDisplay := "None"
	if sourceSquare[0] >= 0 && sourceSquare[1] >= 0 {
		sourceDisplay = "(" + YOffset[sourceSquare[0]] + "," + XOffset[sourceSquare[1]] + ")"
	}

	targetDisplay := "None"
	if targetSquare[0] >= 0 && targetSquare[1] >= 0 {
		targetDisplay = "(" + YOffset[targetSquare[0]] + "," + XOffset[targetSquare[1]] + ")"
	}

	g.state.AIDebug("AI决策: action_type=" + string(actionType) + ", piece=" + pieceString(piece) +
		", target=" + targetDisplay + ", source_square=" + sourceDisplay + ", target_square=" + targetDisplay)

	if actionType == sh.ActionNone {
		// AI决策器返回None，表示AI无可行行动，判玩家赢
		ai_win := false
		if g.state.CurrentDefenseMode {
			d1Piece := g.board.GetPiece(3, 0) // D1位置
			if d1Piece != nil && d1Piece.IsFaceUp && d1Piece.Color == g.state.PlayerColor["ai"] {
				ai_win = true
			}
		}

		if !ai_win {
			g.state.AIDebug("AI无可行行动，判玩家赢!")
			g.state.Winner = g.state.PlayerColor["player1"]
			g.state.GameOverReason = "玩家胜利"
		}
		g.needsRedraw = true
		g.state.AIThinking = false
		if !GameContinueAfterEnd { // 玩家胜利，游戏结束
			g.state.GameState = StateGameOver
		} else {
			g.state.SwitchTurn()
		}
		return
	}

	// 处理AI认输
	if actionType == sh.ActionSurrender {
		// AI认输，玩家获胜
		ai_win := false
		if g.state.CurrentDefenseMode {
			d1Piece := g.board.GetPiece(3, 0) // D1位置
			if d1Piece != nil && d1Piece.IsFaceUp && d1Piece.Color == g.state.PlayerColor["ai"] {
				ai_win = true
			}
		}

		if !ai_win {
			g.state.AIDebug("AI (" + g.state.PlayerColor["ai"] + ") 认输!")
			g.state.Winner = g.state.PlayerColor["player1"]
			g.state.GameOverReason = "AI认输 (AI surrendered)"
		}
		g.needsRedraw = true // 设置重画标志
		g.state.AIThinking = false

		if !GameContinueAfterEnd {
			g.state.GameState = StateGameOver
		} else {
			g.state.SwitchTurn()
		}
		return
	}

	// 使用校验函数检查AI决策合法性
	isValid, invalidReason := g.validateAIDecision(decision)
	if !isValid {
		g.state.AIDebug("AI返回非法决策: " + invalidReason)
		// AI返回非法移动，直接判负
		g.state.Winner = g.state.PlayerColor["player1"]
		g.state.GameState = StateGameOver
		g.state.GameOverReason = "AI犯规: " + invalidReason
		g.state.AIThinking = false
		g.needsRedraw = true
		return
	}

	// 转换目标坐标显示
	targetDisplay = "(" + YOffset[target[0]] + "," + XOffset[target[1]] + ")"
	g.state.AIDebug("AI执行: " + string(actionType) + " with " + pieceString(piece) + " -> " + targetDisplay)

	// --- Execute Action ---
	targetR, targetC := target[0], target[1]

	switch actionType {
	case sh.ActionCapture:
		defender := g.board.GetPiece(targetR, targetC)
		if defender != nil {
			g.state.AIDebug("AI吃子: " + piece.Color + " " + piece.PieceType +
				"(" + YOffset[piece.Row] + "," + XOffset[piece.Col] + ") 吃 " +
				defender.Color + " " + defender.PieceType +
				"(" + YOffset[defender.Row] + "," + XOffset[defender.Col] + ")")
			g.board.CapturePiece(piece, defender)
			g.board.MovePiece(piece, targetR, targetC)
			g.needsRedraw = true // 设置重画标志
		} else {
			g.state.AIDebug("AI错误: 吃子目标位置为空! target=" + targetDisplay)
			// 这里不应该发生，因为已经通过合法性校验
			g.board.MovePiece(piece, targetR, targetC) // Move anyway
			g.needsRedraw = true                       // 设置重画标志
		}

	case sh.ActionMove:
		g.state.AIDebug("AI移动: " + piece.Color + " " + piece.PieceType +
			"(" + YOffset[piece.Row] + "," + XOffset[piece.Col] + ") 移动到 (" +
			YOffset[targetR] + "," + XOffset[targetC] + ")")
		g.board.MovePiece(piece, targetR, targetC)
		g.needsRedraw = true // 设置重画标志

	case sh.ActionFlip:
		// target是坐标 (row, col)，需要获取棋子对象
		pieceToFlip := g.board.GetPiece(targetR, targetC)
		if pieceToFlip != nil && !pieceToFlip.IsFaceUp {
			g.state.AIDebug("AI翻牌: 翻开 (" + YOffset[targetR] + "," + XOffset[targetC] + ") 位置的棋子")
			pieceToFlip.IsFaceUp = true
			g.needsRedraw = true // 设置重画标志
		} else {
			g.state.AIDebug("AI错误: 翻牌位置无效或已翻开! target=" + targetDisplay + ", pieceToFlip=" + pieceString(pieceToFlip))
			// 这里不应该发生，因为已经通过合法性校验
		}
	}

	// Action finished
	g.state.AIThinking = false
	g.board.SelectedPiece = nil // Clear human selection state
	g.board.PossibleMoves = [][2]int{}

	// 高亮AI移动的格子
	if sourceSquare[0] >= 0 && sourceSquare[1] >= 0 && targetSquare[0] >= 0 && targetSquare[1] >= 0 {
		g.board.HighlightAIMove(sourceSquare, targetSquare)
	}

	if g.state.CheckGameOver(g.board) {
		g.state.AIDebug("Game Over detected after AI move by " + g.state.Winner + ".")
	}
	g.state.SwitchTurn() // change self.turn
}

// validateAIDecision 校验AI决策的合法性（参考Python版本的validate_ai_decision方法）
func (g *Game) validateAIDecision(decision *sh.AIDecisionResult) (bool, string) {
	actionType := decision.ActionType
	piece := decision.Piece
	target := decision.Target
	source := decision.SourceSquare

	// 检查是否有action_type
	if actionType == sh.ActionNone {
		g.state.AIDebug("AI错误: 没有action_type!")
		return false, "AI返回无效行动类型"
	}

	// 处理AI认输
	if actionType == sh.ActionSurrender {
		return true, "" // 认输是合法的
	}

	// 检查是否有棋子（对于非认输行动，翻牌动作除外）
	if actionType != sh.ActionFlip && piece == nil {
		g.state.AIDebug("AI错误: 非翻牌行动但没有棋子对象!")
		return false, "AI返回无效棋子对象"
	}

	// 检查目标位置
	targetR, targetC := target[0], target[1]
	if !(0 <= targetR && targetR < ROWS && 0 <= targetC && targetC < COLS) {
		g.state.AIDebug("AI错误: 目标位置不在棋盘内!")
		return false, "AI返回棋盘外目标位置"
	}

	if actionType == sh.ActionMove {
		// 判断是否走死棋
		if source == g.ai_targetpos_pre {
			g.ai_targetpos_sets = append(g.ai_targetpos_sets, target)
		} else {
			g.ai_targetpos_sets = nil
		}
		//println(len(g.targetpos_sets), g.targetpos_pre[0], g.targetpos_pre[1])
		if !g.IsPositionUnderAttack(source[0], source[1]) &&
			g.countPointOccurrences(g.ai_targetpos_sets, target) > 3 {
			g.state.AIDebug("AI错误:走死棋")
			return false, "AI选择走死棋"
		}

	}
	if actionType == sh.ActionMove || actionType == sh.ActionCapture {
		// 检查棋子是否存在且已翻开
		if piece == nil || !piece.IsFaceUp {
			g.state.AIDebug("AI错误: 棋子不存在或未翻开!")
			return false, "AI选择未翻开或不存在棋子"
		}

		// 检查棋子颜色是否匹配当前回合
		if piece.Color != g.state.PlayerColor["ai"] {
			g.state.AIDebug("AI错误: 棋子颜色不匹配!")
			return false, "AI选择对方棋子"
		}

		// 使用现有函数检查移动是否合法
		validMoves := g.board.GetValidMoves(piece)
		moveValid := false
		for _, move := range validMoves {
			if move[0] == targetR && move[1] == targetC {
				moveValid = true
				break
			}
		}

		if !moveValid {
			g.state.AIDebug("AI错误: 移动不合法!")
			return false, "AI返回非法移动"
		}
	} else if actionType == sh.ActionFlip {
		// 检查棋子是否存在且未翻开
		pieceToFlip := g.board.GetPiece(targetR, targetC)
		if pieceToFlip == nil || pieceToFlip.IsFaceUp {
			g.state.AIDebug("AI错误: 翻牌位置无效或已翻开!")
			return false, "AI选择无效翻牌位置"
		}
	}

	return true, "" // 所有检查通过，决策合法
}

// IsPositionUnderAttack 检查指定位置是否会被攻击（包括相邻棋子和炮）
func (g *Game) IsPositionUnderAttack(targetRow, targetCol int) bool {
	// 获取目标位置的棋子
	targetPiece := g.board.GetPiece(targetRow, targetCol)

	// 如果目标位置没有棋子或棋子未翻开，则不会被攻击
	if targetPiece == nil || !targetPiece.IsFaceUp {
		return false
	}

	targetColor := targetPiece.Color

	// 1. 检查相邻四格攻击
	directions := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} // 上下左右

	for _, dir := range directions {
		nr := targetRow + dir[0]
		nc := targetCol + dir[1]

		if nr >= 0 && nr < ROWS && nc >= 0 && nc < COLS {
			attacker := g.board.GetPiece(nr, nc)

			if attacker != nil && attacker.IsFaceUp && attacker.Color != targetColor {
				// 检查相邻棋子是否可以吃掉目标
				if g.board.CanCapture(attacker, targetPiece) {
					return true // 会被相邻棋子攻击
				}
			}
		}
	}

	// 2. 检查炮攻击（遍历所有敌方炮）
	for r := 0; r < ROWS; r++ {
		for c := 0; c < COLS; c++ {
			piece := g.board.GetPiece(r, c)

			// 检查是否是已翻开的敌方炮
			if piece != nil && piece.IsFaceUp &&
				piece.Color != targetColor && piece.Level == 2 {

				// 检查炮是否可以攻击目标位置
				// 炮只能攻击直线位置
				if r != targetRow && c != targetCol {
					continue
				}

				// 检查炮是否可以吃掉目标
				// 对于炮，需要检查是否可以隔子吃子
				if g.board.isValidCannonCapture(r, c, targetRow, targetCol, piece.Color) {
					return true // 会被炮攻击
				}
			}
		}
	}

	return false // 安全，不会被攻击
}

// pieceString 辅助函数，将棋子转换为字符串表示
func pieceString(piece *sh.Piece) string {
	if piece == nil {
		return "nil"
	}
	return piece.Color + " " + piece.PieceType + " (" + YOffset[piece.Row] + "," + XOffset[piece.Col] + ")"
}

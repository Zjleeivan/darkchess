package game

import (
	sh "darkchess/shared"
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// SaveData 保存数据的结构体
type SaveData struct {
	Timestamp      string                   `json:"timestamp"`
	Board          [][]interface{}          `json:"board"`
	Options        map[string]interface{}   `json:"options"`
	GameState      map[string]interface{}   `json:"game_state"`
	Captured       map[string][]interface{} `json:"captured"`
	AllPiecesCount int                      `json:"all_pieces_count"`
}

// saveBoardToFile 保存当前棋盘配置和游戏状态到文件（用于工程调试）
func (g *Game) saveBoardToFile() {
	// 构建棋盘数据
	boardData := make([][]interface{}, ROWS)
	for r := 0; r < ROWS; r++ {
		rowData := make([]interface{}, COLS)
		for c := 0; c < COLS; c++ {
			piece := g.board.GetPiece(r, c)
			if piece != nil {
				rowData[c] = map[string]interface{}{
					"color":      piece.Color,
					"piece_type": piece.PieceType,
					"row":        r,
					"col":        c,
					"is_face_up": piece.IsFaceUp,
				}
			} else {
				rowData[c] = nil
			}
		}
		boardData[r] = rowData
	}

	// 构建游戏选项数据
	optionsData := map[string]interface{}{
		"difficulty":              g.state.Difficulty,
		"show_captured":           g.state.ShowCaptured,
		"defense_mode":            g.state.DefenseMode,
		"open_chess_mode":         g.state.OpenChessMode,
		"current_difficulty":      g.state.CurrentDifficulty,
		"current_show_captured":   g.state.CurrentShowCaptured,
		"current_defense_mode":    g.state.CurrentDefenseMode,
		"current_open_chess_mode": g.state.CurrentOpenChessMode,
	}

	// 构建游戏状态数据（包括先后手）
	gameStateData := map[string]interface{}{
		"turn":             g.state.Turn,
		"player_color":     g.state.PlayerColor,
		"game_started":     g.state.GameStarted,
		"game_state":       g.state.GameState,
		"winner":           g.state.Winner,
		"game_over_reason": g.state.GameOverReason,
	}

	// 构建被吃棋子数据
	capturedData := map[string][]interface{}{
		"red":   make([]interface{}, 0),
		"black": make([]interface{}, 0),
	}

	for color, pieces := range g.board.CapturedPieces {
		for _, piece := range pieces {
			capturedData[color] = append(capturedData[color], map[string]interface{}{
				"color":      piece.Color,
				"piece_type": piece.PieceType,
			})
		}
	}

	// 构建完整数据
	saveData := SaveData{
		Timestamp:      time.Now().Format(time.RFC3339),
		Board:          boardData,
		Options:        optionsData,
		GameState:      gameStateData,
		Captured:       capturedData,
		AllPiecesCount: len(g.board.AllPieces),
	}

	// 保存到固定文件名（工程调试用）
	filename := "darkchess_board_debug.json"
	file, err := os.Create(filename)
	if err != nil {
		fmt.Printf("创建文件失败: %v\n", err)
		return
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(saveData); err != nil {
		fmt.Printf("保存JSON数据失败: %v\n", err)
		return
	}

	fmt.Printf("当前局面已保存到: %s (工程调试用)\n", filename)
	fmt.Printf("选项设置: 难度=%d, 显示被吃子=%v, 防守模式=%v, 明棋模式=%v\n",
		g.state.Difficulty, g.state.ShowCaptured, g.state.DefenseMode, g.state.OpenChessMode)
	fmt.Printf("游戏状态: 当前回合=%s, 玩家颜色=%s, AI颜色=%s, 游戏已开始=%v\n",
		g.state.Turn, g.state.PlayerColor["player1"], g.state.PlayerColor["ai"], g.state.GameStarted)
	fmt.Printf("被吃棋子: 红方=%d, 黑方=%d\n",
		len(g.board.CapturedPieces["red"]), len(g.board.CapturedPieces["black"]))
}

// loadBoardFromFile 从文件加载棋盘配置
func (g *Game) loadBoardFromFile() bool {
	// 固定文件名（工程调试用）
	filename := "darkchess_board_debug.json"

	// 检查文件是否存在
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		fmt.Printf("未找到棋盘配置文件: %s\n", filename)
		return false
	}

	fmt.Printf("尝试加载棋盘配置文件: %s\n", filename)

	file, err := os.Open(filename)
	if err != nil {
		fmt.Printf("打开文件失败: %v\n", err)
		return false
	}
	defer file.Close()

	var saveData SaveData
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&saveData); err != nil {
		fmt.Printf("解析JSON数据失败: %v\n", err)
		return false
	}

	// 验证数据
	if saveData.Board == nil || saveData.Options == nil || saveData.GameState == nil {
		fmt.Println("棋盘配置文件格式错误")
		return false
	}

	// 加载棋盘
	g.board = NewBoard()
	g.board.AllPieces = []*sh.Piece{}

	for r := 0; r < ROWS; r++ {
		for c := 0; c < COLS; c++ {
			pieceData := saveData.Board[r][c]
			if pieceData != nil {
				pieceMap := pieceData.(map[string]interface{})
				piece := sh.NewPiece(
					pieceMap["color"].(string),
					pieceMap["piece_type"].(string),
					int(pieceMap["row"].(float64)),
					int(pieceMap["col"].(float64)),
				)
				piece.IsFaceUp = pieceMap["is_face_up"].(bool)
				g.board.Grid[r][c] = piece
				g.board.AllPieces = append(g.board.AllPieces, piece)
			} else {
				g.board.Grid[r][c] = nil
			}
		}
	}

	// 加载选项
	optionsData := saveData.Options
	g.state.Difficulty = int(optionsData["difficulty"].(float64))
	g.state.ShowCaptured = optionsData["show_captured"].(bool)
	g.state.DefenseMode = optionsData["defense_mode"].(bool)
	g.state.OpenChessMode = optionsData["open_chess_mode"].(bool)
	g.state.CurrentDifficulty = int(optionsData["current_difficulty"].(float64))
	g.state.CurrentShowCaptured = optionsData["current_show_captured"].(bool)
	g.state.CurrentDefenseMode = optionsData["current_defense_mode"].(bool)
	g.state.CurrentOpenChessMode = optionsData["current_open_chess_mode"].(bool)

	// 加载游戏状态
	gameStateData := saveData.GameState
	if turn, ok := gameStateData["turn"].(string); ok {
		g.state.Turn = turn
	}
	if playerColor, ok := gameStateData["player_color"].(map[string]interface{}); ok {
		g.state.PlayerColor = make(map[string]string)
		for k, v := range playerColor {
			g.state.PlayerColor[k] = v.(string)
		}
	}
	if gameStarted, ok := gameStateData["game_started"].(bool); ok {
		g.state.GameStarted = gameStarted
	}
	if gameStateVal, ok := gameStateData["game_state"].(float64); ok {
		g.state.GameState = int(gameStateVal)
	}
	if winner, ok := gameStateData["winner"].(string); ok {
		g.state.Winner = winner
	}
	if reason, ok := gameStateData["game_over_reason"].(string); ok {
		g.state.GameOverReason = reason
	}

	// 加载被吃棋子
	g.board.CapturedPieces = map[string][]*sh.Piece{
		"red":   make([]*sh.Piece, 0),
		"black": make([]*sh.Piece, 0),
	}

	for color, pieces := range saveData.Captured {
		for _, pieceData := range pieces {
			pieceMap := pieceData.(map[string]interface{})
			capturedPiece := sh.NewPiece(
				pieceMap["color"].(string),
				pieceMap["piece_type"].(string),
				-1, -1,
			)
			capturedPiece.IsFaceUp = true
			g.board.CapturedPieces[color] = append(g.board.CapturedPieces[color], capturedPiece)
		}
	}

	fmt.Printf("棋盘配置已从 %s 加载 (工程调试用)\n", filename)
	fmt.Printf("保存时间: %s\n", saveData.Timestamp)
	fmt.Printf("棋子总数: %d\n", saveData.AllPiecesCount)
	fmt.Printf("选项设置: 难度=%d, 显示被吃子=%v, 防守模式=%v, 明棋模式=%v\n",
		g.state.Difficulty, g.state.ShowCaptured, g.state.DefenseMode, g.state.OpenChessMode)
	fmt.Printf("游戏状态: 当前回合=%s, 玩家颜色=%s, AI颜色=%s, 游戏已开始=%v\n",
		g.state.Turn, g.state.PlayerColor["player1"], g.state.PlayerColor["ai"], g.state.GameStarted)
	fmt.Printf("被吃棋子: 红方=%d, 黑方=%d\n",
		len(g.board.CapturedPieces["red"]), len(g.board.CapturedPieces["black"]))

	return true
}

// saveCurrentGame 保存当前游戏
func (g *Game) saveCurrentGame() {
	if !g.state.GameStarted {
		println("游戏未开始，无法保存")
		return
	}

	// 检查工程调试标志，只有在调试模式下才允许保存
	if !BoardDebug {
		println("工程调试模式未启用，无法保存")
		return
	}

	println("正在保存当前游戏局面...")
	g.saveBoardToFile()
}

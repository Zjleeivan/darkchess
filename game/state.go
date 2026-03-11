package game

// 游戏状态常量
const (
	StatePlaying  = 2
	StateGameOver = 3
)

// 游戏模式常量
const (
	GameContinueAfterEnd = true // True: 游戏判定结束后继续切换回合，False: 传统模式，游戏结束后冻结
)

// 调试设置
const (
	AIDebug    = true // 控制AI调试输出开关
	BoardDebug = true // 控制棋盘调试开关
)

// GameState 管理游戏状态
type GameState struct {
	Turn           string            // 当前回合："red" 或 "black"
	PlayerColor    map[string]string // 玩家和AI的颜色
	GameState      int               // 游戏状态：StatePlaying 或 StateGameOver
	Winner         string            // 胜利者
	GameOverReason string            // 游戏结束原因
	VsAI           bool              // 是否对战AI
	AIThinking     bool              // AI是否正在思考
	AIDelay        int               // AI延迟（毫秒）
	GameStarted    bool              // 游戏是否已开始

	// 游戏选项
	Difficulty           int  // 难度等级：1-5
	ShowCaptured         bool // 是否显示被吃棋子
	DefenseMode          bool // 防守模式
	OpenChessMode        bool // 明棋模式，默认不选中（暗棋模式）
	CurrentDifficulty    int  // 当前游戏使用的难度
	CurrentShowCaptured  bool // 当前游戏是否显示被吃棋子
	CurrentDefenseMode   bool // 当前游戏是否使用防守模式
	CurrentOpenChessMode bool // 当前游戏是否使用明棋模式
}

// NewGameState 创建新的游戏状态
func NewGameState() *GameState {
	return &GameState{
		Turn: "",
		PlayerColor: map[string]string{
			"player1": "",
			"ai":      "",
		},
		GameState:   StatePlaying,
		VsAI:        true,
		AIDelay:     500,
		GameStarted: false,

		// 默认选项
		Difficulty:           3,
		ShowCaptured:         true,
		DefenseMode:          false,
		OpenChessMode:        false,
		CurrentDifficulty:    3,
		CurrentShowCaptured:  true,
		CurrentDefenseMode:   false,
		CurrentOpenChessMode: false,
	}
}

// Reset 重置游戏状态
func (gs *GameState) Reset() {
	gs.Turn = ""
	gs.PlayerColor["player1"] = ""
	gs.PlayerColor["ai"] = ""
	gs.GameState = StatePlaying
	gs.Winner = ""
	gs.GameOverReason = ""
	gs.AIThinking = false
	// 注意：不重置GameStarted，因为setup_board可能在重新开始时调用
}

// SetPlayerColors 设置玩家和AI的颜色
func (gs *GameState) SetPlayerColors(playerColor, aiColor string) {
	gs.PlayerColor["player1"] = playerColor
	gs.PlayerColor["ai"] = aiColor
}

// SwitchTurn 切换回合
func (gs *GameState) SwitchTurn() {
	if gs.Turn == "red" {
		gs.Turn = "black"
	} else {
		gs.Turn = "red"
	}
}

// IsPlayerTurn 判断是否是玩家回合
func (gs *GameState) IsPlayerTurn() bool {
	// 只有当玩家颜色确定且与当前回合匹配时，才是玩家回合
	return gs.PlayerColor["player1"] != "" && gs.Turn == gs.PlayerColor["player1"]
}

// IsAITurn 判断是否是AI回合
func (gs *GameState) IsAITurn() bool {
	// 只有当AI颜色确定且与当前回合匹配时，才是AI回合
	return gs.PlayerColor["ai"] != "" && gs.Turn == gs.PlayerColor["ai"]
}

// GetPlayerColor 获取玩家颜色
func (gs *GameState) GetPlayerColor(player string) string {
	if color, ok := gs.PlayerColor[player]; ok {
		return color
	}
	return ""
}

// CheckGameOver 检查游戏是否结束
func (gs *GameState) CheckGameOver(board *Board) bool {
	if gs.GameState == StateGameOver && !GameContinueAfterEnd {
		return true
	}

	redPieces := 0
	blackPieces := 0
	for _, piece := range board.AllPieces {
		if piece.Color == "red" {
			redPieces++
		} else {
			blackPieces++
		}
	}

	// 检查游戏结束条件
	gameEnded := false

	// 防守模式特殊胜利条件：AI方的棋子落在D1位置
	if gs.CurrentDefenseMode && gs.PlayerColor["ai"] != "" {
		d1Piece := board.GetPiece(3, 0) // D1位置
		if d1Piece != nil && d1Piece.IsFaceUp && d1Piece.Color == gs.PlayerColor["ai"] {
			gs.Winner = gs.PlayerColor["ai"]
			gs.GameOverReason = "游戏结束：AI胜利"
			gameEnded = true
			gs.AIDebug("防守模式：AI占领D1位置，AI胜利！")
		}
	}

	if !gameEnded {
		if redPieces == 0 {
			gs.Winner = "black"
			gs.GameOverReason = "红方无子"
			gameEnded = true
		} else if blackPieces == 0 {
			gs.Winner = "red"
			gs.GameOverReason = "黑方无子"
			gameEnded = true
		} else if gs.Turn != "" {
			currentPlayerCanMove := board.HasAnyValidAction(gs.Turn)
			if !currentPlayerCanMove {
				if gs.Turn == "red" {
					gs.Winner = "black"
					gs.GameOverReason = "红方无法行动"
				} else {
					gs.Winner = "red"
					gs.GameOverReason = "黑方无法行动"
				}
				gameEnded = true
			}
		}
	}

	if gameEnded {
		gs.AIDebug("游戏判定结束: " + gs.GameOverReason + ". 胜利者: " + gs.Winner)

		// 继续模式下永远不设置game_state = STATE_GAME_OVER（除了AI非法移动）
		if !GameContinueAfterEnd {
			gs.GameState = StateGameOver
			gs.AIDebug("传统模式: 游戏已冻结")
		} else {
			gs.AIDebug("继续模式: 游戏继续切换回合，不冻结")
		}

		return true
	}

	return false
}

// AIDebug AI调试输出方法
func (gs *GameState) AIDebug(message string) {
	if AIDebug {
		println("main-debug:", message)
	}
}

// ApplyCurrentOptions 应用当前选项到游戏
func (gs *GameState) ApplyCurrentOptions() {
	gs.CurrentDifficulty = gs.Difficulty
	gs.CurrentShowCaptured = gs.ShowCaptured
	gs.CurrentDefenseMode = gs.DefenseMode
	gs.CurrentOpenChessMode = gs.OpenChessMode
}

// GetTurnText 获取当前回合的文本描述
func (gs *GameState) GetTurnText() string {
	// 游戏已结束
	if gs.GameState == StateGameOver || (GameContinueAfterEnd && gs.Winner != "") {
		if gs.Winner == gs.PlayerColor["player1"] {
			return "玩家胜利!"
		}
		return "AI胜利!"
	}

	// 玩家颜色已确定
	if gs.PlayerColor["player1"] != "" {
		if gs.Turn == gs.PlayerColor["player1"] {
			return "玩家回合"
		}
		return "AI思考中..."
	}

	// 玩家颜色未确定，但游戏已开始
	if gs.GameStarted {
		return "玩家回合"
	}

	return ""
}

// GetTurnColor 获取当前回合的颜色
func (gs *GameState) GetTurnColor() string {
	if gs.GameState == StateGameOver || (GameContinueAfterEnd && gs.Winner != "") {
		if gs.Winner == gs.PlayerColor["player1"] {
			return gs.PlayerColor["player1"]
		} else {
			return gs.PlayerColor["ai"]
		}
	}

	if gs.PlayerColor["player1"] != "" {
		if gs.IsPlayerTurn() {
			return gs.PlayerColor["player1"]
		} else {
			return gs.PlayerColor["ai"]
		}
	}

	// 玩家颜色未确定时，返回黑色
	return "black"
}

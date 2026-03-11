package shared

// ActionType 表示AI行动类型
type ActionType string

const (
	ActionFlip      ActionType = "flip"
	ActionMove      ActionType = "move"
	ActionCapture   ActionType = "capture"
	ActionSurrender ActionType = "surrender"
	ActionNone      ActionType = ""
)

// AIDecisionResult 表示AI决策结果
type AIDecisionResult struct {
	ActionType   ActionType // 行动类型
	Piece        *Piece     // 操作的棋子（对于surrender可能为nil）
	Target       [2]int     // 目标位置（对于flip是棋子本身位置，对于move/capture是目标位置）
	SourceSquare [2]int     // 源格子位置
	TargetSquare [2]int     // 目标格子位置
	Score        int        // 行动得分
}

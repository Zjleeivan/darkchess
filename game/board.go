package game

import (
	sh "darkchess/shared"
	"math/rand"
	"time"
)

// 棋盘常量
const (
	ROWS = 4
	COLS = 8
)

// 坐标偏移常量
var (
	YOffset = []string{"A", "B", "C", "D"}
	XOffset = []string{"1", "2", "3", "4", "5", "6", "7", "8"}
)

// Board 表示棋盘
type Board struct {
	Grid            [ROWS][COLS]*sh.Piece  // 棋盘网格
	AllPieces       []*sh.Piece            // 所有棋子
	CapturedPieces  map[string][]*sh.Piece // 被吃掉的棋子，按颜色分组
	SelectedPiece   *sh.Piece              // 当前选中的棋子
	PossibleMoves   [][2]int               // 可能的移动位置
	AIMoveHighlight *AIMoveHighlight       // AI移动高亮
}

// AIMoveHighlight 表示AI移动的高亮
type AIMoveHighlight struct {
	Source [2]int // 源位置
	Target [2]int // 目标位置
}

// GetSource 获取源位置
func (h *AIMoveHighlight) GetSource() [2]int {
	if h == nil {
		return [2]int{-1, -1}
	}
	return h.Source
}

// GetTarget 获取目标位置
func (h *AIMoveHighlight) GetTarget() [2]int {
	if h == nil {
		return [2]int{-1, -1}
	}
	return h.Target
}

// NewBoard 创建新棋盘
func NewBoard() *Board {
	return &Board{
		CapturedPieces: map[string][]*sh.Piece{
			"red":   {},
			"black": {},
		},
	}
}

// SetupRandom 随机设置棋盘（对应Python的setup_board）
func (b *Board) SetupRandom() {
	// 清空棋盘
	b.Grid = [ROWS][COLS]*sh.Piece{}
	b.AllPieces = []*sh.Piece{}
	b.SelectedPiece = nil
	b.PossibleMoves = [][2]int{}
	b.AIMoveHighlight = nil

	// 清空被吃棋子
	b.CapturedPieces = map[string][]*sh.Piece{
		"red":   {},
		"black": {},
	}

	// 生成所有棋子
	piecesToPlace := []struct {
		color string
		piece string
	}{}

	// 每种棋子的数量
	pieceCounts := map[string]int{
		sh.PieceGeneral:  1,
		sh.PieceAdvisor:  2,
		sh.PieceElephant: 2,
		sh.PieceHorse:    2,
		sh.PieceChariot:  2,
		sh.PieceCannon:   2,
		sh.PieceSoldier:  5,
	}

	// 生成红黑双方的棋子
	for color := 0; color < 2; color++ {
		colorStr := "red"
		if color == 1 {
			colorStr = "black"
		}

		for pieceType, count := range pieceCounts {
			for i := 0; i < count; i++ {
				piecesToPlace = append(piecesToPlace, struct {
					color string
					piece string
				}{colorStr, pieceType})
			}
		}
	}

	// 随机打乱棋子顺序
	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(piecesToPlace), func(i, j int) {
		piecesToPlace[i], piecesToPlace[j] = piecesToPlace[j], piecesToPlace[i]
	})

	// 放置棋子到棋盘
	idx := 0
	for r := 0; r < ROWS; r++ {
		for c := 0; c < COLS; c++ {
			if idx < len(piecesToPlace) {
				pieceInfo := piecesToPlace[idx]
				piece := sh.NewPiece(pieceInfo.color, pieceInfo.piece, r, c)
				b.Grid[r][c] = piece
				b.AllPieces = append(b.AllPieces, piece)
				idx++
			} else {
				b.Grid[r][c] = nil
			}
		}
	}
}

// SetupRandomWithOpenChess 明棋模式随机设置棋盘
func (b *Board) SetupRandomWithOpenChess() {
	// 清空棋盘
	b.Grid = [ROWS][COLS]*sh.Piece{}
	b.AllPieces = []*sh.Piece{}
	b.SelectedPiece = nil
	b.PossibleMoves = [][2]int{}
	b.AIMoveHighlight = nil

	// 清空被吃棋子
	b.CapturedPieces = map[string][]*sh.Piece{
		"red":   {},
		"black": {},
	}

	// 每种棋子的数量
	pieceCounts := map[string]int{
		sh.PieceGeneral:  1,
		sh.PieceAdvisor:  2,
		sh.PieceElephant: 2,
		sh.PieceHorse:    2,
		sh.PieceChariot:  2,
		sh.PieceCannon:   2,
		sh.PieceSoldier:  5,
	}

	// 为左方（玩家方）生成一套完整的棋子类型
	playerPieces := []string{}
	for pieceType, count := range pieceCounts {
		for i := 0; i < count; i++ {
			playerPieces = append(playerPieces, pieceType)
		}
	}

	// 为右方（AI方）生成一套完整的棋子类型
	aiPieces := []string{}
	for pieceType, count := range pieceCounts {
		for i := 0; i < count; i++ {
			aiPieces = append(aiPieces, pieceType)
		}
	}

	// 分别随机打乱两套棋子
	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(playerPieces), func(i, j int) {
		playerPieces[i], playerPieces[j] = playerPieces[j], playerPieces[i]
	})
	rand.Shuffle(len(aiPieces), func(i, j int) {
		aiPieces[i], aiPieces[j] = aiPieces[j], aiPieces[i]
	})

	// 放置棋子到棋盘
	playerIdx := 0
	aiIdx := 0

	for r := 0; r < ROWS; r++ {
		for c := 0; c < COLS; c++ {
			if c < 4 { // 左半部分（列0-3）：玩家方
				if playerIdx < len(playerPieces) {
					pieceType := playerPieces[playerIdx]
					// 明棋模式下，颜色暂时设为unknown，在restartGame中根据位置设置
					piece := sh.NewPiece("unknown", pieceType, r, c)
					b.Grid[r][c] = piece
					b.AllPieces = append(b.AllPieces, piece)
					playerIdx++
				} else {
					b.Grid[r][c] = nil
				}
			} else { // 右半部分（列4-7）：AI方
				if aiIdx < len(aiPieces) {
					pieceType := aiPieces[aiIdx]
					// 明棋模式下，颜色暂时设为unknown，在restartGame中根据位置设置
					piece := sh.NewPiece("unknown", pieceType, r, c)
					b.Grid[r][c] = piece
					b.AllPieces = append(b.AllPieces, piece)
					aiIdx++
				} else {
					b.Grid[r][c] = nil
				}
			}
		}
	}
}

// GetPiece 获取指定位置的棋子
func (b *Board) GetPiece(row, col int) *sh.Piece {
	if row >= 0 && row < ROWS && col >= 0 && col < COLS {
		return b.Grid[row][col]
	}
	return nil
}

// MovePiece 移动棋子
func (b *Board) MovePiece(piece *sh.Piece, newRow, newCol int) {
	oldRow, oldCol := piece.Row, piece.Col
	b.Grid[oldRow][oldCol] = nil
	b.Grid[newRow][newCol] = piece
	piece.MoveTo(newRow, newCol)
}

// CapturePiece 吃子
func (b *Board) CapturePiece(attacker, defender *sh.Piece) {
	// 将被吃的棋子添加到对应颜色的被吃列表中
	b.CapturedPieces[defender.Color] = append(b.CapturedPieces[defender.Color], defender)

	// 从棋盘和所有棋子列表中移除被吃的棋子
	b.Grid[defender.Row][defender.Col] = nil

	// 从AllPieces中移除
	for i, p := range b.AllPieces {
		if p == defender {
			b.AllPieces = append(b.AllPieces[:i], b.AllPieces[i+1:]...)
			break
		}
	}
}

// CanCapture 判断是否可以吃子
func (b *Board) CanCapture(attacker, defender *sh.Piece) bool {
	if attacker == nil || defender == nil || !attacker.IsFaceUp || !defender.IsFaceUp {
		return false
	}
	if attacker.Color == defender.Color {
		return false
	}
	if attacker.PieceType == sh.PieceCannon {
		return false // 炮的特殊规则在getValidMoves中处理
	}
	if attacker.PieceType == sh.PieceSoldier && defender.PieceType == sh.PieceGeneral {
		return true // 兵可以吃将
	}
	if attacker.PieceType == sh.PieceGeneral && defender.PieceType == sh.PieceSoldier {
		return false // 将不能吃兵
	}
	return attacker.Level >= defender.Level
}

// GetValidMoves 获取棋子的合法移动
func (b *Board) GetValidMoves(piece *sh.Piece) [][2]int {
	if piece == nil || !piece.IsFaceUp {
		return [][2]int{}
	}

	moves := [][2]int{}
	r, c := piece.Row, piece.Col

	// 四个方向：上、下、左、右
	directions := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	if piece.PieceType != sh.PieceCannon {
		// 普通棋子（非炮）
		for _, dir := range directions {
			nr, nc := r+dir[0], c+dir[1]
			if nr >= 0 && nr < ROWS && nc >= 0 && nc < COLS {
				target := b.Grid[nr][nc]
				if target == nil {
					moves = append(moves, [2]int{nr, nc})
				} else if target.IsFaceUp && target.Color != piece.Color {
					if b.CanCapture(piece, target) {
						moves = append(moves, [2]int{nr, nc})
					}
				}
			}
		}
	} else {
		// 炮的特殊规则
		// 1. 相邻四格只能走到空位
		for _, dir := range directions {
			nr, nc := r+dir[0], c+dir[1]
			if nr >= 0 && nr < ROWS && nc >= 0 && nc < COLS && b.Grid[nr][nc] == nil {
				moves = append(moves, [2]int{nr, nc})
			}
		}

		// 2. 隔子吃子（整行整列）
		// 检查行
		for nc := 0; nc < COLS; nc++ {
			if nc != c {
				target := b.Grid[r][nc]
				if target != nil && target.IsFaceUp && target.Color != piece.Color {
					if b.isValidCannonCapture(r, c, r, nc, piece.Color) {
						moves = append(moves, [2]int{r, nc})
					}
				}
			}
		}

		// 检查列
		for nr := 0; nr < ROWS; nr++ {
			if nr != r {
				target := b.Grid[nr][c]
				if target != nil && target.IsFaceUp && target.Color != piece.Color {
					if b.isValidCannonCapture(r, c, nr, c, piece.Color) {
						moves = append(moves, [2]int{nr, c})
					}
				}
			}
		}
	}

	return moves
}

// isValidCannonCapture 检查炮是否可以隔子吃子
func (b *Board) isValidCannonCapture(fr, fc, tr, tc int, color string) bool {
	// 检查是否在一条直线上
	if fr != tr && fc != tc {
		return false
	}

	// 检查路径上是否恰好有一个棋子
	count := 0
	if fr == tr {
		// 同一行
		start := min(fc, tc) + 1
		end := max(fc, tc)
		for c := start; c < end; c++ {
			if b.Grid[fr][c] != nil {
				count++
			}
		}
	} else {
		// 同一列
		start := min(fr, tr) + 1
		end := max(fr, tr)
		for r := start; r < end; r++ {
			if b.Grid[r][fc] != nil {
				count++
			}
		}
	}

	// 使用color参数避免警告
	_ = color

	return count == 1
}

// HasAnyValidAction 检查指定颜色是否有任何合法行动（移动、吃子或翻牌）
func (b *Board) HasAnyValidAction(color string) bool {
	// 检查是否有未翻开的棋子
	for _, piece := range b.AllPieces {
		if piece.Color == color && !piece.IsFaceUp {
			return true
		}
	}

	// 检查是否有已翻开的棋子可以移动
	for _, piece := range b.AllPieces {
		if piece.Color == color && piece.IsFaceUp && len(b.GetValidMoves(piece)) > 0 {
			return true
		}
	}

	return false
}

// FlipPiece 翻开棋子
func (b *Board) FlipPiece(row, col int) bool {
	piece := b.GetPiece(row, col)
	if piece != nil && !piece.IsFaceUp {
		piece.IsFaceUp = true
		return true
	}
	return false
}

// GetPieceCountByColor 获取指定颜色的棋子数量
func (b *Board) GetPieceCountByColor(color string) int {
	count := 0
	for _, piece := range b.AllPieces {
		if piece.Color == color {
			count++
		}
	}
	return count
}

// GetFaceUpPieceCountByColor 获取指定颜色已翻开的棋子数量
func (b *Board) GetFaceUpPieceCountByColor(color string) int {
	count := 0
	for _, piece := range b.AllPieces {
		if piece.Color == color && piece.IsFaceUp {
			count++
		}
	}
	return count
}

// HighlightAIMove 高亮AI移动
func (b *Board) HighlightAIMove(source, target [2]int) {
	b.AIMoveHighlight = &AIMoveHighlight{
		Source: source,
		Target: target,
	}
}

// ClearAIMoveHighlight 清除AI移动高亮
func (b *Board) ClearAIMoveHighlight() {
	b.AIMoveHighlight = nil
}

// 辅助函数
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

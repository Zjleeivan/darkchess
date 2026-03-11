package ai

import (
	"math/rand"
	"strconv"
	"sync"
	"time"

	sh "darkchess/shared"
)

// 棋盘常量
const (
	ROWS = 4
	COLS = 8
)

// 调试设置
const AI_DECISION_DEBUG = true // 控制AI决策器调试输出开关

// AIDecision 表示AI决策器接口
type AIDecision interface {
	// DecideAction 决定AI的行动
	DecideAction(
		aiColor string, // AI的颜色 ('red' 或 'black')
		allPieces []*sh.Piece, // 所有棋子列表（未翻开的棋子颜色为'unknown'，类型为'unknown'）
		board [ROWS][COLS]*sh.Piece, // 棋盘状态
		capturedPieces map[string][]*sh.Piece, // 已吃掉的棋子列表
		getValidMovesFunc func(*sh.Piece) [][2]int, // 获取棋子合法移动的函数
		canCaptureFunc func(*sh.Piece, *sh.Piece) bool, // 判断是否可以吃子的函数
		difficulty int, // AI难度级别 (1-5，1最简单，5最难)
	) *sh.AIDecisionResult
}

// MoveInfo 表示移动信息
type MoveInfo struct {
	Piece     *sh.Piece
	TargetPos [2]int
	IsCapture bool
}

// ActionInfo 表示行动信息
type ActionInfo struct {
	ActionType   sh.ActionType
	Piece        *sh.Piece
	Target       [2]int
	SourceSquare [2]int
	TargetSquare [2]int
	Score        int
}

// FlipResult 表示翻牌结果
type FlipResult struct {
	FlipPos            [2]int
	BestTurnScore      int
	TurnBetterThanMove int
}

// AIDecisionVx 暗棋 AI 决策器，原始实验未优化版本
type AIDecisionVx struct {
	// 棋子基础分值
	PieceBaseValues map[int]int

	// 棋子灵活性值
	PieceFlexValues map[int]int

	// 棋盘位置权重（中心价值）
	positionWeights [ROWS][COLS]int

	// 初始棋子数量 (每方)，用于计算翻牌概率
	InitialPieceCounts []int

	// 认输配置
	ResignConfig struct {
		Enabled            bool
		MinDifficulty      int
		ValueRatio         float64
		NoGeneral          bool
		SinglePieceVsMulti bool
	}

	// 线程配置
	ThreadConfig struct {
		Enabled    bool
		MaxWorkers int
	}

	YOffset []string
	XOffset []string

	// 记录上一次移动的状态
	targetpos_pre  [2]int   // 上一步目标地坐标
	targetpos_sets [][2]int // 目标地坐标集合
}

// NewAIDecisionVx 创建AI决策器V5
func NewAIDecisionVx() *AIDecisionVx {
	ai := &AIDecisionVx{
		PieceBaseValues: map[int]int{
			1: 30,   // 兵/卒
			2: 300,  // 炮
			3: 120,  // 马
			4: 300,  // 车
			5: 600,  // 象/相
			6: 900,  // 士/仕
			7: 1200, // 将/帅
		},
		PieceFlexValues: map[int]int{
			1: 1, // 兵/卒：灵活性最低
			2: 8, // 炮：灵活性最高（可以走整行整列）
			3: 2, // 马
			4: 2, // 车
			5: 4, // 象/相
			6: 4, // 士/仕
			7: 4, // 将/帅
		},

		// 4x8 棋盘，中心位置价值更高
		/*
			positionWeights: [ROWS][COLS]int{
				{0, 1, 2, 3, 3, 2, 1, 0},
				{1, 2, 4, 5, 5, 4, 2, 1},
				{2, 3, 5, 6, 6, 5, 3, 2},
				{3, 4, 6, 7, 7, 6, 4, 3},
			},
		*/
		positionWeights: [ROWS][COLS]int{
			{0, 1, 2, 3, 3, 2, 1, 0},
			{1, 2, 4, 5, 5, 4, 2, 1},
			{1, 2, 4, 5, 5, 4, 2, 1},
			{0, 1, 2, 3, 3, 2, 1, 0},
		},

		InitialPieceCounts: []int{5, 2, 2, 2, 2, 2, 1},
		YOffset:            []string{"A", "B", "C", "D"},
		XOffset:            []string{"1", "2", "3", "4", "5", "6", "7", "8"},

		targetpos_pre:  [2]int{-1, -1},
		targetpos_sets: [][2]int{},
	}

	// 初始化认输配置
	ai.ResignConfig.Enabled = true
	ai.ResignConfig.MinDifficulty = 3
	ai.ResignConfig.ValueRatio = 0.01
	ai.ResignConfig.NoGeneral = false
	ai.ResignConfig.SinglePieceVsMulti = true

	// 初始化线程配置
	ai.ThreadConfig.Enabled = true
	ai.ThreadConfig.MaxWorkers = 4

	return ai
}

// 统计二维坐标点出现的次数
func (ai *AIDecisionVx) countPointOccurrences(points [][2]int, target [2]int) int {
	count := 0
	for _, point := range points {
		if point == target {
			count++
		}
	}
	return count
}

// AIDebug AI决策器调试输出方法
func (ai *AIDecisionVx) AIDebug(message string) {
	if AI_DECISION_DEBUG {
		println("Decision：", message)
	}
}

// SetThreadConfig 动态设置线程配置
func (ai *AIDecisionVx) SetThreadConfig(enabled bool, maxWorkers int) {
	ai.ThreadConfig.Enabled = enabled

	// 限制在1-16之间
	if maxWorkers < 1 {
		ai.ThreadConfig.MaxWorkers = 1
	} else if maxWorkers > 16 {
		ai.ThreadConfig.MaxWorkers = 16
	} else {
		ai.ThreadConfig.MaxWorkers = maxWorkers
	}

	ai.AIDebug("线程配置更新: enabled=" + boolToString(ai.ThreadConfig.Enabled) +
		", max_workers=" + intToString(ai.ThreadConfig.MaxWorkers))
}

// DecideAction 主入口：决定最佳行动
func (ai *AIDecisionVx) DecideAction(
	aiColor string,
	allPieces []*sh.Piece,
	board [ROWS][COLS]*sh.Piece,
	capturedPieces map[string][]*sh.Piece,
	getValidMovesFunc func(*sh.Piece) [][2]int,
	canCaptureFunc func(*sh.Piece, *sh.Piece) bool,
	difficulty int,
) *sh.AIDecisionResult {

	// ========== 难度映射 ==========
	depthMap := map[int]int{1: 2, 2: 4, 3: 6, 4: 8, 5: 10}
	searchDepth := 6
	if d, ok := depthMap[clamp(difficulty, 1, 5)]; ok {
		searchDepth = d
	}

	// ========== AI 主动认输判断 ==========
	resignReason := ai.checkResign(aiColor, allPieces)
	if resignReason != "" && ai.ResignConfig.Enabled && difficulty >= ai.ResignConfig.MinDifficulty {
		ai.AIDebug(resignReason)
		return &sh.AIDecisionResult{
			ActionType:   sh.ActionSurrender,
			Piece:        nil,
			Target:       [2]int{-1, -1},
			SourceSquare: [2]int{-1, -1},
			TargetSquare: [2]int{-1, -1},
			Score:        -999999,
		}
	}

	// ========== 生成所有合法行动 (使用内置逻辑，不使用回调) ==========
	moveList := ai.generateAllMoves(aiColor, allPieces, board)
	flipList := ai.generateAllFlips(board)
	ai.AIDebug("AI决策: " + aiColor + "方, 找到" + intToString(len(moveList)) +
		"个合法移动, " + intToString(len(flipList)) + "个可翻牌位置")

	// 调试：显示所有合法移动
	if len(moveList) > 0 {
		ai.AIDebug("合法移动列表:")
		for i, move := range moveList {
			piece := move.Piece
			target := move.TargetPos
			isCapture := move.IsCapture
			ai.AIDebug("  " + intToString(i) + ": " + piece.Color + " " + piece.PieceType +
				" (" + ai.YOffset[piece.Row] + "," + ai.XOffset[piece.Col] + ") -> (" +
				ai.YOffset[target[0]] + "," + ai.XOffset[target[1]] + ") " +
				boolToString(isCapture, "吃子", "移动"))
		}
	}

	// ========== 无可行行动 ==========
	if len(moveList) == 0 && len(flipList) == 0 {
		return &sh.AIDecisionResult{
			ActionType:   sh.ActionNone,
			Piece:        nil,
			Target:       [2]int{-1, -1},
			SourceSquare: [2]int{-1, -1},
			TargetSquare: [2]int{-1, -1},
			Score:        -999999,
		}
	}

	// ========== 特殊情况：只能翻牌 ==========
	if len(moveList) == 0 && len(flipList) > 0 {
		flipPos := flipList[rand.Intn(len(flipList))]
		return &sh.AIDecisionResult{
			ActionType:   sh.ActionFlip,
			Piece:        nil,
			Target:       flipPos,
			SourceSquare: flipPos, // 翻牌时源坐标和目标坐标相同
			TargetSquare: flipPos,
			Score:        0,
		}
	}

	// ========== 正常搜索最佳移动 ==========
	bestMoveScore := -90000
	bestActions := []ActionInfo{}

	// 总时间统计
	totalStartTime := time.Now()
	moveEvalTime := 0.0
	flipEvalTime := 0.0

	// 评估常规移动
	ai.AIDebug("评估" + intToString(len(moveList)) + "个移动:")
	moveEvalStart := time.Now()
	for _, move := range moveList {
		newBoard, newPieces := ai.simulateMove(board, allPieces, move)
		// 这里WhoseTurn是对方，所以是not is_maximizing
		score := -ai.alphaBeta(newBoard, newPieces, aiColor, searchDepth-1,
			-90000, 90000, false)

		actionType := sh.ActionCapture
		if !move.IsCapture {
			actionType = sh.ActionMove
		}
		piece := move.Piece
		target := move.TargetPos

		ai.AIDebug("  移动: " + piece.Color + " " + piece.PieceType + "(" +
			intToString(piece.Level) + ") (" + ai.YOffset[piece.Row] + "," +
			ai.XOffset[piece.Col] + ") -> (" + ai.YOffset[target[0]] + "," +
			ai.XOffset[target[1]] + ") " + boolToString(move.IsCapture, "吃子", "移动") +
			", 得分: " + intToString(score))

		action := ActionInfo{
			ActionType:   actionType,
			Piece:        piece,
			Target:       target,
			SourceSquare: [2]int{piece.Row, piece.Col},
			TargetSquare: target,
			Score:        score,
		}
		// 判断是否走死棋
		if !ai.IsPositionUnderAttack(piece.Row, piece.Col, board) &&
			actionType == sh.ActionMove &&
			action.SourceSquare == ai.targetpos_pre &&
			ai.countPointOccurrences(ai.targetpos_sets, target) > 3 {
			ai.AIDebug("  走死棋，跳过")
			continue
		}
		if score > bestMoveScore {
			bestMoveScore = score
			bestActions = []ActionInfo{action}
		} else if score == bestMoveScore {
			bestActions = append(bestActions, action)
		}
	}

	moveEvalTime = time.Since(moveEvalStart).Seconds()
	ai.AIDebug("最佳移动得分: " + intToString(bestMoveScore) +
		", 最佳移动数量: " + intToString(len(bestActions)))
	ai.AIDebug("移动评估耗时: " + floatToString(moveEvalTime) + "秒")

	// 评估翻牌
	bestTurnScoreInAll := -99999
	turnActions := []ActionInfo{}

	if len(flipList) > 0 && 1 == 1 {
		remainingCountsByColor := ai.countRemainingPieces(allPieces, capturedPieces)
		// 计算总剩余棋子数量
		totalHidden := 0
		for _, colorCounts := range remainingCountsByColor {
			for _, count := range colorCounts {
				totalHidden += count
			}
		}

		if totalHidden > 0 {
			flipEvalStart := time.Now()

			// 决定线程数
			maxWorkers := ai.ThreadConfig.MaxWorkers
			if !ai.ThreadConfig.Enabled {
				maxWorkers = 1
			}
			if maxWorkers > len(flipList) {
				maxWorkers = len(flipList)
			}

			ai.AIDebug("开始评估" + intToString(len(flipList)) +
				"个翻牌位置，使用" + intToString(maxWorkers) + "个线程")
			ai.AIDebug("线程池配置: enabled=" + boolToString(ai.ThreadConfig.Enabled) +
				", max_workers=" + intToString(maxWorkers))

			// 记录开始时间
			threadStartTime := time.Now()

			// 使用goroutine和channel实现并行计算
			results := make(chan FlipResult, len(flipList))
			var wg sync.WaitGroup

			// 限制并发goroutine数量
			semaphore := make(chan struct{}, maxWorkers)

			for _, flipPos := range flipList {
				wg.Add(1)
				go func(pos [2]int) {
					defer wg.Done()
					semaphore <- struct{}{} // 获取信号量

					bestTurnScore, turnBetterThanMove := ai.calculateFlipExpectation(
						pos, board, allPieces, aiColor, searchDepth,
						remainingCountsByColor, bestMoveScore)

					results <- FlipResult{
						FlipPos:            pos,
						BestTurnScore:      bestTurnScore,
						TurnBetterThanMove: turnBetterThanMove,
					}

					<-semaphore // 释放信号量
				}(flipPos)
			}

			// 等待所有goroutine完成
			go func() {
				wg.Wait()
				close(results)
			}()

			// 收集结果
			collectedResults := []FlipResult{}
			for result := range results {
				collectedResults = append(collectedResults, result)
			}

			// 所有线程完成后，统一输出结果
			ai.AIDebug("所有" + intToString(len(collectedResults)) + "个线程任务已完成")

			// 按顺序输出结果
			for i, result := range collectedResults {
				ai.AIDebug("  [" + intToString(i+1) + "/" + intToString(len(collectedResults)) +
					"] 翻牌位置 (" + ai.YOffset[result.FlipPos[0]] + "," +
					ai.XOffset[result.FlipPos[1]] + "): 最佳得分=" +
					intToString(result.BestTurnScore) +
					", turn_better_than_move=" + intToString(result.TurnBetterThanMove))

				// 决策逻辑
				if result.TurnBetterThanMove > 0 {
					ai.AIDebug("    该处翻棋比走棋好!")
					if result.BestTurnScore > bestTurnScoreInAll {
						bestTurnScoreInAll = result.BestTurnScore
						turnActions = []ActionInfo{{
							ActionType:   sh.ActionFlip,
							Piece:        nil,
							Target:       result.FlipPos,
							SourceSquare: result.FlipPos,
							TargetSquare: result.FlipPos,
							Score:        result.BestTurnScore,
						}}
					} else if result.BestTurnScore == bestTurnScoreInAll {
						turnActions = append(turnActions, ActionInfo{
							ActionType:   sh.ActionFlip,
							Piece:        nil,
							Target:       result.FlipPos,
							SourceSquare: result.FlipPos,
							TargetSquare: result.FlipPos,
							Score:        result.BestTurnScore,
						})
					} else {
						ai.AIDebug("    该处翻棋不比走棋好或不确定")
					}
				}
			}

			// 线程池总耗时
			threadTotalTime := time.Since(threadStartTime).Seconds()
			ai.AIDebug("线程池执行完成，总耗时: " + floatToString(threadTotalTime) + "秒")

			flipEvalTime = time.Since(flipEvalStart).Seconds()
			ai.AIDebug("翻牌评估总耗时: " + floatToString(flipEvalTime) + "秒")
		}
	}

	// ========== 决策输出 ==========

	// 总时间统计
	totalTime := time.Since(totalStartTime).Seconds()
	ai.AIDebug("AI决策总耗时: " + floatToString(totalTime) +
		"秒 (移动评估: " + floatToString(moveEvalTime) +
		"秒, 翻牌评估: " + floatToString(flipEvalTime) + "秒)")

	// 1. 优先选择翻牌
	if len(turnActions) > 0 {
		ai.AIDebug("AI选择翻牌: 有" + intToString(len(turnActions)) + "个最佳翻牌位置可选")
		// 随机选择最佳翻牌位置
		turnIndex := rand.Intn(len(turnActions))
		turnAction := turnActions[turnIndex]

		return &sh.AIDecisionResult{
			ActionType:   turnAction.ActionType,
			Piece:        turnAction.Piece,
			Target:       turnAction.Target,
			SourceSquare: turnAction.SourceSquare,
			TargetSquare: turnAction.TargetSquare,
			Score:        int(turnAction.Score),
		}
	}

	// 2. 其次选择移动
	if len(bestActions) > 0 {
		ai.AIDebug("AI选择移动: 有" + intToString(len(bestActions)) + "个最佳移动可选")
		// 使用吃子优先的权重选择
		weights := make([]float64, len(bestActions))
		for i, action := range bestActions {
			if action.ActionType == sh.ActionCapture {
				weights[i] = 1.35
			} else {
				weights[i] = 1.0
			}
		}

		// 加权随机选择
		moveIndex := weightedRandomChoice(weights)
		bestAction := bestActions[moveIndex]

		// 判断是否走死棋
		if bestAction.ActionType == sh.ActionMove && bestAction.SourceSquare == ai.targetpos_pre {
			ai.targetpos_sets = append(ai.targetpos_sets, bestAction.Target)
		} else {
			ai.targetpos_sets = nil
		}
		ai.targetpos_pre = bestAction.Target

		return &sh.AIDecisionResult{
			ActionType:   bestAction.ActionType,
			Piece:        bestAction.Piece,
			Target:       bestAction.Target,
			SourceSquare: bestAction.SourceSquare,
			TargetSquare: bestAction.TargetSquare,
			Score:        int(bestAction.Score),
		}
	}

	// 3. 如果只能翻牌，随机翻牌
	if len(flipList) > 0 {
		ai.AIDebug("AI选择随机翻牌: 没有最佳移动，有" + intToString(len(flipList)) + "个可翻牌位置")
		// 随机选择翻牌位置
		flipIndex := rand.Intn(len(flipList))
		flipPos := flipList[flipIndex]
		return &sh.AIDecisionResult{
			ActionType:   sh.ActionFlip,
			Piece:        nil,
			Target:       flipPos,
			SourceSquare: flipPos, // 翻牌时源坐标和目标坐标相同
			TargetSquare: flipPos,
			Score:        0,
		}
	}

	// 4. 无可行行动
	ai.AIDebug("AI无可行行动")
	return &sh.AIDecisionResult{
		ActionType:   sh.ActionNone,
		Piece:        nil,
		Target:       [2]int{-1, -1},
		SourceSquare: [2]int{-1, -1},
		TargetSquare: [2]int{-1, -1},
		Score:        -999999,
	}
}

// ==============================================================================
// 内置移动生成 (不使用回调函数)
// ==============================================================================

// generateAllMoves 生成所有合法移动
func (ai *AIDecisionVx) generateAllMoves(color string, pieces []*sh.Piece, board [ROWS][COLS]*sh.Piece) []MoveInfo {
	moves := []MoveInfo{}

	for _, piece := range pieces {
		if !piece.IsFaceUp || piece.Color != color {
			continue
		}

		r, c := piece.Row, piece.Col

		if piece.Level == 2 { // 炮
			// 炮的移动：相邻4个方向，只能走到空位
			directions := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} // 上下左右
			for _, dir := range directions {
				dr, dc := dir[0], dir[1]
				nr, nc := r+dr, c+dc
				if 0 <= nr && nr < ROWS && 0 <= nc && nc < COLS {
					target := board[nr][nc]
					if target == nil { // 空位可以走
						moves = append(moves, MoveInfo{
							Piece:     piece,
							TargetPos: [2]int{nr, nc},
							IsCapture: false,
						})
					}
				}
			}

			// 炮的吃子：可以走整行整列，必须隔一个棋子
			// 同行检查
			for nc := 0; nc < COLS; nc++ {
				if nc != c { // 不是当前位置
					target := board[r][nc]
					if target != nil && target.IsFaceUp && target.Color != color {
						// 检查是否可以吃到该位置
						if ai.isValidMoveForCannon(board, r, c, r, nc, color) {
							moves = append(moves, MoveInfo{
								Piece:     piece,
								TargetPos: [2]int{r, nc},
								IsCapture: true,
							})
						}
					}
				}
			}

			// 同列检查
			for nr := 0; nr < ROWS; nr++ {
				if nr != r { // 不是当前位置
					target := board[nr][c]
					if target != nil && target.IsFaceUp && target.Color != color {
						// 检查是否可以吃到该位置
						if ai.isValidMoveForCannon(board, r, c, nr, c, color) {
							moves = append(moves, MoveInfo{
								Piece:     piece,
								TargetPos: [2]int{nr, c},
								IsCapture: true,
							})
						}
					}
				}
			}
		} else {
			// 普通棋子：只能走相邻4个方向
			directions := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} // 上下左右
			for _, dir := range directions {
				dr, dc := dir[0], dir[1]
				nr, nc := r+dr, c+dc
				if 0 <= nr && nr < ROWS && 0 <= nc && nc < COLS {
					target := board[nr][nc]

					// 检查是否可以移动到该位置
					if ai.isValidMove(board, r, c, nr, nc, color) {
						isCapture := (target != nil && target.IsFaceUp && target.Color != color)
						moves = append(moves, MoveInfo{
							Piece:     piece,
							TargetPos: [2]int{nr, nc},
							IsCapture: isCapture,
						})
					}
				}
			}
		}
	}

	return moves
}

// isValidMove 检查移动是否合法，用于非炮棋子
func (ai *AIDecisionVx) isValidMove(board [ROWS][COLS]*sh.Piece, fr, fc, tr, tc int, color string) bool {
	piece := board[fr][fc]
	target := board[tr][tc]

	if piece == nil || !piece.IsFaceUp {
		return false
	}

	// 目标位置为空：可以移动
	if target == nil {
		return true
	}

	// 目标位置有未翻开的棋子：不能移动
	if !target.IsFaceUp {
		return false
	}

	// 目标位置有已翻开的敌方棋子：检查能否吃子
	if target.Color != color && target.IsFaceUp {
		return ai.canCaptureInternal(piece, target, board, fr, fc, tr, tc)
	}

	// 目标位置有已翻开的己方棋子：不能移动
	return false
}

// isValidMoveForCannon 检查炮的移动是否合法
func (ai *AIDecisionVx) isValidMoveForCannon(board [ROWS][COLS]*sh.Piece, fr, fc, tr, tc int, color string) bool {
	piece := board[fr][fc]
	target := board[tr][tc]

	if piece == nil || piece.Level != 2 || !piece.IsFaceUp {
		return false
	}

	// 检查是否是相邻四格
	if abs(fr-tr)+abs(fc-tc) == 1 {
		// 相邻四格：只能走到空位
		return target == nil
	}

	// 不是相邻四格：检查是否可以吃子
	// 必须是一条直线
	if fr != tr && fc != tc {
		return false
	}

	// 目标必须是翻开的敌方棋子
	if target == nil || !target.IsFaceUp || target.Color == color {
		return false
	}

	// 使用canCaptureInternal方法检查是否可以吃子
	return ai.canCaptureInternal(piece, target, board, fr, fc, tr, tc)
}

// canCaptureInternal 内置吃子判断逻辑 (不使用回调)
func (ai *AIDecisionVx) canCaptureInternal(attacker, defender *sh.Piece, board [ROWS][COLS]*sh.Piece, ar, ac, dr, dc int) bool {
	aid := attacker.Level
	did := defender.Level

	// 兵吃帅 (特殊规则)
	if aid == 1 && did == 7 {
		return true
	}

	// 炮：必须隔 1 子才能吃
	if aid == 2 {
		// 检查从炮到目标的直线路径上是否恰好有一个棋子
		// 确定方向
		drDir := 0
		dcDir := 0
		if dr > ar {
			drDir = 1
		} else if dr < ar {
			drDir = -1
		}
		if dc > ac {
			dcDir = 1
		} else if dc < ac {
			dcDir = -1
		}

		// 检查路径上的棋子数量
		count := 0
		r, c := ar+drDir, ac+dcDir

		// 沿着方向检查，直到到达目标位置
		for r != dr || c != dc {
			if board[r][c] != nil { // 只要有棋子（无论是否翻开）
				count++
			}
			r += drDir
			c += dcDir
		}

		// 必须恰好有1个棋子
		return count == 1
	}

	// 兵只能吃兵 (除帅外)
	if aid == 1 {
		return did == 1
	}

	// 将/帅不能吃兵/卒
	if aid == 7 && did == 1 {
		return false
	}

	// 其他：大吃小，同级互吃
	return aid >= did
}

// generateAllFlips 生成所有可翻牌位置
func (ai *AIDecisionVx) generateAllFlips(board [ROWS][COLS]*sh.Piece) [][2]int {
	flips := [][2]int{}
	for r := 0; r < ROWS; r++ {
		for c := 0; c < COLS; c++ {
			piece := board[r][c]
			if piece != nil && !piece.IsFaceUp {
				flips = append(flips, [2]int{r, c})
			}
		}
	}
	return flips
}

// ==============================================================================
// Alpha-Beta 搜索
// ==============================================================================

// alphaBeta Alpha-Beta 剪枝搜索
func (ai *AIDecisionVx) alphaBeta(board [ROWS][COLS]*sh.Piece, pieces []*sh.Piece, currentAIColor string,
	depth int, alpha, beta int, isMaximizing bool) int {

	// 如果是叶节点(即已达到搜索深度),返回估值
	if depth <= 0 {
		return ai.evaluation(board, currentAIColor)
	}

	turnColor := currentAIColor
	if !isMaximizing {
		if currentAIColor == "red" {
			turnColor = "black"
		} else {
			turnColor = "red"
		}
	}

	moveList := ai.generateAllMoves(turnColor, pieces, board)
	turnCount := len(ai.generateAllFlips(board))

	// 如果无棋可走且无牌可翻，返回极小值
	if len(moveList) == 0 && turnCount == 0 {
		return -99999
	}

	// 最高分初始值= -∞
	bestScore := -90000

	// 如果有棋可走,历遍每种走法
	for _, move := range moveList {
		// 走棋,产生子节点
		newBoard, newPieces := ai.simulateMove(board, pieces, move)

		// 递归后继走法,返回得到对手对局面评分的负值,即自己对局面的正评分
		score := -ai.alphaBeta(newBoard, newPieces, currentAIColor, depth-1,
			-beta, -alpha, !isMaximizing)

		if score > bestScore {
			bestScore = score // 保存最高分
			if score > alpha {
				alpha = score // 更新搜索窗口下限
			}
			if score >= beta {
				break // Beta剪枝
			}
		}
	}

	// 如果有牌可翻，评估翻牌
	if turnCount > 0 {
		// 如果无棋可走,或不走,他翻棋,则交换下棋
		score := -ai.alphaBeta(board, pieces, currentAIColor, depth-1,
			-beta, -alpha, !isMaximizing)
		if score > bestScore {
			bestScore = score // 保存最高分
			if score > alpha {
				alpha = score // 更新搜索窗口下限
			}
		}
	}

	return bestScore
}

// ==============================================================================
// 估值函数（优化增强版）
// ==============================================================================
// evaluation 增强版估值函数
// 包含：子力价值 + 位置价值 + 灵活性价值 + 将/帅保护加成
func (ai *AIDecisionVx) evaluation(board [ROWS][COLS]*sh.Piece, aiColor string) int {
	value := [3]int{0, 0, 0}         // 索引0:空位, 1:红方, 2:黑方
	flexValue := [3]int{0, 0, 0}     // 灵活性价值
	positionValue := [3]int{0, 0, 0} // 位置价值

	// 遍历整个棋盘
	for x := 0; x < ROWS; x++ {
		for y := 0; y < COLS; y++ {
			piece := board[x][y]
			if piece != nil && piece.IsFaceUp {
				// 获取棋子颜色对应的索引
				colorIdx := 1
				if piece.Color == "black" {
					colorIdx = 2
				}
				// 1. 基础分值
				pieceValue := ai.PieceBaseValues[piece.Level]
				value[colorIdx] += pieceValue

				// 2. 位置价值 - 控制中心更重要
				posWeight := ai.positionWeights[x][y]
				positionValue[colorIdx] += posWeight * 1

				// 3. 灵活性价值 - 计算每个棋子可走的步数
				flex := ai.countFlexibility(board, piece)
				flexValue[colorIdx] += flex * ai.PieceFlexValues[piece.Level]

				// 4. 将/帅保护加成 - 如果将/帅在棋盘深处，加分
				/*
					if piece.Level == 7 {
						if piece.Row >= 2 { // 将/帅在后两行
							value[colorIdx] += 50
						}
					}
				*/

				if piece.Level == 7 {
					if ai.positionWeights[x][y] <= 2 { // 将/帅在边缘
						value[colorIdx] += 50
					}
				}
			}
		}
	}

	// 计算总分 (站在aiColor一方角度)
	// 权重：基础子力 100% + 位置 20% + 灵活性 10%
	var myScore, oppScore int
	if aiColor == "red" {
		myScore = value[1] + positionValue[1] + flexValue[1]
		oppScore = value[2] + positionValue[2] + flexValue[2]
	} else {
		myScore = value[2] + int(positionValue[2]) + flexValue[2]
		oppScore = value[1] + int(positionValue[1]) + flexValue[1]
	}

	return myScore - oppScore
}

// countFlexibility 计算棋子的灵活性（可走位置数）
func (ai *AIDecisionVx) countFlexibility(board [ROWS][COLS]*sh.Piece, piece *sh.Piece) int {
	if piece == nil || !piece.IsFaceUp {
		return 0
	}

	count := 0
	r, c := piece.Row, piece.Col

	if piece.Level == 2 { // 炮：灵活性最高
		// 四个方向可以走
		directions := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
		for _, dir := range directions {
			nr, nc := r+dir[0], c+dir[1]
			if 0 <= nr && nr < ROWS && 0 <= nc && nc < COLS && board[nr][nc] == nil {
				count++
			}
		}
		// 炮可以隔子吃子，所以整行整列都是潜在目标
		count += COLS + ROWS - 2
	} else {
		// 普通棋子：只能走相邻四格
		directions := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
		for _, dir := range directions {
			nr, nc := r+dir[0], c+dir[1]
			if 0 <= nr && nr < ROWS && 0 <= nc && nc < COLS {
				target := board[nr][nc]
				if target == nil || (target.IsFaceUp && target.Color != piece.Color) {
					count++
				}
			}
		}
	}

	return count
}

// ==============================================================================
// 辅助方法
// ==============================================================================

// isGeneralAlive 判断指定颜色的将/帅是否还存在
func (ai *AIDecisionVx) isGeneralAlive(color string, pieces []*sh.Piece) bool {
	// 遍历所有棋子
	for _, piece := range pieces {
		// 检查是否是指定颜色的将/帅
		if piece.Color == color && piece.PieceType == sh.PieceGeneral {
			return true // 找到将/帅
		}
	}
	return false // 没有找到将/帅
}

// areAllPiecesFaceUp 检查是否所有棋子都已经翻开（正面朝上）
func (ai *AIDecisionVx) areAllPiecesFaceUp(pieces []*sh.Piece) bool {
	// 如果棋盘上没有棋子，返回True（空棋盘视为所有棋子已翻开）
	if len(pieces) == 0 {
		return true
	}

	// 检查每个棋子是否都已翻开
	for _, piece := range pieces {
		if !piece.IsFaceUp {
			return false // 发现未翻开的棋子
		}
	}
	return true // 所有棋子都已翻开
}

// checkResign 检查是否应该主动认输
func (ai *AIDecisionVx) checkResign(aiColor string, pieces []*sh.Piece) string {
	cfg := ai.ResignConfig
	myValue := 0.0
	oppValue := 0.0
	myGeneralAlive := false

	for _, p := range pieces {
		if !p.IsFaceUp {
			continue
		}
		val := ai.PieceBaseValues[p.Level]
		if p.Color == aiColor {
			myValue += float64(val)
			if p.Level == 7 {
				myGeneralAlive = true
			}
		} else {
			oppValue += float64(val)
		}
	}

	if cfg.NoGeneral && !myGeneralAlive && !ai.isGeneralAlive(aiColor, pieces) {
		return "将/帅已被吃掉"
	}
	if oppValue > 0 && myValue/oppValue < cfg.ValueRatio && ai.areAllPiecesFaceUp(pieces) {
		return "子力差距过大"
	}
	if cfg.SinglePieceVsMulti && ai.areAllPiecesFaceUp(pieces) {
		myCount := 0
		oppAttackers := 0
		for _, p := range pieces {
			if p.IsFaceUp {
				if p.Color == aiColor {
					myCount++
				} else if p.Level >= 2 {
					oppAttackers++
				}
			}
		}
		if myCount == 1 && oppAttackers >= 2 {
			return "单棋子 vs 多攻击子"
		}
	}
	return ""
}

// calculateFlipExpectation 计算翻牌的期望得分
func (ai *AIDecisionVx) calculateFlipExpectation(flipPos [2]int, board [ROWS][COLS]*sh.Piece,
	pieces []*sh.Piece, aiColor string, searchDepth int,
	remainingCountsByColor [][]int, bestMoveScore int) (int, int) {

	// 记录任务开始时间
	taskStartTime := time.Now()

	bestTurnScore := -90000
	turnBetterThanMove := 0
	turnFrom := board[flipPos[0]][flipPos[1]]

	colors := []string{"red", "black"}
	for colorIdx, color := range colors {
		colorRemaining := remainingCountsByColor[colorIdx]

		for level := 1; level <= 7; level++ {
			if colorRemaining[level-1] > 0 {
				// 模拟翻开
				simBoard, simPieces := ai.simulateFlip(board, pieces, flipPos, level, color)

				// 递归评估
				turnScore := -ai.alphaBeta(simBoard, simPieces, aiColor, searchDepth-1,
					-90000, 90000, false)

				// 得分调整逻辑
				if turnScore < 90000 { // 如果不是必胜局面
					pieceValue := ai.PieceBaseValues[level]
					if color == aiColor {
						turnScore = turnScore - pieceValue // 己方棋子，减去价值
					} else {
						turnScore = turnScore + pieceValue // 对方棋子，加上价值
					}

					// 考虑原位置棋子的价值（如果存在且已翻开）
					if turnFrom != nil && turnFrom.IsFaceUp {
						fromValue := ai.PieceBaseValues[turnFrom.Level]
						if turnFrom.Color == aiColor {
							turnScore = turnScore + fromValue
						} else {
							turnScore = turnScore - fromValue
						}
					}
				}

				// 更新最佳得分
				if turnScore > bestTurnScore {
					bestTurnScore = turnScore
				}

				// 计算turnBetterThanMove
				// 与最佳移动得分比较
				if turnScore > bestMoveScore {
					turnBetterThanMove += colorRemaining[level-1]
				} else if turnScore < bestMoveScore {
					turnBetterThanMove -= colorRemaining[level-1]
				}
				// 如果相等，不增加也不减少
			}
		}
	}

	// 计算任务执行时间
	taskTime := time.Since(taskStartTime).Seconds()

	// 输出线程执行信息
	ai.AIDebug("    线程任务完成: 位置 (" + ai.YOffset[flipPos[0]] + "," +
		ai.XOffset[flipPos[1]] + "), 耗时=" + floatToString(taskTime) + "秒")

	return bestTurnScore, turnBetterThanMove
}

// countRemainingPieces 统计各级别棋子剩余数量
func (ai *AIDecisionVx) countRemainingPieces(pieces []*sh.Piece, capturedPieces map[string][]*sh.Piece) [][]int {
	// 初始化：红方和黑方各7种棋子
	redCounts := make([]int, 7)
	blackCounts := make([]int, 7)

	// 统计已翻开的棋子
	for _, p := range pieces {
		if p.IsFaceUp && p.Level >= 1 && p.Level <= 7 {
			if p.Color == "red" {
				redCounts[p.Level-1]++
			} else {
				blackCounts[p.Level-1]++
			}
		}
	}

	// 统计被吃掉的棋子
	if capturedPieces != nil {
		// 统计红方被吃掉的棋子
		if redCaptured, ok := capturedPieces["red"]; ok {
			for _, p := range redCaptured {
				if p.Level >= 1 && p.Level <= 7 {
					redCounts[p.Level-1]++
				}
			}
		}
		// 统计黑方被吃掉的棋子
		if blackCaptured, ok := capturedPieces["black"]; ok {
			for _, p := range blackCaptured {
				if p.Level >= 1 && p.Level <= 7 {
					blackCounts[p.Level-1]++
				}
			}
		}
	}

	// 计算剩余数量
	redRemaining := make([]int, 7)
	blackRemaining := make([]int, 7)
	for i := 0; i < 7; i++ {
		redRem := ai.InitialPieceCounts[i] - redCounts[i]
		blackRem := ai.InitialPieceCounts[i] - blackCounts[i]
		redRemaining[i] = max(0, redRem)
		blackRemaining[i] = max(0, blackRem)
	}

	return [][]int{redRemaining, blackRemaining}
}

// simulateMove 模拟移动（与Python版本保持一致）
func (ai *AIDecisionVx) simulateMove(board [ROWS][COLS]*sh.Piece, pieces []*sh.Piece, move MoveInfo) ([ROWS][COLS]*sh.Piece, []*sh.Piece) {
	// 浅拷贝棋盘（只拷贝引用）
	var newBoard [ROWS][COLS]*sh.Piece
	for r := 0; r < ROWS; r++ {
		for c := 0; c < COLS; c++ {
			newBoard[r][c] = board[r][c] // 直接引用，不深拷贝
		}
	}

	// 创建棋子列表
	newPieces := make([]*sh.Piece, 0, len(pieces))
	p := move.Piece

	// 创建移动后的棋子（只有移动的棋子需要深拷贝）
	movedPieceNew := p.Copy()
	movedPieceNew.Row = move.TargetPos[0]
	movedPieceNew.Col = move.TargetPos[1]

	targetR, targetC := move.TargetPos[0], move.TargetPos[1]
	capturedPiece := board[targetR][targetC] // 使用原棋盘

	for _, piece := range pieces {
		if piece == p {
			newPieces = append(newPieces, movedPieceNew)
		} else if piece == capturedPiece && move.IsCapture {
			continue // 被吃掉的棋子不加入新列表
		} else {
			newPieces = append(newPieces, piece) // 直接引用，不深拷贝
		}
	}

	// 更新棋盘
	newBoard[p.Row][p.Col] = nil
	newBoard[targetR][targetC] = movedPieceNew

	return newBoard, newPieces
}

// simulateFlip 模拟翻牌（与Python版本保持一致）
func (ai *AIDecisionVx) simulateFlip(board [ROWS][COLS]*sh.Piece, pieces []*sh.Piece, pos [2]int,
	level int, color string) ([ROWS][COLS]*sh.Piece, []*sh.Piece) {

	// 浅拷贝棋盘（只拷贝引用）
	var newBoard [ROWS][COLS]*sh.Piece
	for r := 0; r < ROWS; r++ {
		for c := 0; c < COLS; c++ {
			newBoard[r][c] = board[r][c] // 直接引用，不深拷贝
		}
	}

	// 创建棋子列表
	newPieces := make([]*sh.Piece, 0, len(pieces))
	r, c := pos[0], pos[1]
	oldPiece := board[r][c]

	// 创建翻牌后的棋子（只有翻开的棋子需要深拷贝）
	newPiece := oldPiece.Copy()
	newPiece.IsFaceUp = true
	newPiece.Level = level
	newPiece.Color = color

	for _, piece := range pieces {
		if piece == oldPiece {
			newPieces = append(newPieces, newPiece)
		} else {
			newPieces = append(newPieces, piece) // 直接引用，不深拷贝
		}
	}

	// 更新棋盘
	newBoard[r][c] = newPiece

	return newBoard, newPieces
}

// ==============================================================================
// 攻击检测函数
// ==============================================================================
// IsPositionUnderAttack 检查指定位置是否会被攻击（包括相邻棋子和炮）
func (ai *AIDecisionVx) IsPositionUnderAttack(targetRow, targetCol int, board [ROWS][COLS]*sh.Piece) bool {
	targetPiece := board[targetRow][targetCol]
	targetColor := targetPiece.Color
	// 如果目标位置没有棋子或棋子未翻开，则不会被攻击
	if targetPiece == nil || !targetPiece.IsFaceUp {
		return false
	}

	// 1. 检查相邻四格攻击
	directions := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} // 上下左右

	for _, dir := range directions {
		nr := targetRow + dir[0]
		nc := targetCol + dir[1]

		if nr >= 0 && nr < ROWS && nc >= 0 && nc < COLS {
			attacker := board[nr][nc]

			if attacker != nil && attacker.IsFaceUp && attacker.Color != targetColor {
				// 检查相邻棋子是否可以吃掉目标
				if ai.canCaptureInternal(attacker, targetPiece, board, nr, nc, targetRow, targetCol) {
					return true // 会被相邻棋子攻击
				}
			}
		}
	}

	// 2. 检查炮攻击（遍历所有敌方炮）
	for r := 0; r < ROWS; r++ {
		for c := 0; c < COLS; c++ {
			piece := board[r][c]

			// 检查是否是已翻开的敌方炮
			if piece != nil && piece.IsFaceUp &&
				piece.Color != targetColor && piece.Level == 2 {

				// 检查炮是否可以攻击目标位置
				// 炮只能攻击直线位置
				if r != targetRow && c != targetCol {
					continue
				}

				// 使用canCaptureInternal检查炮是否可以吃掉目标
				// canCaptureInternal已经包含了炮的攻击规则检查
				if ai.canCaptureInternal(piece, targetPiece, board, r, c, targetRow, targetCol) {
					return true // 会被炮攻击
				}
			}
		}
	}

	return false // 安全，不会被攻击
}

// ==============================================================================
// 工具函数
// ==============================================================================

// boolToString 将布尔值转换为字符串
func boolToString(b bool, trueStr ...string) string {
	if len(trueStr) > 1 {
		if b {
			return trueStr[0]
		}
		return trueStr[1]
	}
	if b {
		return "true"
	}
	return "false"
}

// intToString 将整数转换为字符串
func intToString(i int) string {
	return strconv.Itoa(i)
}

// floatToString 将浮点数转换为字符串
func floatToString(f float64) string {
	return strconv.FormatFloat(f, 'f', 3, 64)
}

// clamp 限制值在[min, max]范围内
func clamp(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

// abs 绝对值函数
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// max 返回两个整数中的较大值
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// weightedRandomChoice 加权随机选择
func weightedRandomChoice(weights []float64) int {
	totalWeight := 0.0
	for _, w := range weights {
		totalWeight += w
	}

	r := rand.Float64() * totalWeight
	cumulative := 0.0
	for i, w := range weights {
		cumulative += w
		if r <= cumulative {
			return i
		}
	}
	return len(weights) - 1
}

// 全局AI决策器实例
var globalAIDecision AIDecision = NewAIDecisionVx()

// GetAIDecision 获取全局AI决策器实例
func GetAIDecision() AIDecision {
	return globalAIDecision
}

// SetAIDecision 设置全局AI决策器（可用于替换实现）
func SetAIDecision(decision AIDecision) {
	globalAIDecision = decision
}

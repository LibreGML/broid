package littlego


// 文件 ugb-server/internal/littlego/engine.go — 规则/状态引擎（尽量纯计算，少 IO）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/littlego/engine.go
// 搜: 小围棋
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 九路吃子棋规则引擎（对齐 verify.py / 中国规则禁自杀 + 普通劫）。
// 边界标注：求块 B、数气 B、提子 C、判自杀 D、设劫点 E。
const boardSize = 9

const (
	cellEmpty = byte('0')
	cellBlack = byte('1')
	cellWhite = byte('2')
)

const captureWin = 3

// emptyBoard：emptyBoard（见实现）。
func emptyBoard() string {
	return emptyBoardN(boardSize)
}

// emptyBoardN：emptyBoardN（见实现）。
func emptyBoardN(n int) string {
	b := make([]byte, n*n)
	for i := range b {
		b[i] = cellEmpty
	}
	return string(b)
}

// openingBoard：openingBoard（见实现）。
func openingBoard() string {
	b := emptyBoard()
	b = setCellN(b, boardSize, 3, 4, cellBlack)
	b = setCellN(b, boardSize, 4, 3, cellBlack)
	b = setCellN(b, boardSize, 3, 3, cellWhite)
	b = setCellN(b, boardSize, 4, 4, cellWhite)
	return b
}

// setCell：设置Cell。
func setCell(board string, row, col int, stone byte) string {
	return setCellN(board, boardSize, row, col, stone)
}

// setCellN：设置CellN。
func setCellN(board string, n, row, col int, stone byte) string {
	if row < 0 || row >= n || col < 0 || col >= n || len(board) != n*n {
		return board
	}
	buf := []byte(board)
	buf[row*n+col] = stone
	return string(buf)
}

// at：at（见实现）。
func at(board string, row, col int) byte {
	return atN(board, boardSize, row, col)
}

// atN：越界返回 0（既非 EMPTY 也非棋子），禁止把棋盘外当成气。边界 A3。
// atN：atN（见实现）。
func atN(board string, n, row, col int) byte {
	if row < 0 || row >= n || col < 0 || col >= n || len(board) != n*n {
		return 0
	}
	return board[row*n+col]
}

// stoneFor：stoneFor（见实现）。
func stoneFor(userID, blackID, whiteID int64) byte {
	if userID == blackID {
		return cellBlack
	}
	if userID == whiteID {
		return cellWhite
	}
	return cellEmpty
}

// opponent：opponent（见实现）。
func opponent(stone byte) byte {
	if stone == cellBlack {
		return cellWhite
	}
	if stone == cellWhite {
		return cellBlack
	}
	return cellEmpty
}

// moveResult 结构体：落子/移动Result。
type moveResult struct {
	Board         string
	Captured      int
	KoRow         int
	KoCol         int
	BlackCaptures int
	WhiteCaptures int
	Reason        string
}

// neighbors：仅 4 正交邻点，越界丢弃，对角线永不返回。边界 A1/A5。
// neighbors：neighbors（见实现）。
func neighbors(n, i int) []int {
	r, c := i/n, i%n
	out := make([]int, 0, 4)
	if r > 0 {
		out = append(out, i-n)
	}
	if r < n-1 {
		out = append(out, i+n)
	}
	if c > 0 {
		out = append(out, i-1)
	}
	if c < n-1 {
		out = append(out, i+1)
	}
	return out
}

// getGroup：迭代 BFS + visited，返回 (块内棋子, 气)。气用 set 去重。边界 B7–B12。
// getGroup：获取Group。
func getGroup(board []byte, n, i int) (stones map[int]struct{}, libs map[int]struct{}) {
	color := board[i]
	stones = make(map[int]struct{})
	libs = make(map[int]struct{})
	if color != cellBlack && color != cellWhite {
		return stones, libs
	}
	seen := map[int]struct{}{i: {}}
	stack := []int{i}
	for len(stack) > 0 {
		j := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		stones[j] = struct{}{}
		for _, k := range neighbors(n, j) {
			switch board[k] {
			case cellEmpty:
				libs[k] = struct{}{} // 共享空点只算 1 气。边界 B8
			case color:
				if _, ok := seen[k]; !ok {
					seen[k] = struct{}{}
					stack = append(stack, k)
				}
			}
		}
	}
	return stones, libs
}

// countLiberties：计数Liberties。
func countLiberties(board []byte, n, i int) int {
	_, libs := getGroup(board, n, i)
	return len(libs)
}

// findCaptured：落子后需提掉的对方棋子（只查 4 邻点所属对方块）。边界 C13–C16。
// findCaptured：findCaptured（见实现）。
func findCaptured(board []byte, n, i int, mover byte) map[int]struct{} {
	o := opponent(mover)
	captured := make(map[int]struct{})
	for _, k := range neighbors(n, i) {
		if board[k] != o {
			continue
		}
		stones, libs := getGroup(board, n, k)
		if len(libs) != 0 {
			continue // 还有气绝不提。边界 C18
		}
		for s := range stones {
			captured[s] = struct{}{} // 整块提；set 去重。边界 C14/C15
		}
	}
	return captured
}

// placeStoneN：纯函数试算。失败不改动原棋盘。顺序：占点→劫禁→落下→提对方→判自杀→设劫。
// placeStoneN：placeStoneN（见实现）。
func placeStoneN(board string, n, row, col int, color byte, koRow, koCol int, koColor byte) (moveResult, bool) {
	out := moveResult{Board: board, KoRow: -1, KoCol: -1}
	if n <= 0 || row < 0 || row >= n || col < 0 || col >= n || len(board) != n*n {
		out.Reason = "bounds"
		return out, false
	}
	i := row*n + col
	if board[i] != cellEmpty {
		out.Reason = "occupied"
		return out, false
	}
	// 打劫禁着：只禁止被禁色在劫点落子。边界 E30
	if koRow >= 0 && koCol >= 0 && row == koRow && col == koCol && color == koColor {
		out.Reason = "ko"
		return out, false
	}

	nb := []byte(board)
	nb[i] = color // ① 先落下

	captured := findCaptured(nb, n, i, color) // ② 只查邻点对方块
	for s := range captured {                 // ③ 先提对方。边界 D22
		nb[s] = cellEmpty
	}

	me, myLibs := getGroup(nb, n, i)
	if len(captured) == 0 && len(myLibs) == 0 { // ④ 后判自己。边界 D21–D23
		out.Reason = "suicide"
		return out, false
	}

	// ⑤ 打劫：恰好提 1 子 + 己方块恰好 1 子 + 恰好 1 气 + 该气即 Q。边界 E26–E28
	koR, koC := -1, -1
	if len(captured) == 1 && len(me) == 1 && len(myLibs) == 1 {
		var q int
		for s := range captured {
			q = s
		}
		if _, ok := myLibs[q]; ok {
			koR, koC = q/n, q%n
		}
	}

	out.Board = string(nb)
	out.Captured = len(captured)
	out.KoRow = koR
	out.KoCol = koC
	return out, true
}

// isLegalMoveN：isLegalMoveN：is/Legal/落子/移动/N。
func isLegalMoveN(board string, n, row, col int, color byte, koRow, koCol int, koColor byte) bool {
	_, ok := placeStoneN(board, n, row, col, color, koRow, koCol, koColor)
	return ok
}

// applyMove：生产入口（9×9）。ko 禁着色恒为「对方」——由调用方在上一次成劫时记下；
// 这里用「当前行棋色 == 落子色」：若点落在劫点上则一律按劫禁处理（回合制下仅对方会遇到）。
// 为精确对齐 verify.py，内部用 opponent(stone) 作为被禁色：仅当劫点有效且行棋方为对方时拒绝。
// applyMove：应用落子/移动。
func applyMove(board string, row, col int, stone byte, koRow, koCol, blackCaptures, whiteCaptures int) (moveResult, bool) {
	koColor := byte(0)
	if koRow >= 0 && koCol >= 0 {
		// 劫点只禁止对方回提：对方色 = opponent(上一手成劫方)。
		// 持久化只存了劫点坐标，未存禁色；回合制下轮到走子的一定是被禁方，故用当前 stone 作为禁色。
		koColor = stone
	}
	res, ok := placeStoneN(board, boardSize, row, col, stone, koRow, koCol, koColor)
	if !ok {
		return moveResult{
			Board:         board,
			KoRow:         -1,
			KoCol:         -1,
			BlackCaptures: blackCaptures,
			WhiteCaptures: whiteCaptures,
			Reason:        res.Reason,
		}, false
	}
	if stone == cellBlack {
		res.BlackCaptures = blackCaptures + res.Captured
		res.WhiteCaptures = whiteCaptures
	} else {
		res.BlackCaptures = blackCaptures
		res.WhiteCaptures = whiteCaptures + res.Captured
	}
	return res, true
}

// boardRows：boardRows（见实现）。
func boardRows(board string) []string {
	rows := make([]string, boardSize)
	if len(board) != boardSize*boardSize {
		empty := emptyBoard()
		for i := 0; i < boardSize; i++ {
			rows[i] = empty[i*boardSize : (i+1)*boardSize]
		}
		return rows
	}
	for i := 0; i < boardSize; i++ {
		rows[i] = board[i*boardSize : (i+1)*boardSize]
	}
	return rows
}

// hasDeadGroup：落子后不变量——盘上不得残留 0 气块。
// hasDeadGroup：hasDeadGroup（见实现）。
func hasDeadGroup(board string, n int) bool {
	if len(board) != n*n {
		return true
	}
	b := []byte(board)
	seen := make(map[int]struct{})
	for i := 0; i < n*n; i++ {
		if b[i] == cellEmpty {
			continue
		}
		if _, ok := seen[i]; ok {
			continue
		}
		stones, libs := getGroup(b, n, i)
		for s := range stones {
			seen[s] = struct{}{}
		}
		if len(libs) == 0 {
			return true
		}
	}
	return false
}

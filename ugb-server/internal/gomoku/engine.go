package gomoku

// 文件 ugb-server/internal/gomoku/engine.go — 规则/状态引擎（尽量纯计算，少 IO）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/gomoku/engine.go
// 搜: 五子棋
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
const boardSize = 15

const (
	cellEmpty = byte('0')
	cellBlack = byte('1')
	cellWhite = byte('2')
)

// emptyBoard：emptyBoard（见实现）。
func emptyBoard() string {
	b := make([]byte, boardSize*boardSize)
	for i := range b {
		b[i] = cellEmpty
	}
	return string(b)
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

// place：place（见实现）。
func place(board string, row, col int, stone byte) (string, bool) {
	if row < 0 || row >= boardSize || col < 0 || col >= boardSize {
		return board, false
	}
	if len(board) != boardSize*boardSize {
		return board, false
	}
	idx := row*boardSize + col
	if board[idx] != cellEmpty {
		return board, false
	}
	buf := []byte(board)
	buf[idx] = stone
	return string(buf), true
}

// at：at（见实现）。
func at(board string, row, col int) byte {
	if row < 0 || row >= boardSize || col < 0 || col >= boardSize || len(board) != boardSize*boardSize {
		return cellEmpty
	}
	return board[row*boardSize+col]
}

// wins：wins（见实现）。
func wins(board string, row, col int, stone byte) bool {
	dirs := [][2]int{{1, 0}, {0, 1}, {1, 1}, {1, -1}}
	for _, d := range dirs {
		count := 1
		for step := 1; step < 5; step++ {
			if at(board, row+d[0]*step, col+d[1]*step) != stone {
				break
			}
			count++
		}
		for step := 1; step < 5; step++ {
			if at(board, row-d[0]*step, col-d[1]*step) != stone {
				break
			}
			count++
		}
		if count >= 5 {
			return true
		}
	}
	return false
}

// isFull：isFull（见实现）。
func isFull(board string) bool {
	if len(board) != boardSize*boardSize {
		return false
	}
	for i := 0; i < len(board); i++ {
		if board[i] == cellEmpty {
			return false
		}
	}
	return true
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

package deduce

func (d *Deduce) isOnPerimeter(board [][]int, node square) bool {
	for _, nbr := range d.neighbours(board, node) {
		if d.isCovered(nbr, board) {
			return true
		}
	}
	return false
}

func (d *Deduce) dfs(
	board [][]int,
	vis [][]bool,
	node square,
	perimeter *[]square,
) {
	row, col := node.row, node.col
	vis[row][col] = true

	if d.isOnPerimeter(board, node) {
		*perimeter = append(*perimeter, node)
	}

	for _, nbr := range d.neighbours(board, node) {
		if !vis[nbr.row][nbr.col] && d.containsNumb(board, nbr) {
			d.dfs(board, vis, nbr, perimeter)
		}
	}
}

func (d *Deduce) getIsLands(board [][]int) [][]square {
	if len(board) == 0 {
		return nil
	}

	vis := make([][]bool, len(board))
	for row := range board {
		vis[row] = make([]bool, len(board[row]))
	}

	var islands [][]square

	for row := range board {
		for col := range board[row] {
			node := square{row: row, col: col}

			if vis[row][col] || !d.containsNumb(board, node) {
				continue
			}

			var perimeter []square
			d.dfs(board, vis, node, &perimeter)

			if len(perimeter) > 0 {
				islands = append(islands, perimeter)
			}
		}
	}

	return islands
}

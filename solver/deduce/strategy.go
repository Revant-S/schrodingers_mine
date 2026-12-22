package deduce

// When the forces ones are done .. now it comes when every neighbour has >= the neighbours that are uncovered
// I need to find the the islands and more specifically their perimeters and start elimination from there
// so the structure will look like
// I will keep the mine at a place ... and relax that point ... then check if valid config... and then recursively do it

func (d *Deduce) fallbackMove(board [][]int) (square, bool) {
	for i := 0; i < d.rows; i++ {
		for j := 0; j < d.cols; j++ {
			sq := square{row: i, col: j}
			_, mined := d.minedSquares[sq]
			if !d.containsNumb(board, sq) && board[i][j] != 0 && !mined {
				return sq, true
			}
		}
	}
	return square{}, false
}

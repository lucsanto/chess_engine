package chess

func (g *Game) validateKingMove(
	king *Piece,
	move Move,
) error {
	rowDifference := abs(move.To.Row - move.From.Row)
	colDifference := abs(move.To.Col - move.From.Col)

	if rowDifference <= 1 &&
		colDifference <= 1 &&
		(rowDifference != 0 || colDifference != 0) {
		return nil
	}

	if rowDifference == 0 && colDifference == 2 {
		return g.validateCastling(king, move)
	}

	return ErrInvalidMove
}

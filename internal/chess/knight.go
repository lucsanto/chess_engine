package chess

func (g *Game) validateKnightMove(move Move) error {
	rowDifference := abs(move.To.Row - move.From.Row)
	colDifference := abs(move.To.Col - move.From.Col)

	if rowDifference == 2 && colDifference == 1 {
		return nil
	}

	if rowDifference == 1 && colDifference == 2 {
		return nil
	}

	return ErrInvalidMove
}

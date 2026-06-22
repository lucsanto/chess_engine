package chess

func (g *Game) validateBishopMove(move Move) error {
	rowDifference := abs(move.To.Row - move.From.Row)
	colDifference := abs(move.To.Col - move.From.Col)
	if rowDifference == 0 || rowDifference != colDifference {
		return ErrInvalidMove
	}

	rowStep := 1
	if move.To.Row < move.From.Row {
		rowStep = -1
	}
	colStep := 1
	if move.To.Col < move.From.Col {
		colStep = -1
	}

	currentRow := move.From.Row + rowStep
	currentCol := move.From.Col + colStep
	for currentRow != move.To.Row || currentCol != move.To.Col {
		if g.Board.PieceAt(Position{Row: currentRow, Col: currentCol}) != nil {
			return ErrInvalidMove
		}
		currentRow += rowStep
		currentCol += colStep
	}
	return nil
}

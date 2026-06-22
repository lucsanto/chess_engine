package chess

func (g *Game) validateRookMove(move Move) error {
	if move.From.Row == move.To.Row &&
		move.From.Col == move.To.Col {
		return ErrInvalidMove
	}

	if move.From.Row != move.To.Row &&
		move.From.Col != move.To.Col {
		return ErrInvalidMove
	}

	rowStep := 1
	if move.To.Row < move.From.Row {
		rowStep = -1
	} else if move.To.Row == move.From.Row {
		rowStep = 0
	}

	colStep := 1
	if move.To.Col < move.From.Col {
		colStep = -1
	} else if move.To.Col == move.From.Col {
		colStep = 0
	}

	currentRow := move.From.Row + rowStep
	currentCol := move.From.Col + colStep

	for currentRow != move.To.Row ||
		currentCol != move.To.Col {

		currentPosition := Position{
			Row: currentRow,
			Col: currentCol,
		}

		if g.Board.PieceAt(currentPosition) != nil {
			return ErrInvalidMove
		}

		currentRow += rowStep
		currentCol += colStep
	}

	return nil
}

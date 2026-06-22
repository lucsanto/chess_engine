package chess

func abs(number int) int {
	if number < 0 {
		return -number
	}
	return number
}

func (g *Game) validatePawnMove(piece *Piece, move Move) (*Position, error) {
	direction := -1
	startRow := 6

	if piece.Color == Black {
		direction = 1
		startRow = 1
	}

	rowDifference := move.To.Row - move.From.Row
	colDifference := abs(move.To.Col - move.From.Col)
	destinationPiece := g.Board.PieceAt(move.To)

	if colDifference == 0 && rowDifference == direction {
		if destinationPiece != nil {
			return nil, ErrInvalidMove
		}
		return nil, nil
	}

	if colDifference == 0 &&
		rowDifference == 2*direction &&
		move.From.Row == startRow {
		if destinationPiece != nil {
			return nil, ErrInvalidMove
		}

		middlePosition := Position{
			Row: move.From.Row + direction,
			Col: move.From.Col,
		}
		if g.Board.PieceAt(middlePosition) != nil {
			return nil, ErrInvalidMove
		}
		return nil, nil
	}

	if colDifference == 1 && rowDifference == direction {
		if destinationPiece != nil {
			if destinationPiece.Color == piece.Color {
				return nil, ErrOwnPiece
			}
			return nil, nil
		}

		if g.EnPassantTarget == nil || !move.To.Equals(*g.EnPassantTarget) {
			return nil, ErrInvalidMove
		}

		capturedPosition := Position{
			Row: move.From.Row,
			Col: move.To.Col,
		}
		capturedPiece := g.Board.PieceAt(capturedPosition)
		if capturedPiece == nil ||
			capturedPiece.Type != Pawn ||
			capturedPiece.Color == piece.Color {
			return nil, ErrInvalidMove
		}
		return &capturedPosition, nil
	}

	return nil, ErrInvalidMove
}

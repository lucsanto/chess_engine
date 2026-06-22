package chess

func (g *Game) validateQueenMove(move Move) error {
	sameRow := move.From.Row == move.To.Row
	sameCol := move.From.Col == move.To.Col

	rowDifference := abs(move.To.Row - move.From.Row)
	colDifference := abs(move.To.Col - move.From.Col)

	isRookMovement := sameRow || sameCol
	isBishopMovement := rowDifference == colDifference

	if isRookMovement {
		return g.validateRookMove(move)
	}

	if isBishopMovement {
		return g.validateBishopMove(move)
	}

	return ErrInvalidMove
}

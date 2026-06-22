package chess

func (g *Game) validateCastling(king *Piece, move Move) error {
	if king.Type != King || king.HasMoved {
		return ErrInvalidMove
	}

	expectedRow := 7
	if king.Color == Black {
		expectedRow = 0
	}

	if move.From != (Position{Row: expectedRow, Col: 4}) ||
		move.To.Row != expectedRow ||
		(move.To.Col != 2 && move.To.Col != 6) {
		return ErrInvalidMove
	}

	rookCol := 0
	betweenCols := []int{1, 2, 3}
	kingPathCols := []int{4, 3, 2}
	if move.To.Col == 6 {
		rookCol = 7
		betweenCols = []int{5, 6}
		kingPathCols = []int{4, 5, 6}
	}

	rook := g.Board.PieceAt(Position{Row: expectedRow, Col: rookCol})
	if rook == nil || rook.Type != Rook || rook.Color != king.Color || rook.HasMoved {
		return ErrInvalidMove
	}

	for _, col := range betweenCols {
		if g.Board.PieceAt(Position{Row: expectedRow, Col: col}) != nil {
			return ErrInvalidMove
		}
	}

	opponent := oppositeColor(king.Color)
	for _, col := range kingPathCols {
		if g.IsSquareAttacked(Position{Row: expectedRow, Col: col}, opponent) {
			return ErrInvalidMove
		}
	}

	return nil
}

func (g *Game) executeCastling(king *Piece, move Move) error {
	row := move.From.Row
	rookFrom := Position{Row: row, Col: 0}
	rookTo := Position{Row: row, Col: 3}
	if move.To.Col == 6 {
		rookFrom = Position{Row: row, Col: 7}
		rookTo = Position{Row: row, Col: 5}
	}

	rook := g.Board.PieceAt(rookFrom)
	if rook == nil {
		return ErrInvalidMove
	}

	g.Board.SetPiece(move.To, king)
	g.Board.SetPiece(move.From, nil)
	g.Board.SetPiece(rookTo, rook)
	g.Board.SetPiece(rookFrom, nil)
	king.HasMoved = true
	rook.HasMoved = true
	return nil
}

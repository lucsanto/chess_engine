package chess

func oppositeColor(color Color) Color {
	if color == White {
		return Black
	}
	return White
}

func (g *Game) IsSquareAttacked(position Position, byColor Color) bool {
	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			from := Position{Row: row, Col: col}
			piece := g.Board.PieceAt(from)
			if piece == nil || piece.Color != byColor {
				continue
			}
			if g.pieceAttacksSquare(piece, from, position) {
				return true
			}
		}
	}
	return false
}

func (g *Game) pieceAttacksSquare(piece *Piece, from, to Position) bool {
	rowDiff := to.Row - from.Row
	colDiff := to.Col - from.Col
	absRow := abs(rowDiff)
	absCol := abs(colDiff)

	switch piece.Type {
	case Pawn:
		direction := -1
		if piece.Color == Black {
			direction = 1
		}
		return rowDiff == direction && absCol == 1
	case Knight:
		return (absRow == 2 && absCol == 1) || (absRow == 1 && absCol == 2)
	case King:
		return absRow <= 1 && absCol <= 1 && (absRow != 0 || absCol != 0)
	case Bishop:
		return absRow == absCol && absRow > 0 && g.isPathClear(from, to)
	case Rook:
		return ((from.Row == to.Row) != (from.Col == to.Col)) && g.isPathClear(from, to)
	case Queen:
		isDiagonal := absRow == absCol && absRow > 0
		isStraight := (from.Row == to.Row) != (from.Col == to.Col)
		return (isDiagonal || isStraight) && g.isPathClear(from, to)
	default:
		return false
	}
}

func (g *Game) isPathClear(from, to Position) bool {
	rowStep := sign(to.Row - from.Row)
	colStep := sign(to.Col - from.Col)
	row := from.Row + rowStep
	col := from.Col + colStep

	for row != to.Row || col != to.Col {
		if g.Board.PieceAt(Position{Row: row, Col: col}) != nil {
			return false
		}
		row += rowStep
		col += colStep
	}
	return true
}

func sign(number int) int {
	if number < 0 {
		return -1
	}
	if number > 0 {
		return 1
	}
	return 0
}

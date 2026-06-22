package chess

func (g *Game) FindKing(color Color) (Position, bool) {
	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			position := Position{Row: row, Col: col}
			piece := g.Board.PieceAt(position)
			if piece != nil && piece.Type == King && piece.Color == color {
				return position, true
			}
		}
	}
	return Position{}, false
}

func (g *Game) IsInCheck(color Color) bool {
	kingPosition, found := g.FindKing(color)
	if !found {
		return false
	}
	return g.IsSquareAttacked(kingPosition, oppositeColor(color))
}

func (g *Game) HasAnyLegalMove(color Color) bool {
	for fromRow := 0; fromRow < 8; fromRow++ {
		for fromCol := 0; fromCol < 8; fromCol++ {
			from := Position{Row: fromRow, Col: fromCol}
			piece := g.Board.PieceAt(from)
			if piece == nil || piece.Color != color {
				continue
			}

			for toRow := 0; toRow < 8; toRow++ {
				for toCol := 0; toCol < 8; toCol++ {
					clone := g.Clone()
					clone.Turn = color
					move := Move{
						From: from,
						To:   Position{Row: toRow, Col: toCol},
					}
					if clone.MovePiece(move) == nil {
						return true
					}
				}
			}
		}
	}
	return false
}

func (g *Game) IsCheckmate(color Color) bool {
	return g.IsInCheck(color) && !g.HasAnyLegalMove(color)
}

func (g *Game) IsStalemate(color Color) bool {
	return !g.IsInCheck(color) && !g.HasAnyLegalMove(color)
}

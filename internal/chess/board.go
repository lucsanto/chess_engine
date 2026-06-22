package chess

type Board struct {
	Squares [8][8]*Piece
}

func NewBoard() Board {
	var board Board

	board.Squares[0][0] = &Piece{Type: Rook, Color: Black}
	board.Squares[0][1] = &Piece{Type: Knight, Color: Black}
	board.Squares[0][2] = &Piece{Type: Bishop, Color: Black}
	board.Squares[0][3] = &Piece{Type: Queen, Color: Black}
	board.Squares[0][4] = &Piece{Type: King, Color: Black}
	board.Squares[0][5] = &Piece{Type: Bishop, Color: Black}
	board.Squares[0][6] = &Piece{Type: Knight, Color: Black}
	board.Squares[0][7] = &Piece{Type: Rook, Color: Black}

	for col := 0; col < 8; col++ {
		board.Squares[1][col] = &Piece{Type: Pawn, Color: Black}
	}

	board.Squares[7][0] = &Piece{Type: Rook, Color: White}
	board.Squares[7][1] = &Piece{Type: Knight, Color: White}
	board.Squares[7][2] = &Piece{Type: Bishop, Color: White}
	board.Squares[7][3] = &Piece{Type: Queen, Color: White}
	board.Squares[7][4] = &Piece{Type: King, Color: White}
	board.Squares[7][5] = &Piece{Type: Bishop, Color: White}
	board.Squares[7][6] = &Piece{Type: Knight, Color: White}
	board.Squares[7][7] = &Piece{Type: Rook, Color: White}

	for col := 0; col < 8; col++ {
		board.Squares[6][col] = &Piece{Type: Pawn, Color: White}
	}

	return board
}

func (b *Board) PieceAt(position Position) *Piece {
	if !position.IsValid() {
		return nil
	}
	return b.Squares[position.Row][position.Col]
}

func (b *Board) SetPiece(position Position, piece *Piece) {
	if !position.IsValid() {
		return
	}
	b.Squares[position.Row][position.Col] = piece
}

func (b Board) Clone() Board {
	var clone Board
	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			if b.Squares[row][col] != nil {
				pieceCopy := *b.Squares[row][col]
				clone.Squares[row][col] = &pieceCopy
			}
		}
	}
	return clone
}

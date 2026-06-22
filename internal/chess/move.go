package chess

type Move struct {
	From      Position
	To        Position
	Promotion PieceType
}

type MoveRecord struct {
	Move      Move
	Piece     Piece
	Captured  *Piece
	EnPassant bool
	Castling  bool
	Promotion PieceType
}

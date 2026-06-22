package chess

type Game struct {
	Board           Board
	Turn            Color
	History         []MoveRecord
	EnPassantTarget *Position
}

func NewGame() *Game {
	return &Game{
		Board:   NewBoard(),
		Turn:    White,
		History: make([]MoveRecord, 0),
	}
}

func (g *Game) Clone() *Game {
	clone := &Game{
		Board:   g.Board.Clone(),
		Turn:    g.Turn,
		History: append([]MoveRecord(nil), g.History...),
	}
	if g.EnPassantTarget != nil {
		target := *g.EnPassantTarget
		clone.EnPassantTarget = &target
	}
	return clone
}

func (g *Game) restore(snapshot *Game) {
	g.Board = snapshot.Board
	g.Turn = snapshot.Turn
	g.History = snapshot.History
	g.EnPassantTarget = snapshot.EnPassantTarget
}

func (g *Game) switchTurn() {
	g.Turn = oppositeColor(g.Turn)
}

func (g *Game) MovePiece(move Move) error {
	if !move.From.IsValid() || !move.To.IsValid() {
		return ErrInvalidPosition
	}

	piece := g.Board.PieceAt(move.From)
	if piece == nil {
		return ErrNoPiece
	}
	if piece.Color != g.Turn {
		return ErrWrongTurn
	}

	destinationPiece := g.Board.PieceAt(move.To)
	if destinationPiece != nil {
		if destinationPiece.Color == piece.Color {
			return ErrOwnPiece
		}
		if destinationPiece.Type == King {
			return ErrCannotCaptureKing
		}
	}

	var enPassantCapturedPosition *Position
	var err error
	switch piece.Type {
	case Pawn:
		enPassantCapturedPosition, err = g.validatePawnMove(piece, move)
	case Bishop:
		err = g.validateBishopMove(move)
	case Knight:
		err = g.validateKnightMove(move)
	case Rook:
		err = g.validateRookMove(move)
	case Queen:
		err = g.validateQueenMove(move)
	case King:
		err = g.validateKingMove(piece, move)
	default:
		return ErrInvalidMove
	}
	if err != nil {
		return err
	}

	snapshot := g.Clone()
	movingPiece := *piece
	isCastling := piece.Type == King &&
		move.From.Row == move.To.Row &&
		abs(move.To.Col-move.From.Col) == 2
	isEnPassant := enPassantCapturedPosition != nil

	var capturedPiece *Piece
	if isEnPassant {
		capturedPiece = copyPiece(g.Board.PieceAt(*enPassantCapturedPosition))
		g.Board.SetPiece(*enPassantCapturedPosition, nil)
	} else {
		capturedPiece = copyPiece(destinationPiece)
	}

	if isCastling {
		if err := g.executeCastling(piece, move); err != nil {
			g.restore(snapshot)
			return err
		}
	} else {
		g.Board.SetPiece(move.To, piece)
		g.Board.SetPiece(move.From, nil)
		piece.HasMoved = true
	}

	promotion, err := g.applyPromotion(piece, move)
	if err != nil {
		g.restore(snapshot)
		return err
	}

	if g.IsInCheck(movingPiece.Color) {
		g.restore(snapshot)
		return ErrKingInCheck
	}

	g.EnPassantTarget = nil
	if movingPiece.Type == Pawn && abs(move.To.Row-move.From.Row) == 2 {
		target := Position{
			Row: (move.From.Row + move.To.Row) / 2,
			Col: move.From.Col,
		}
		g.EnPassantTarget = &target
	}

	g.History = append(g.History, MoveRecord{
		Move:      move,
		Piece:     movingPiece,
		Captured:  capturedPiece,
		EnPassant: isEnPassant,
		Castling:  isCastling,
		Promotion: promotion,
	})
	g.switchTurn()
	return nil
}

func (g *Game) applyPromotion(piece *Piece, move Move) (PieceType, error) {
	if piece.Type != Pawn || (move.To.Row != 0 && move.To.Row != 7) {
		return "", nil
	}

	promotion := move.Promotion
	if promotion == "" {
		promotion = Queen
	}
	if promotion != Queen && promotion != Rook && promotion != Bishop && promotion != Knight {
		return "", ErrInvalidPromotion
	}
	piece.Type = promotion
	return promotion, nil
}

func copyPiece(piece *Piece) *Piece {
	if piece == nil {
		return nil
	}
	pieceCopy := *piece
	return &pieceCopy
}

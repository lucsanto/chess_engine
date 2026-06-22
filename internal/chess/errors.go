package chess

import "errors"

var (
	ErrInvalidPosition   = errors.New("invalid board position")
	ErrNoPiece           = errors.New("no piece exists on the source square")
	ErrWrongTurn         = errors.New("the selected piece does not belong to the side to move")
	ErrOwnPiece          = errors.New("a piece cannot capture another piece of the same color")
	ErrInvalidMove       = errors.New("illegal move")
	ErrKingInCheck       = errors.New("the move leaves the moving side's king in check")
	ErrCannotCaptureKing = errors.New("the opposing king cannot be captured")
	ErrInvalidPromotion  = errors.New("invalid promotion piece")
)

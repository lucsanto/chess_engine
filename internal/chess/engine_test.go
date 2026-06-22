package chess

import "testing"

func TestPawnPromotesToQueenByDefault(t *testing.T) {
	game := &Game{Board: Board{}, Turn: White}
	game.Board.SetPiece(testPosition(t, "a7"), &Piece{Type: Pawn, Color: White})
	game.Board.SetPiece(testPosition(t, "h8"), &Piece{Type: King, Color: Black})
	game.Board.SetPiece(testPosition(t, "h1"), &Piece{Type: King, Color: White})

	if err := game.MovePiece(Move{From: testPosition(t, "a7"), To: testPosition(t, "a8")}); err != nil {
		t.Fatalf("expected promotion to be legal: %v", err)
	}
	piece := game.Board.PieceAt(testPosition(t, "a8"))
	if piece == nil || piece.Type != Queen {
		t.Fatal("expected a queen on a8 after promotion")
	}
}

func TestPawnPromotesToKnight(t *testing.T) {
	game := &Game{Board: Board{}, Turn: White}
	game.Board.SetPiece(testPosition(t, "a7"), &Piece{Type: Pawn, Color: White})
	game.Board.SetPiece(testPosition(t, "h8"), &Piece{Type: King, Color: Black})
	game.Board.SetPiece(testPosition(t, "h1"), &Piece{Type: King, Color: White})

	move := Move{From: testPosition(t, "a7"), To: testPosition(t, "a8"), Promotion: Knight}
	if err := game.MovePiece(move); err != nil {
		t.Fatalf("expected promotion to be legal: %v", err)
	}
	if game.Board.PieceAt(testPosition(t, "a8")).Type != Knight {
		t.Fatal("expected a knight on a8 after promotion")
	}
}

func TestMoveCannotLeaveOwnKingInCheck(t *testing.T) {
	game := &Game{Board: Board{}, Turn: White}
	game.Board.SetPiece(testPosition(t, "e1"), &Piece{Type: King, Color: White})
	game.Board.SetPiece(testPosition(t, "e2"), &Piece{Type: Rook, Color: White})
	game.Board.SetPiece(testPosition(t, "e8"), &Piece{Type: Rook, Color: Black})
	game.Board.SetPiece(testPosition(t, "a8"), &Piece{Type: King, Color: Black})

	err := game.MovePiece(Move{From: testPosition(t, "e2"), To: testPosition(t, "f2")})
	if err != ErrKingInCheck {
		t.Fatalf("expected ErrKingInCheck, got %v", err)
	}
	if game.Board.PieceAt(testPosition(t, "e2")) == nil {
		t.Fatal("expected the board state to be restored after rejecting the move")
	}
}

func TestKingCannotMoveIntoCheck(t *testing.T) {
	game := &Game{Board: Board{}, Turn: White}
	game.Board.SetPiece(testPosition(t, "e1"), &Piece{Type: King, Color: White})
	game.Board.SetPiece(testPosition(t, "e8"), &Piece{Type: Rook, Color: Black})
	game.Board.SetPiece(testPosition(t, "a8"), &Piece{Type: King, Color: Black})

	err := game.MovePiece(Move{From: testPosition(t, "e1"), To: testPosition(t, "e2")})
	if err != ErrKingInCheck {
		t.Fatalf("expected ErrKingInCheck, got %v", err)
	}
}

func TestFoolsMateIsCheckmate(t *testing.T) {
	game := NewGame()
	moves := []Move{
		{From: testPosition(t, "f2"), To: testPosition(t, "f3")},
		{From: testPosition(t, "e7"), To: testPosition(t, "e5")},
		{From: testPosition(t, "g2"), To: testPosition(t, "g4")},
		{From: testPosition(t, "d8"), To: testPosition(t, "h4")},
	}
	for _, move := range moves {
		if err := game.MovePiece(move); err != nil {
			t.Fatalf("lance falhou: %v", err)
		}
	}
	if !game.IsCheckmate(White) {
		t.Fatal("expected White to be checkmated")
	}
}

func TestKnownStalematePosition(t *testing.T) {
	game := &Game{Board: Board{}, Turn: Black}
	game.Board.SetPiece(testPosition(t, "a8"), &Piece{Type: King, Color: Black})
	game.Board.SetPiece(testPosition(t, "c6"), &Piece{Type: King, Color: White})
	game.Board.SetPiece(testPosition(t, "b6"), &Piece{Type: Queen, Color: White})

	if !game.IsStalemate(Black) {
		t.Fatal("expected Black to be stalemated")
	}
}

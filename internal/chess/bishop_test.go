package chess

import "testing"

func TestBishopMovesDiagonally(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "c1"),
		&Piece{
			Type:  Bishop,
			Color: White,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "c1"),
		To:   testPosition(t, "g5"),
	})

	if err != nil {
		t.Fatalf("expected the move to be legal: %v", err)
	}

	if game.Board.PieceAt(testPosition(t, "c1")) != nil {
		t.Fatal("expected c1 to be empty after the move")
	}

	piece := game.Board.PieceAt(testPosition(t, "g5"))

	if piece == nil {
		t.Fatal("expected a bishop on g5")
	}

	if piece.Type != Bishop || piece.Color != White {
		t.Fatal("expected a white bishop on g5")
	}
}
func TestBishopCannotJumpOverPiece(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "c1"),
		&Piece{
			Type:  Bishop,
			Color: White,
		},
	)

	game.Board.SetPiece(
		testPosition(t, "e3"),
		&Piece{
			Type:  Pawn,
			Color: Black,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "c1"),
		To:   testPosition(t, "g5"),
	})

	if err == nil {
		t.Fatal("expected the bishop move to be rejected because the path is blocked")
	}
}
func TestBishopCannotMoveStraight(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "c1"),
		&Piece{
			Type:  Bishop,
			Color: White,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "c1"),
		To:   testPosition(t, "c5"),
	})

	if err == nil {
		t.Fatal("expected the bishop's orthogonal move to be rejected")
	}
}

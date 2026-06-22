package chess

import "testing"

func TestKnightMovesTwoRowsAndOneColumn(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "b1"),
		&Piece{
			Type:  Knight,
			Color: White,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "b1"),
		To:   testPosition(t, "c3"),
	})

	if err != nil {
		t.Fatalf("expected the knight move to be legal: %v", err)
	}

	if game.Board.PieceAt(testPosition(t, "b1")) != nil {
		t.Fatal("expected b1 to be empty after the move")
	}

	piece := game.Board.PieceAt(testPosition(t, "c3"))

	if piece == nil {
		t.Fatal("expected a knight on c3")
	}

	if piece.Type != Knight || piece.Color != White {
		t.Fatal("expected a white knight on c3")
	}
}

func TestKnightMovesOneRowAndTwoColumns(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "b1"),
		&Piece{
			Type:  Knight,
			Color: White,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "b1"),
		To:   testPosition(t, "d2"),
	})

	if err != nil {
		t.Fatalf("expected the knight move to be legal: %v", err)
	}

	piece := game.Board.PieceAt(testPosition(t, "d2"))

	if piece == nil {
		t.Fatal("expected a knight on d2")
	}

	if piece.Type != Knight || piece.Color != White {
		t.Fatal("expected a white knight on d2")
	}
}

func TestKnightCannotMoveStraight(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "b1"),
		&Piece{
			Type:  Knight,
			Color: White,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "b1"),
		To:   testPosition(t, "b3"),
	})

	if err == nil {
		t.Fatal("expected the knight's straight move to be rejected")
	}
}

func TestKnightCannotMoveDiagonally(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "b1"),
		&Piece{
			Type:  Knight,
			Color: White,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "b1"),
		To:   testPosition(t, "c2"),
	})

	if err == nil {
		t.Fatal("expected the knight's diagonal move to be rejected")
	}
}

func TestKnightCanJumpOverPieces(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "b1"),
		&Piece{
			Type:  Knight,
			Color: White,
		},
	)

	game.Board.SetPiece(
		testPosition(t, "b2"),
		&Piece{
			Type:  Pawn,
			Color: White,
		},
	)

	game.Board.SetPiece(
		testPosition(t, "c2"),
		&Piece{
			Type:  Pawn,
			Color: White,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "b1"),
		To:   testPosition(t, "c3"),
	})

	if err != nil {
		t.Fatalf("expected the knight to jump over intervening pieces: %v", err)
	}
}

func TestKnightCapturesOpponentPiece(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "b1"),
		&Piece{
			Type:  Knight,
			Color: White,
		},
	)

	game.Board.SetPiece(
		testPosition(t, "c3"),
		&Piece{
			Type:  Pawn,
			Color: Black,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "b1"),
		To:   testPosition(t, "c3"),
	})

	if err != nil {
		t.Fatalf("expected the capture to be legal: %v", err)
	}

	piece := game.Board.PieceAt(testPosition(t, "c3"))

	if piece == nil {
		t.Fatal("expected a knight on c3")
	}

	if piece.Type != Knight || piece.Color != White {
		t.Fatal("expected a white knight on c3")
	}

	if len(game.History) != 1 {
		t.Fatalf(
			"expected one move record, got %d",
			len(game.History),
		)
	}

	if game.History[0].Captured == nil {
		t.Fatal("expected move history to record the captured piece")
	}

	if game.History[0].Captured.Type != Pawn ||
		game.History[0].Captured.Color != Black {
		t.Fatal("expected the captured piece to be a black pawn")
	}
}

func TestKnightCannotCaptureOwnPiece(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "b1"),
		&Piece{
			Type:  Knight,
			Color: White,
		},
	)

	game.Board.SetPiece(
		testPosition(t, "c3"),
		&Piece{
			Type:  Pawn,
			Color: White,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "b1"),
		To:   testPosition(t, "c3"),
	})

	if err == nil {
		t.Fatal("expected the knight capture of a friendly piece to be rejected")
	}
}

func TestKnightCannotStayInSamePosition(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "b1"),
		&Piece{
			Type:  Knight,
			Color: White,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "b1"),
		To:   testPosition(t, "b1"),
	})

	if err == nil {
		t.Fatal("expected a zero-distance knight move to be rejected")
	}
}

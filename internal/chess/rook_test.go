package chess

import "testing"

func TestRookMovesHorizontallyToTheRight(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "a4"),
		&Piece{
			Type:  Rook,
			Color: White,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "a4"),
		To:   testPosition(t, "f4"),
	})

	if err != nil {
		t.Fatalf("expected the horizontal move to be legal: %v", err)
	}

	if game.Board.PieceAt(testPosition(t, "a4")) != nil {
		t.Fatal("expected a4 to be empty after the move")
	}

	piece := game.Board.PieceAt(testPosition(t, "f4"))

	if piece == nil {
		t.Fatal("expected a rook on f4")
	}

	if piece.Type != Rook || piece.Color != White {
		t.Fatal("expected a white rook on f4")
	}
}

func TestRookMovesHorizontallyToTheLeft(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "f4"),
		&Piece{
			Type:  Rook,
			Color: White,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "f4"),
		To:   testPosition(t, "a4"),
	})

	if err != nil {
		t.Fatalf("expected the horizontal move to be legal: %v", err)
	}

	piece := game.Board.PieceAt(testPosition(t, "a4"))

	if piece == nil {
		t.Fatal("expected a rook on a4")
	}

	if piece.Type != Rook || piece.Color != White {
		t.Fatal("expected a white rook on a4")
	}
}

func TestRookMovesVerticallyUp(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "a1"),
		&Piece{
			Type:  Rook,
			Color: White,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "a1"),
		To:   testPosition(t, "a5"),
	})

	if err != nil {
		t.Fatalf("expected the vertical move to be legal: %v", err)
	}

	piece := game.Board.PieceAt(testPosition(t, "a5"))

	if piece == nil {
		t.Fatal("expected a rook on a5")
	}

	if piece.Type != Rook || piece.Color != White {
		t.Fatal("expected a white rook on a5")
	}
}

func TestRookMovesVerticallyDown(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    Black,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "a8"),
		&Piece{
			Type:  Rook,
			Color: Black,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "a8"),
		To:   testPosition(t, "a4"),
	})

	if err != nil {
		t.Fatalf("expected the vertical move to be legal: %v", err)
	}

	piece := game.Board.PieceAt(testPosition(t, "a4"))

	if piece == nil {
		t.Fatal("expected a rook on a4")
	}

	if piece.Type != Rook || piece.Color != Black {
		t.Fatal("expected a black rook on a4")
	}
}

func TestRookCannotMoveDiagonally(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "a1"),
		&Piece{
			Type:  Rook,
			Color: White,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "a1"),
		To:   testPosition(t, "c3"),
	})

	if err == nil {
		t.Fatal("expected the rook's diagonal move to be rejected")
	}
}

func TestRookCannotStayInSamePosition(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "a1"),
		&Piece{
			Type:  Rook,
			Color: White,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "a1"),
		To:   testPosition(t, "a1"),
	})

	if err == nil {
		t.Fatal("expected a zero-distance rook move to be rejected")
	}
}

func TestRookCannotJumpOverPieceHorizontally(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "a4"),
		&Piece{
			Type:  Rook,
			Color: White,
		},
	)

	game.Board.SetPiece(
		testPosition(t, "c4"),
		&Piece{
			Type:  Pawn,
			Color: Black,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "a4"),
		To:   testPosition(t, "f4"),
	})

	if err == nil {
		t.Fatal("expected the rook move to be rejected because the path is blocked")
	}
}

func TestRookCannotJumpOverPieceVertically(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "a1"),
		&Piece{
			Type:  Rook,
			Color: White,
		},
	)

	game.Board.SetPiece(
		testPosition(t, "a3"),
		&Piece{
			Type:  Pawn,
			Color: Black,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "a1"),
		To:   testPosition(t, "a5"),
	})

	if err == nil {
		t.Fatal("expected the rook move to be rejected because the path is blocked")
	}
}

func TestRookCapturesOpponentPiece(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "a1"),
		&Piece{
			Type:  Rook,
			Color: White,
		},
	)

	game.Board.SetPiece(
		testPosition(t, "a5"),
		&Piece{
			Type:  Pawn,
			Color: Black,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "a1"),
		To:   testPosition(t, "a5"),
	})

	if err != nil {
		t.Fatalf("expected the capture to be legal: %v", err)
	}

	piece := game.Board.PieceAt(testPosition(t, "a5"))

	if piece == nil {
		t.Fatal("expected a rook on a5")
	}

	if piece.Type != Rook || piece.Color != White {
		t.Fatal("expected a white rook on a5")
	}

	if len(game.History) != 1 {
		t.Fatalf(
			"expected one move record, got %d",
			len(game.History),
		)
	}

	if game.History[0].Captured == nil {
		t.Fatal("expected move history to retain the captured piece")
	}

	if game.History[0].Captured.Color != Black {
		t.Fatal("expected the captured piece to be black")
	}
}

func TestRookCannotCaptureOwnPiece(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "a1"),
		&Piece{
			Type:  Rook,
			Color: White,
		},
	)

	game.Board.SetPiece(
		testPosition(t, "a5"),
		&Piece{
			Type:  Pawn,
			Color: White,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "a1"),
		To:   testPosition(t, "a5"),
	})

	if err == nil {
		t.Fatal("expected the rook capture of a friendly piece to be rejected")
	}
}

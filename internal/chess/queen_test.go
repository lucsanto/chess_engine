package chess

import "testing"

func TestQueenMovesHorizontally(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "d4"),
		&Piece{
			Type:  Queen,
			Color: White,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "d4"),
		To:   testPosition(t, "h4"),
	})

	if err != nil {
		t.Fatalf("expected the horizontal move to be legal: %v", err)
	}

	if game.Board.PieceAt(testPosition(t, "d4")) != nil {
		t.Fatal("expected d4 to be empty after the move")
	}

	piece := game.Board.PieceAt(testPosition(t, "h4"))

	if piece == nil {
		t.Fatal("expected a queen on h4")
	}

	if piece.Type != Queen || piece.Color != White {
		t.Fatal("expected a white queen on h4")
	}
}

func TestQueenMovesVertically(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "d2"),
		&Piece{
			Type:  Queen,
			Color: White,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "d2"),
		To:   testPosition(t, "d7"),
	})

	if err != nil {
		t.Fatalf("expected the vertical move to be legal: %v", err)
	}

	piece := game.Board.PieceAt(testPosition(t, "d7"))

	if piece == nil {
		t.Fatal("expected a queen on d7")
	}

	if piece.Type != Queen || piece.Color != White {
		t.Fatal("expected a white queen on d7")
	}
}

func TestQueenMovesDiagonally(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "d4"),
		&Piece{
			Type:  Queen,
			Color: White,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "d4"),
		To:   testPosition(t, "g7"),
	})

	if err != nil {
		t.Fatalf("expected the diagonal move to be legal: %v", err)
	}

	piece := game.Board.PieceAt(testPosition(t, "g7"))

	if piece == nil {
		t.Fatal("expected a queen on g7")
	}

	if piece.Type != Queen || piece.Color != White {
		t.Fatal("expected a white queen on g7")
	}
}

func TestQueenCannotMakeIrregularMove(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "d4"),
		&Piece{
			Type:  Queen,
			Color: White,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "d4"),
		To:   testPosition(t, "e6"),
	})

	if err == nil {
		t.Fatal("expected the queen's non-linear move to be rejected")
	}
}

func TestQueenCannotStayInSamePosition(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "d4"),
		&Piece{
			Type:  Queen,
			Color: White,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "d4"),
		To:   testPosition(t, "d4"),
	})

	if err == nil {
		t.Fatal("expected a zero-distance queen move to be rejected")
	}
}

func TestQueenCannotJumpOverPieceHorizontally(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "a4"),
		&Piece{
			Type:  Queen,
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
		t.Fatal("expected the queen move to be rejected because the path is blocked")
	}
}

func TestQueenCannotJumpOverPieceDiagonally(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "c1"),
		&Piece{
			Type:  Queen,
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
		t.Fatal("expected the queen move to be rejected because the path is blocked na diagonal")
	}
}

func TestQueenCapturesOpponentPieceHorizontally(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "a4"),
		&Piece{
			Type:  Queen,
			Color: White,
		},
	)

	game.Board.SetPiece(
		testPosition(t, "f4"),
		&Piece{
			Type:  Rook,
			Color: Black,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "a4"),
		To:   testPosition(t, "f4"),
	})

	if err != nil {
		t.Fatalf("expected the capture to be legal: %v", err)
	}

	piece := game.Board.PieceAt(testPosition(t, "f4"))

	if piece == nil {
		t.Fatal("expected a queen on f4")
	}

	if piece.Type != Queen || piece.Color != White {
		t.Fatal("expected a white queen on f4")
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

	if game.History[0].Captured.Type != Rook ||
		game.History[0].Captured.Color != Black {
		t.Fatal("expected the captured piece to be a black rook")
	}
}

func TestQueenCapturesOpponentPieceDiagonally(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "c1"),
		&Piece{
			Type:  Queen,
			Color: White,
		},
	)

	game.Board.SetPiece(
		testPosition(t, "g5"),
		&Piece{
			Type:  Bishop,
			Color: Black,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "c1"),
		To:   testPosition(t, "g5"),
	})

	if err != nil {
		t.Fatalf("expected the diagonal capture to be legal: %v", err)
	}

	piece := game.Board.PieceAt(testPosition(t, "g5"))

	if piece == nil {
		t.Fatal("expected a queen on g5")
	}

	if piece.Type != Queen || piece.Color != White {
		t.Fatal("expected a white queen on g5")
	}

	lastMove := game.History[len(game.History)-1]

	if lastMove.Captured == nil {
		t.Fatal("expected move history to record the captured piece")
	}

	if lastMove.Captured.Type != Bishop ||
		lastMove.Captured.Color != Black {
		t.Fatal("expected the captured piece to be a black bishop")
	}
}

func TestQueenCannotCaptureOwnPiece(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "a4"),
		&Piece{
			Type:  Queen,
			Color: White,
		},
	)

	game.Board.SetPiece(
		testPosition(t, "f4"),
		&Piece{
			Type:  Rook,
			Color: White,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "a4"),
		To:   testPosition(t, "f4"),
	})

	if err == nil {
		t.Fatal("expected the queen capture of a friendly piece to be rejected")
	}
}

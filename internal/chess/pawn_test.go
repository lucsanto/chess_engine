package chess

import "testing"

func testPosition(t *testing.T, notation string) Position {
	t.Helper()

	position, err := ParsePosition(notation)

	if err != nil {
		t.Fatalf(
			"failed to parse square %q: %v",
			notation,
			err,
		)
	}

	return position
}

func executeMove(
	t *testing.T,
	game *Game,
	from string,
	to string,
) {
	t.Helper()

	err := game.MovePiece(Move{
		From: testPosition(t, from),
		To:   testPosition(t, to),
	})

	if err != nil {
		t.Fatalf(
			"move %s -> %s failed unexpectedly: %v",
			from,
			to,
			err,
		)
	}
}

func TestWhitePawnMovesOneSquare(t *testing.T) {
	game := NewGame()

	executeMove(t, game, "e2", "e3")

	if game.Board.PieceAt(testPosition(t, "e2")) != nil {
		t.Error("expected e2 to be empty after the move")
	}

	piece := game.Board.PieceAt(testPosition(t, "e3"))

	if piece == nil {
		t.Fatal("expected a piece on e3 after the move")
	}

	if piece.Type != Pawn {
		t.Errorf(
			"expected a pawn, got %s",
			piece.Type,
		)
	}

	if piece.Color != White {
		t.Errorf(
			"expected a white piece, got %s",
			piece.Color,
		)
	}

	if game.Turn != Black {
		t.Errorf(
			"expected Black to move, got %s",
			game.Turn,
		)
	}
}

func TestWhitePawnMovesTwoSquares(t *testing.T) {
	game := NewGame()

	executeMove(t, game, "e2", "e4")

	piece := game.Board.PieceAt(testPosition(t, "e4"))

	if piece == nil {
		t.Fatal("expected a piece on e4 after the move")
	}

	if piece.Type != Pawn || piece.Color != White {
		t.Fatal("expected a white pawn on e4")
	}

	if game.EnPassantTarget == nil {
		t.Fatal("expected an en passant target square")
	}

	expected := testPosition(t, "e3")

	if !game.EnPassantTarget.Equals(expected) {
		t.Errorf(
			"expected en passant target e3, got row %d and column %d",
			game.EnPassantTarget.Row,
			game.EnPassantTarget.Col,
		)
	}
}

func TestWhitePawnCannotMoveBackward(t *testing.T) {
	game := NewGame()

	from := testPosition(t, "e2")
	to := testPosition(t, "e1")

	err := game.MovePiece(Move{
		From: from,
		To:   to,
	})

	if err == nil {
		t.Fatal("expected backward pawn movement to be rejected")
	}
}

func TestPawnCannotMoveToOccupiedSquare(t *testing.T) {
	game := NewGame()

	game.Board.SetPiece(
		testPosition(t, "e3"),
		&Piece{
			Type:  Pawn,
			Color: Black,
		},
	)

	err := game.MovePiece(Move{
		From: testPosition(t, "e2"),
		To:   testPosition(t, "e3"),
	})

	if err == nil {
		t.Fatal("expected the move to fail because e3 is occupied")
	}
}

func TestWhitePawnCapturesDiagonally(t *testing.T) {
	game := &Game{
		Board:   Board{},
		Turn:    White,
		History: []MoveRecord{},
	}

	game.Board.SetPiece(
		testPosition(t, "e4"),
		&Piece{
			Type:  Pawn,
			Color: White,
		},
	)

	game.Board.SetPiece(
		testPosition(t, "d5"),
		&Piece{
			Type:  Pawn,
			Color: Black,
		},
	)

	executeMove(t, game, "e4", "d5")

	piece := game.Board.PieceAt(testPosition(t, "d5"))

	if piece == nil {
		t.Fatal("expected a piece on d5 after the capture")
	}

	if piece.Color != White || piece.Type != Pawn {
		t.Fatal("expected a white pawn on d5")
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

	if game.History[0].Captured.Color != Black {
		t.Fatal("expected the captured piece to be black")
	}
}

func TestWhitePawnCapturesEnPassant(t *testing.T) {
	game := NewGame()

	executeMove(t, game, "e2", "e4")
	executeMove(t, game, "a7", "a6")
	executeMove(t, game, "e4", "e5")
	executeMove(t, game, "d7", "d5")
	executeMove(t, game, "e5", "d6")

	pieceAtD6 := game.Board.PieceAt(
		testPosition(t, "d6"),
	)

	if pieceAtD6 == nil {
		t.Fatal("expected a piece on d6 after en passant")
	}

	if pieceAtD6.Type != Pawn ||
		pieceAtD6.Color != White {
		t.Fatal("expected a white pawn on d6")
	}

	pieceAtD5 := game.Board.PieceAt(
		testPosition(t, "d5"),
	)

	if pieceAtD5 != nil {
		t.Fatal("expected d5 to be empty after en passant")
	}

	lastMove := game.History[len(game.History)-1]

	if !lastMove.EnPassant {
		t.Fatal("expected the latest move to be marked as en passant")
	}

	if lastMove.Captured == nil {
		t.Fatal("expected move history to retain the captured pawn")
	}

	if lastMove.Captured.Type != Pawn ||
		lastMove.Captured.Color != Black {
		t.Fatal("expected the captured piece to be a black pawn")
	}
}

func TestEnPassantExpiresAfterOneMove(t *testing.T) {
	game := NewGame()

	executeMove(t, game, "e2", "e4")
	executeMove(t, game, "a7", "a6")
	executeMove(t, game, "e4", "e5")
	executeMove(t, game, "d7", "d5")

	// White declines the en passant opportunity.
	executeMove(t, game, "a2", "a3")

	// Black makes a different move.
	executeMove(t, game, "a6", "a5")

	err := game.MovePiece(Move{
		From: testPosition(t, "e5"),
		To:   testPosition(t, "d6"),
	})

	if err == nil {
		t.Fatal("expected the en passant opportunity to expire after one move")
	}
}

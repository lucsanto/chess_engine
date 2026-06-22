package chess

import (
	"errors"
	"testing"
)

func TestParseAlgebraicPawnMove(t *testing.T) {
	game := NewGame()
	move, err := game.ParseAlgebraicMove("e4")
	if err != nil {
		t.Fatalf("expected e4 to be valid SAN: %v", err)
	}
	if !move.From.Equals(testPosition(t, "e2")) || !move.To.Equals(testPosition(t, "e4")) {
		t.Fatalf("expected e2-e4, got %+v", move)
	}
}

func TestParseAlgebraicKnightMove(t *testing.T) {
	game := NewGame()
	move, err := game.ParseAlgebraicMove("Nf3")
	if err != nil {
		t.Fatalf("expected Nf3 to be valid SAN: %v", err)
	}
	if !move.From.Equals(testPosition(t, "g1")) || !move.To.Equals(testPosition(t, "f3")) {
		t.Fatalf("expected g1-f3, got %+v", move)
	}
}

func TestParseAlgebraicPawnCapture(t *testing.T) {
	game := &Game{Board: Board{}, Turn: White}
	game.Board.SetPiece(testPosition(t, "e4"), &Piece{Type: Pawn, Color: White})
	game.Board.SetPiece(testPosition(t, "d5"), &Piece{Type: Pawn, Color: Black})

	move, err := game.ParseAlgebraicMove("exd5")
	if err != nil {
		t.Fatalf("expected exd5 to be valid SAN: %v", err)
	}
	if !move.From.Equals(testPosition(t, "e4")) || !move.To.Equals(testPosition(t, "d5")) {
		t.Fatalf("expected e4-d5, got %+v", move)
	}
}

func TestParseAlgebraicRejectsAmbiguousRookMove(t *testing.T) {
	game := &Game{Board: Board{}, Turn: White}
	game.Board.SetPiece(testPosition(t, "a1"), &Piece{Type: Rook, Color: White})
	game.Board.SetPiece(testPosition(t, "h1"), &Piece{Type: Rook, Color: White})

	_, err := game.ParseAlgebraicMove("Rd1")
	if !errors.Is(err, ErrAmbiguousNotation) {
		t.Fatalf("expected ErrAmbiguousNotation, got %v", err)
	}
}

func TestParseAlgebraicDisambiguatesRookByFile(t *testing.T) {
	game := &Game{Board: Board{}, Turn: White}
	game.Board.SetPiece(testPosition(t, "a1"), &Piece{Type: Rook, Color: White})
	game.Board.SetPiece(testPosition(t, "h1"), &Piece{Type: Rook, Color: White})

	move, err := game.ParseAlgebraicMove("Rad1")
	if err != nil {
		t.Fatalf("expected Rad1 to be valid SAN: %v", err)
	}
	if !move.From.Equals(testPosition(t, "a1")) {
		t.Fatalf("expected the rook from a1, got %+v", move.From)
	}
}

func TestParseAlgebraicDisambiguatesCaptureByFile(t *testing.T) {
	game := &Game{Board: Board{}, Turn: White}
	game.Board.SetPiece(testPosition(t, "a1"), &Piece{Type: Rook, Color: White})
	game.Board.SetPiece(testPosition(t, "h1"), &Piece{Type: Rook, Color: White})
	game.Board.SetPiece(testPosition(t, "d1"), &Piece{Type: Knight, Color: Black})

	move, err := game.ParseAlgebraicMove("Raxd1")
	if err != nil {
		t.Fatalf("expected Raxd1 to be valid SAN: %v", err)
	}
	if !move.From.Equals(testPosition(t, "a1")) || !move.To.Equals(testPosition(t, "d1")) {
		t.Fatalf("expected a1xd1, got %+v", move)
	}
}

func TestParseAlgebraicCastling(t *testing.T) {
	game := &Game{Board: Board{}, Turn: White}
	game.Board.SetPiece(testPosition(t, "e1"), &Piece{Type: King, Color: White})
	game.Board.SetPiece(testPosition(t, "h1"), &Piece{Type: Rook, Color: White})

	move, err := game.ParseAlgebraicMove("O-O")
	if err != nil {
		t.Fatalf("expected O-O to be valid SAN: %v", err)
	}
	if !move.From.Equals(testPosition(t, "e1")) || !move.To.Equals(testPosition(t, "g1")) {
		t.Fatalf("expected e1-g1, got %+v", move)
	}
}

func TestParseAlgebraicPromotion(t *testing.T) {
	game := &Game{Board: Board{}, Turn: White}
	game.Board.SetPiece(testPosition(t, "e7"), &Piece{Type: Pawn, Color: White})

	move, err := game.ParseAlgebraicMove("e8=Q")
	if err != nil {
		t.Fatalf("expected e8=Q to be valid SAN: %v", err)
	}
	if move.Promotion != Queen {
		t.Fatalf("expected promotion to Queen, got %s", move.Promotion)
	}
}

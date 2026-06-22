package chess

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrInvalidNotation   = errors.New("invalid algebraic notation")
	ErrAmbiguousNotation = errors.New("ambiguous algebraic notation")
)

func (g *Game) ParseAlgebraicMove(input string) (Move, error) {
	notation := normalizeAlgebraicNotation(input)
	if notation == "" {
		return Move{}, ErrInvalidNotation
	}

	if notation == "O-O" || notation == "O-O-O" {
		return g.parseCastlingNotation(notation)
	}

	promotion, notation, err := parsePromotion(notation)
	if err != nil {
		return Move{}, err
	}

	if len(notation) < 2 {
		return Move{}, ErrInvalidNotation
	}

	destinationText := notation[len(notation)-2:]
	destination, err := ParsePosition(destinationText)
	if err != nil {
		return Move{}, fmt.Errorf("%w: destination %q", ErrInvalidNotation, destinationText)
	}

	prefix := notation[:len(notation)-2]
	pieceType, prefix := parsePieceType(prefix)
	isCapture := strings.Contains(prefix, "x")

	if strings.Count(prefix, "x") > 1 {
		return Move{}, ErrInvalidNotation
	}
	prefix = strings.ReplaceAll(prefix, "x", "")

	fileHint, rankHint, err := parseDisambiguation(pieceType, prefix, isCapture)
	if err != nil {
		return Move{}, err
	}

	if pieceType != Pawn && promotion != "" {
		return Move{}, ErrInvalidPromotion
	}

	candidates := make([]Move, 0, 2)
	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			from := Position{Row: row, Col: col}
			piece := g.Board.PieceAt(from)
			if piece == nil || piece.Color != g.Turn || piece.Type != pieceType {
				continue
			}

			if fileHint != nil && from.Col != *fileHint {
				continue
			}
			if rankHint != nil && from.Row != *rankHint {
				continue
			}

			move := Move{
				From:      from,
				To:        destination,
				Promotion: promotion,
			}

			if g.moveIsCapture(move) != isCapture {
				continue
			}

			clone := g.Clone()
			if clone.MovePiece(move) == nil {
				candidates = append(candidates, move)
			}
		}
	}

	switch len(candidates) {
	case 0:
		return Move{}, fmt.Errorf("%w: no legal move matches %q", ErrInvalidNotation, input)
	case 1:
		return candidates[0], nil
	default:
		return Move{}, fmt.Errorf("%w: specify the origin file, rank, or square to disambiguate the move", ErrAmbiguousNotation)
	}
}

func normalizeAlgebraicNotation(input string) string {
	notation := strings.TrimSpace(input)
	notation = strings.ReplaceAll(notation, "0-0-0", "O-O-O")
	notation = strings.ReplaceAll(notation, "0-0", "O-O")
	notation = strings.TrimSuffix(notation, "e.p.")
	notation = strings.TrimSpace(notation)

	for len(notation) > 0 {
		last := notation[len(notation)-1]
		if last != '+' && last != '#' && last != '!' && last != '?' {
			break
		}
		notation = notation[:len(notation)-1]
	}

	return notation
}

func (g *Game) parseCastlingNotation(notation string) (Move, error) {
	row := 7
	if g.Turn == Black {
		row = 0
	}

	destinationCol := 6
	if notation == "O-O-O" {
		destinationCol = 2
	}

	move := Move{
		From: Position{Row: row, Col: 4},
		To:   Position{Row: row, Col: destinationCol},
	}

	clone := g.Clone()
	if err := clone.MovePiece(move); err != nil {
		return Move{}, fmt.Errorf("%w: %v", ErrInvalidNotation, err)
	}

	return move, nil
}

func parsePromotion(notation string) (PieceType, string, error) {
	index := strings.Index(notation, "=")
	if index == -1 {
		return "", notation, nil
	}

	if index != len(notation)-2 {
		return "", "", ErrInvalidNotation
	}

	promotion, ok := pieceTypeFromLetter(notation[index+1])
	if !ok || promotion == Pawn || promotion == King {
		return "", "", ErrInvalidPromotion
	}

	return promotion, notation[:index], nil
}

func parsePieceType(prefix string) (PieceType, string) {
	if prefix == "" {
		return Pawn, prefix
	}

	pieceType, ok := pieceTypeFromLetter(prefix[0])
	if !ok || pieceType == Pawn {
		return Pawn, prefix
	}

	return pieceType, prefix[1:]
}

func pieceTypeFromLetter(letter byte) (PieceType, bool) {
	switch letter {
	case 'K':
		return King, true
	case 'Q':
		return Queen, true
	case 'R':
		return Rook, true
	case 'B':
		return Bishop, true
	case 'N':
		return Knight, true
	case 'P':
		return Pawn, true
	default:
		return "", false
	}
}

func parseDisambiguation(
	pieceType PieceType,
	text string,
	isCapture bool,
) (*int, *int, error) {
	if pieceType == Pawn {
		if !isCapture && text != "" {
			return nil, nil, ErrInvalidNotation
		}
		if isCapture {
			if len(text) != 1 || text[0] < 'a' || text[0] > 'h' {
				return nil, nil, ErrInvalidNotation
			}
			file := int(text[0] - 'a')
			return &file, nil, nil
		}
		return nil, nil, nil
	}

	if len(text) > 2 {
		return nil, nil, ErrInvalidNotation
	}

	var fileHint *int
	var rankHint *int
	for index := 0; index < len(text); index++ {
		character := text[index]
		switch {
		case character >= 'a' && character <= 'h':
			if fileHint != nil {
				return nil, nil, ErrInvalidNotation
			}
			file := int(character - 'a')
			fileHint = &file
		case character >= '1' && character <= '8':
			if rankHint != nil {
				return nil, nil, ErrInvalidNotation
			}
			rank := 7 - int(character-'1')
			rankHint = &rank
		default:
			return nil, nil, ErrInvalidNotation
		}
	}

	return fileHint, rankHint, nil
}

func (g *Game) moveIsCapture(move Move) bool {
	if g.Board.PieceAt(move.To) != nil {
		return true
	}

	piece := g.Board.PieceAt(move.From)
	if piece == nil || piece.Type != Pawn || g.EnPassantTarget == nil {
		return false
	}

	return move.To.Equals(*g.EnPassantTarget) &&
		abs(move.To.Col-move.From.Col) == 1
}

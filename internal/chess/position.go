package chess

import (
	"errors"
	"strings"
)

type Position struct {
	Row int
	Col int
}

func (p Position) IsValid() bool {
	return p.Row >= 0 && p.Row < 8 &&
		p.Col >= 0 && p.Col < 8
}

func (p Position) Equals(other Position) bool {
	return p.Row == other.Row && p.Col == other.Col
}

func ParsePosition(notation string) (Position, error) {
	notation = strings.ToLower(strings.TrimSpace(notation))

	if len(notation) != 2 {
		return Position{}, errors.New(
			"a square must contain exactly two characters, such as e2",
		)
	}

	file := notation[0]
	rank := notation[1]

	if file < 'a' || file > 'h' {
		return Position{}, errors.New(
			"the file must be between a and h",
		)
	}

	if rank < '1' || rank > '8' {
		return Position{}, errors.New(
			"the rank must be between 1 and 8",
		)
	}

	return Position{
		Row: 7 - int(rank-'1'),
		Col: int(file - 'a'),
	}, nil
}

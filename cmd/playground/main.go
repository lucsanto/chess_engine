package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"iterative-chess/internal/chess"
)

func main() {
	game := chess.NewGame()
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Chess engine started")
	fmt.Println("Enter moves using Standard Algebraic Notation (SAN): e4, Nf3, Bxe6, Raxd1, O-O, e8=Q")
	fmt.Println("Type 'exit' to quit")

	for {
		printBoard(game.Board)

		if game.IsCheckmate(game.Turn) {
			fmt.Printf("\nCheckmate. %s wins.\n", oppositeTurn(game.Turn))
			return
		}
		if game.IsStalemate(game.Turn) {
			fmt.Println("\nDraw by stalemate.")
			return
		}

		fmt.Printf("\nTurn: %s", game.Turn)
		if game.IsInCheck(game.Turn) {
			fmt.Print(" — CHECK")
		}
		fmt.Print("\nMove: ")

		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Failed to read input:", err)
			return
		}

		input = strings.TrimSpace(input)
		if strings.EqualFold(input, "exit") {
			fmt.Println("Game terminated.")
			return
		}

		move, err := game.ParseAlgebraicMove(input)
		if err != nil {
			fmt.Println("Invalid notation or illegal move:", err)
			continue
		}

		if err := game.MovePiece(move); err != nil {
			fmt.Println("Illegal move:", err)
			continue
		}

		fmt.Printf("Move played: %s\n", input)
	}
}

func oppositeTurn(color chess.Color) chess.Color {
	if color == chess.White {
		return chess.Black
	}
	return chess.White
}

func pieceSymbol(piece *chess.Piece) string {
	symbols := map[chess.PieceType]string{
		chess.Pawn:   "p",
		chess.Rook:   "r",
		chess.Knight: "n",
		chess.Bishop: "b",
		chess.Queen:  "q",
		chess.King:   "k",
	}

	symbol := symbols[piece.Type]
	if piece.Color == chess.White {
		return strings.ToUpper(symbol)
	}
	return symbol
}

func printBoard(board chess.Board) {
	fmt.Println()
	for row := 0; row < 8; row++ {
		fmt.Printf("%d ", 8-row)
		for col := 0; col < 8; col++ {
			piece := board.Squares[row][col]
			if piece == nil {
				fmt.Print(". ")
				continue
			}
			fmt.Printf("%s ", pieceSymbol(piece))
		}
		fmt.Println()
	}
	fmt.Println("  a b c d e f g h")
}

package main

import (

	"fmt"
)

func main() {
	//var matrix [5][5]int

	/*5. matrix
	hasil6 := solveMatrix5(matrix)
	isplayMatrix(hasil6)*/

	fmt.Println() // Spasi

	/* 6. matrix
	hasil7 := solveMatrix6(matrix)
	displayMatrix(hasil7)*/

    // 7. hollow box
	var matrix8 [7][7]string
	matrix8 = solveSoal8(matrix8)
	displayMatrixString(matrix8)

	fmt.Println()

	// 8. hollow box
	var matrix9 [8][8]int 
	matrix9 = solveSoal9(matrix9)
	displayMatrixInt(matrix9)
}

// 5. matrix
func solveMatrix5(matrix [5][5]int) [5][5]int {
	for row := 0; row < 5; row++ {
		for col := 0; col < 5; col++ {		
			if row == col {
				matrix[row][col] = row + 1
			} else if col > row {
				matrix[row][col] = 10
			} else {
				matrix[row][col] = 20
			}
			
		}
	}
	return matrix
}

// 6. matrix
func solveMatrix6(matrix [5][5]int) [5][5]int {
	n := 5
	for row := 0; row < n; row++ {
		for col := 0; col < n; col++ {
			if row == col {
				matrix[row][col] = n - row
			} else if col > row {
				matrix[row][col] = 20
			} else {
				matrix[row][col] = 10
			}

		}
	}
	return matrix
}

// 7. hollow box
func solveSoal8(matrix [7][7]string) [7][7]string {
	for row := 0; row < 7; row++ {
		for col := 0; col < 7; col++ {
			if row == 0 || col == 0 || row == 6 || col == 6 {
				nilai := row + col
				matrix[row][col] = fmt.Sprintf("%d", nilai)
			} else {
				matrix[row][col] = " "
			}
			
		}
	}
	return matrix
}

// 8. hollow box
func solveSoal9(matrix [8][8]int) [8][8]int {
	n := 7
	for row := 0; row < n; row++ {
		for col := 0; col < n; col++ {
			val := row + col
			matrix[row][col] = val
			matrix[row][n] = matrix[row][n] + val
			matrix[n][col] = matrix[n][col] + val
			if row == col {
				matrix[n][n] = matrix[n][n] + val
			}
		}
	}
	return matrix
}

// display 5 & 6
func displayMatrix(matrix [5][5]int) {
	for row := 0; row < 5; row++ {
		for col := 0; col < 5; col++ {
			fmt.Printf("%4d", matrix[row][col])
		}
		fmt.Println()
	}
}

// Display 8
func displayMatrixString(matrix [7][7]string) {
	for row := 0; row < 7; row++ {
		for col := 0; col < 7; col++ {
			fmt.Printf("%3s", matrix[row][col])
		}
		fmt.Println()
	}
}

// Display 9
func displayMatrixInt(matrix [8][8]int) {
	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			fmt.Printf("%4d", matrix[row][col])
		}
		fmt.Println()
	}
}
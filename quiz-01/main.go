package main

import (
	"fmt"
	"strings"
)

func main() {
	//n := 9
	//findDivisor(n)
	//extraDigit(n)
	//triangleStar(n)
	//starTriangle(n)
	//piramid(n)
	//deretBerjajar(n)
	//deretSeling(n)

	/*fmt.Println("Is Palindrome 'Kasur ini rusak'? :", isPalindrome("Kasur ini rusak")) // True
	fmt.Println("Is Palindrome 'tamaT'?           :", isPalindrome("tamaT"))           // True
	fmt.Println("Is Palindrome 'Aku Usa'?         :", isPalindrome("Aku Usa"))         // False */

	/*fmt.Println("Balik 'ABCD'  :", reverse("ABCD"))
	fmt.Println("Balik 'tamaT' :", reverse("tamaT"))
	fmt.Println("Balik 'XYnb' :", reverse("bnYX"))*/

	/*fmt.Println("Cek '(())'    :", checkBraces("(())"))   // True
	fmt.Println("Cek '(()'     :", checkBraces("(()"))    // False
	fmt.Println("Cek ')( '     :", checkBraces(")("))     // False
	fmt.Println("Cek '((()))'  :", checkBraces("((()))")) // True */

	fmt.Println("Cek 121        :", isNumberPalindrome(121))        // true
	fmt.Println("Cek 2147447412 :", isNumberPalindrome(2147447412)) // true
	fmt.Println("Cek 333        :", isNumberPalindrome(333))        // true
	fmt.Println("Cek 110        :", isNumberPalindrome(110))        // false
	fmt.Println("Cek 11         :", isNumberPalindrome(11))         // true

}

// 1. h bilangan pembagi n number (6, 24, 7)
func findDivisor(n int) {
	for i := 1; i < n; i++ {
		if n%i == 0 {
			fmt.Printf("%d", i)
		}
	}
	fmt.Println()
}

//2. Extract bilangan integer dan print each number dipisahkan dengan space

func extraDigit(n int) {
	for n > 0 {
		lastNumber := n % 10
		fmt.Print(lastNumber, " ")
		n = n / 10
	}
	fmt.Println()
}

//3A. segitiga bintang

func triangleStar(n int) {
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if j < i {
				fmt.Print(" ")
			} else {
				fmt.Print("*")
			}

		}
		fmt.Println()
	}
}

//3B. segitiga bintang

func starTriangle(n int) {
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if j >= n-1-i {
				fmt.Print("*")
			} else {
				fmt.Print(" ")
			}

		}
		fmt.Println()
	}
}

//4. Piramid

func piramid(n int) {
	for i := n; i >= 1; i-- {
		for j := i; j >= 1; j-- {
			fmt.Printf("%d ", j)
		}
		for j := 2; j >= 1; j-- {
			fmt.Printf("%d ", j)
		}
		fmt.Println()
	}
}

// 5. Deret berjajar
func deretBerjajar(n int) {
	for i := 1; i <= n; i++ {
		for j := 1; j <= n; j++ {
			if j%2 != 0 {
				fmt.Printf("%d ", i)
			} else {
				fmt.Printf("%d ", (n+1)-i)
			}
		}
		fmt.Println()
	}

}

// 6. Deret selang seling
func deretSeling(n int) {
	for i := 1; i <= n; i++ {
		for j := 1; j <= n; j++ {
			if (i+j)%2 != 0 {
				fmt.Printf("%d ", j)
			} else {
				fmt.Printf("- ")
			}
		}
		fmt.Println()
	}

}

// 8. Palindrome
func isPalindrome(input string) bool {
	temp := strings.ToLower(input)
	temp = strings.ReplaceAll(temp, " ", " ")

	left := 0
	right := len(temp) - 1

	for left < right {
		if temp[left] != temp[right] {
			return false
		}
		left++
		right--
	}
	return true
}

// 9. Reverse String
func reverse(input string) string {

	var result string

	for i := len(input) - 1; i >= 0; i-- {
		result = result + string(input[i])
	}

	return result
}

// 10. Check Braces
func checkBraces(input string) bool {
	counter := 0 // Skor kita

	for i := 0; i < len(input); i++ {
		caracter := string(input[i])

		if caracter == "(" {
			counter++
		} else if caracter == ")" {
			counter--
		}

		if counter < 0 {
			return false
		}
	}

	if counter == 0 {
		return true
	} else {
		return false
	}
}

// 11. Palindrome Number
func isNumberPalindrome(n int) bool {

	original := n
	reverse := 0

	for n > 0 {
		digitTerakhir := n % 10
		reverse = (reverse * 10) + digitTerakhir
		n = n / 10
	}

	if original == reverse {
		return true
	} else {
		return false
	}
}

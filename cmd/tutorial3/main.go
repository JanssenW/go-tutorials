package main

import (
	"errors"
	"fmt"
	"strings"
)

func main() {
	var test string = "append"
	var err error = errors.New("Just Kiding")
	fmt.Printf("Hello is broken... %v ... te: %v", err, test)
	fmt.Println("")

	var myString = "résumé"
	//we can index string as well in arrays
	var indexed = myString[0]
	fmt.Printf("%v, %T\n", indexed, indexed) //%v get value of index position, %T get type of value in index

	fmt.Println("Iterate String")
	for i, v := range myString {
		fmt.Println(i, v) //index 2 is skipped because (é) use 2 bytes, and the loop get the 2 bytes and decode correclty
	}

	//Strings need to be represented as binary numbers um computer
	//Since some caracters need more bytes to be represented, we use UTF-8 because it allow variable length, therefore using appropriate bytes for character
	//SInce a string is an array of bytes, if we get the string length, we got the number of bytes needed to perform the string, and not the number of characters

	fmt.Printf("\nThe length of 'myString' is %v", len(myString))

	fmt.Println("\nRunes")
	//An easier way to deal with iterating and indexing string is to cast them ito an array of runes
	var myStringRune = []rune("résumé")
	var indexedRune = myStringRune[0]
	fmt.Printf("%v, %T\n", indexedRune, indexedRune)
	fmt.Println("Iterate StringRune")
	for i, v := range myStringRune {
		fmt.Println(i, v)
	}
	fmt.Printf("\nThe length of 'myStringRune' is %v\n", len(myStringRune))
	//Runes are Unicode point numbers which represents the character. Using single cotes define the string as Rune, like: var runeName = 'a'
	var runeDefine = 'a'
	fmt.Printf("\nRune Definition for ( a ): %v", runeDefine)

	var strSlice = []string{"H", "E", "h", "e", "Y"}
	var catStr = ""
	for i := range strSlice {
		catStr += strSlice[i] //String are immutable in Go, meaning I cannot modify them once created
		// therefore, concatenating a string and assigning it to a variable like in the line above, create a completly new string everytime, which is not efficent

	}
	fmt.Printf("\n%v", catStr)
	fmt.Printf("\nUsing String Builder")
	//to solve it we can use a package and create a string builder
	var strBuilder strings.Builder
	for i := range strSlice {
		strBuilder.WriteString(strSlice[i]) //Appends value to an internal array
	}
	var catStrBuilder = strBuilder.String() //turn array in a string
	fmt.Printf("\n%v", catStrBuilder)

}

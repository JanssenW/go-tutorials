package main // special package that tell to compiler look function entrypoint here
import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"unicode/utf8"
)

func main() {

	fmt.Println("Hello word")
	var intNum int //int int8 int16 int32 int64 --> specify bit (memory) used to store number - overflow error.
	//use uint to not need worry about it, however it just work for positive numbers
	fmt.Println(intNum)

	var floatNum float32
	//and float64, since float is used to store decimal numbers, in some cases the result from code can be different, use float64 to get more accurate number.
	fmt.Println(floatNum)

	//take care with memory, to define and RGB value as 134, for ex, is much better use a unit8 then an int32/64
	// its necessary understand var and number use in code.

	//Its not possible perform operations (* , + , - , / ) mixing number types (eg. float and int)
	//The workarround for this is convert int to float.
	var floatNum32 float32 = 10.1
	var intNum32 int32 = 2
	var result1 float32 = floatNum32 + float32(intNum32)
	fmt.Println(result1)

	// integer divison resuts in a integer value. to get divide remainder value use %
	var intNum1 int = 5
	var intNum2 int = 2
	//var operationString string = "result: " + intNum1 + "/" + intNum2
	//fmt.Println(intNum1)
	fmt.Println(intNum1 / intNum2)
	fmt.Println("remainder")
	fmt.Println(intNum1 % intNum2)

	var myString1 string = "Hi! Jump \nHere"
	//To initialize string use "" , double cotes does not allow me continue the string in next line
	//for "" use \n to break line
	fmt.Println(myString1)

	//To concatenate sting
	var myString2 string = "You need: " + myString1 + " " + "Well done!"
	fmt.Println(myString2)

	// the length of a string (using built in func) return the numbers of byte (Go use UTF-8 encoding)
	fmt.Println("leng of A and y")
	fmt.Println(len("A"))
	fmt.Println(len("y"))

	//to get the length of a string in the number of carachter import unicode
	fmt.Println("length (qtd caracthers) of: " + myString1)
	fmt.Println(utf8.RuneCountInString(myString1))

	//rune are actually data type in go and represent caracters
	var myRune rune = 'a'
	fmt.Println("myRune: ")
	fmt.Println(myRune)

	// that all about boolean.
	var myBoolean bool = false
	fmt.Println(myBoolean)

	//The default value for all number type defined are 0
	//The default for string is empty ''
	//The default for bool is false
	//The default value for error type is nil
	//Go infer the type if not specifies.

	//its possible to initialize multiples var at time
	//we also can ommit the var definition using :=, the type can also ommited, go will infer it
	var1, var2 := 1, 2
	fmt.Println(var1, var2)

	myVar := "text"
	fmt.Println(myVar)

	//its a best practicie alway define var type when the values is being returned by a function
	//because in this case, just looking I'm not sure about what the func returns

	// const are like var, everything aabpve applies to it, however, the const values CANNOT BET CHANGE
	//also, const always need to be initialized
	const myConst string = "const value"
	fmt.Println(myConst)

	//I can use it for define variable that should not be changed, a pi number
	const pi float32 = 3.1415
	fmt.Println(pi)

	//Function
	var printValue string = "Hey Hey"
	printMe(printValue)

	//return mult values and concatenate number in string - FINALY
	//It just works with Printf
	var val1, val2 int = returnMultValue(2, 4)
	fmt.Printf("This is val1 + 2 = %v and...\nThis is val2 + 2 = %v", val1, val2)

	//specify return type
	var numerator int32 = 10
	var denominator int32 = 5
	var result2, remainder, err = int32Division(numerator, denominator)

	//Using if statement
	fmt.Println("Using if STATEMENT")
	if err != nil {
		fmt.Println(err.Error()) //print error message
	} else if remainder == 0 {
		fmt.Printf("The result of the integer division is %v", result2)
	} else {
		fmt.Printf("The result of the integer division is %v with remainder %v", result2, remainder)
		fmt.Println("")
	}

	//using switch
	fmt.Println("Using SWITCH")
	switch {
	case err != nil:
		fmt.Println(err.Error())
		//BREAK - is implicity, its not necessary define it
	case remainder == 0:
		fmt.Printf("The result of the integer division is %v", result2)
	default:
		fmt.Printf("The result of the integer division is %v with remainder %v", result2, remainder)
		fmt.Println("")
	}

	//conditional switch statement the case will compare value with the remainder
	switch remainder {
	case 0:
		fmt.Printf("The division was exact")
	case 1, 2:
		fmt.Printf("The division was close")
	default:
		fmt.Printf("The division was not close")
	}

	fmt.Printf("Using Scanf - Input Name (string) and Bool user (true/false) and Int User")

	var nameUser string
	var boolUser bool
	var intUser int

	//need to pass pointers to the variables where you want to store the input. This is done using the & operator.
	// Its necessary define the right Format Specification. Since GO is Strongly Typed, if the input does not match the pointer size (variable type) we get erro. So:
	// Format Specifiers: %s is used for strings, %t for booleans, %d for integers, etc.

	fmt.Scanf("%s %t %d", &nameUser, &boolUser, &intUser)
	fmt.Printf("Name: %s Bool USer: %t Int User: %d", nameUser, boolUser, intUser)

	//USing reflect func to determine leteral, const and variable Type.
	literalType := reflect.TypeOf(42)
	fmt.Printf("Type of literal 42:", literalType)

	var myVar2 string = "Hi Hey Hello"
	varType2 := reflect.TypeOf(myVar2)
	fmt.Printf("Type of variable myVar: ", varType2)
	constType := reflect.TypeOf(pi)
	fmt.Print("Type of Constant PI: ", constType)

	var convI int = 70
	var convS string = "42"
	var convIerr error
	strI := strconv.Itoa(convI) // Using strconv package to convert Int <-> String type variables.
	//Itoa - convert INT to STRING, it return just 1 value, (the converted one)
	fmt.Printf(strI)

	intS, convIerr := strconv.Atoi(convS)
	// Atoi - convert STRING to INT, it return two values, the converted one, and a err (which will be nil if no error occurs)

	if convIerr != nil {
		fmt.Print("Error converting string to integer")
	} else {
		fmt.Println("Integer from string:", intS)
	}

	fmt.Println(sumVariadicNumbers(1, 2, 3))
	fmt.Println(sumVariadicNumbers(4, 5, 6))

}

func printMe(printValue string) {
	fmt.Println("value: " + printValue)

}

func int32Division(numerator int32, denominator int32) (int32, int32, error) {
	// if a function return an value, its necessary define it types
	// Go has a type (built in) for error

	var err error
	if denominator == 0 {
		err = errors.New("Cannot Divide by Zero")
		return 0, 0, err
	}
	var result int32 = numerator / denominator
	var remainder int32 = numerator % denominator
	return result, remainder, err

}

func returnMultValue(num1 int, num2 int) (int, int) {
	// return multiple values
	val1, val2 := num1+2, num2+2
	return val1, val2

}

func sumVariadicNumbers(numbers ...int) int { //all values receive are stored in the Slice numbers

	sum := 0
	println("Somando numeros")
	for _, value := range numbers {
		sum += value

	}
	return sum

}

package main

import (
	"errors"
	"fmt"
	"time"
)

func main() {
	var test string = "append"
	var err error = errors.New("Just Kiding")
	fmt.Println("Hello is broken... %v ... te: %v", err, test)
	fmt.Println("")

	// ARRAYS//
	//Fixed Length - The array length can't be change after initialized
	//Same type - defined when declaring array, the default values in array will be the default value of its type, for int32 = 0
	const arrLength int32 = 4 // Since the array length cannot be changed, to define value using variable, its necessary declarate as const
	var intArr [arrLength]int32

	//Indexable - we can acceess array position --> arr[0] (access value in index 0)
	fmt.Println(intArr[0])
	//fmt.Println(intArr[0:3]) //??????????

	//Changing Array index value
	intArr[0] = 123
	fmt.Println(intArr[0])

	//Contiguous in Memory
	//Since int32 take 4bytes of memorie and the array stores 4 elements, go allocates 16 bytes of continuous memory when the array is initialized
	//We can print the memory location of each element usin &array[index]
	fmt.Println("Array Index Memory Location")
	fmt.Println(&intArr[0])
	//the next eleement location in memory will be +4 (int32) since its how much each element of this type takes of memory

	// fmt recognize pointer to array, therefore returns array content it self, instead of memorry address ????
	fmt.Println(&intArr)

	// its possible initialize array like:
	var intArr2 [arrLength]int32 = [arrLength]int32{1, 2, 3} //its possible use shorthand arrayName := [arrSize]type{n,n2,n3...}, its also possible let go infer the size -use-> [...]

	fmt.Println(intArr2)
	// Go treat func passing input as values, which means it copy the array passed, so can be useful use pointer on that case
	// Go checks array size if affordable before iterate it
	//

	//SLICES - are just array with more functionalities.

	var intSlice []int32 = []int32{4, 5, 6} //length is being infered
	fmt.Println(intSlice)
	fmt.Printf("The length is %v with capacity %v", len(intSlice), cap(intSlice))
	fmt.Println("")

	fmt.Println("appending...")
	intSlice = append(intSlice, 7) //since arrays canot change length, and intSLice has 3 position, a new array were created when using append builtin func, store in a different memory location
	fmt.Printf("The length is %v with capacity %v", len(intSlice), cap(intSlice))
	fmt.Println(intSlice)

	//We can append an array to other, like:
	var intSLice2 []int32 = []int32{8, 9}
	fmt.Println("appending array")
	intSlice = append(intSlice, intSLice2...)
	fmt.Printf("%v \nThe length is %v with capacity %v", intSlice, len(intSlice), cap(intSlice))

	//We can define slice with make func, which define length and capacity of the array, like:
	var intSlice3 []int32 = make([]int32, 3, 8)
	fmt.Printf("%v \nThe length is %v with capacity %v", intSlice3, len(intSlice3), cap(intSlice3))
	fmt.Println("\nMAPS")
	//MAPS
	// its a data structure, {"key": "value"} pairs
	var myMap map[string]uint8 = make(map[string]uint8) // the keys are string types and values are uint8 type
	fmt.Println(myMap)

	var myMap2 = map[string]uint8{"Adam": 23, "Sah": 24}
	fmt.Println(myMap2["Adam"])
	// if try access key that does not exist, I will get the dafault type value, in this case 0 because of uint8
	//Be carefull, a map always return a value. An workarround is status of map. in this way we can verify if there were or not an value in the position

	var age, ok = myMap2["Jason"] //it will return tru or false in OK var, depending if the map position were initialized or not

	if ok {
		fmt.Printf("\nThe age is %v", age)
	} else {
		fmt.Println("Invalid Name")
	}

	// To delete a value from a map use the builtin func and pass map and value, like:
	delete(myMap2, "Sah")

	//We can iterate maps, arrays and slices.
	//Map
	fmt.Println("Map Loop")
	for name, age := range myMap2 {
		fmt.Printf("\nName: %v Age: %v", name, age) //when iterating a map no order is preserved
	}

	//Array
	fmt.Println("\nArray Loop")
	for i, j := range intArr2 {
		fmt.Printf("\nIndex: %v, Value: %v", i, j)
	}

	//Go does not have while loop, but we can implement it:
	fmt.Println("\nWhile Loop")
	var k int = 0
	for k < 10 {
		fmt.Print(k)
		k = k + 1

	}

	//its possible implement while ommiting the condition, in this case its necessary use break:
	fmt.Println("\nWhile Loop using break")
	var p int = 0
	for {
		if p >= 10 {
			break
		}
		fmt.Print(p)
		p = p + 1
	}

	fmt.Println("\nWhile Loop with Standart for")
	for u := 0; u < 10; u++ { //u-- (decrements by 1) | u += 10 (incremets by 10) | u *= 10 (multiply by 10) | u -= 10 (decrements by 10) | u /= 10 (divide by 10)
		fmt.Println(u)
	}

	fmt.Println("\nComparing Time\n")
	var n int = 1000000
	var testSlice = []int{}
	var testSlice2 = make([]int, 0, n)

	fmt.Printf("\nTotal time without preallocation: %v\n", timeLoop(testSlice, n))
	fmt.Printf("\nTotal time with preallocation: %v\n", timeLoop(testSlice2, n))

}

func timeLoop(slice []int, n int) time.Duration {
	var t0 = time.Now()
	for len(slice) < n {
		slice = append(slice, 1)
	}
	return time.Since(t0)
}

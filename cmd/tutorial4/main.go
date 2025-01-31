package main

import (
	"fmt"
)

type gasEngine struct { //define type (name) and set it as struct
	//strucs can hold mixed types in the form of fields
	kpg       uint8
	gallons   uint8
	ownerInfo owner //an struct can contan another struct
	machine   uint8
}

type owner struct {
	name string
	age  uint8
}

func (e gasEngine) milesLeft() uint8 {

	return e.gallons * e.kpg
}

func main() {
	fmt.Printf("Struct\n")
	var myEngine gasEngine = gasEngine{kpg: 10, gallons: 7, ownerInfo: owner{"Jans", 25}} //if ommit fileds, it is defined accordly the order
	myEngine.machine = 15                                                                 //Set value
	fmt.Println(myEngine.kpg, myEngine.gallons, myEngine.machine, myEngine.ownerInfo)     //if values were not defined, it take the default for uint8 (zero)

	//An anonymous struct need to be initialized when defined, and it cannot be reusable:
	fmt.Printf("Struct Anonymous\n")
	var myEngineAnonymous = struct {
		kpg     uint8
		gallons uint8
	}{25, 15}
	fmt.Println(myEngineAnonymous.kpg, myEngineAnonymous.gallons)

	fmt.Printf("\nFunction as Method of Struct\n")
	fmt.Printf("Total kilometers left in tank: %v\n", myEngine.milesLeft())
}

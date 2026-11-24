package jedlik

import "fmt"

func (car *Car) Drive() {
	if car != nil && car.battery >= car.batteryDrain {
		car.distance += car.speed
		car.battery -= car.batteryDrain
	}
}

func (car *Car) DisplayDistance() (distance string) {
	if car != nil {
		distance = fmt.Sprintf("Driven %d meters", car.distance)
	}
	return
}

// TODO: define the 'DisplayBattery() string' method
func (car *Car) DisplayBattery() (battery string) {
	if car != nil {
		battery = fmt.Sprintf("Battery at %0d%%", car.battery)
	}
	return
}

// TODO: define the 'CanFinish(trackDistance int) bool' method
func (car *Car) CanFinish(trackDistance int) (canFinish bool) {
	if car != nil {
		possibleDrives := car.battery / car.batteryDrain
		neededDrives := trackDistance / car.speed
		if trackDistance%car.speed != 0 {
			neededDrives += 1
		}
		canFinish = possibleDrives >= neededDrives
	}
	return
}

// Your first steps could be to read through the tasks, and create
// these functions with their correct parameter lists and return types.
// The function body only needs to contain `panic("")`.
//
// This will make the tests compile, but they will fail.
// You can then implement the function logic one by one and see
// an increasing number of tests passing as you implement more
// functionality.

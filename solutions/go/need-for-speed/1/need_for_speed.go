package speed

type Car struct {
    battery int
    batteryDrain int
    speed int
    distance int
}

func NewCar(speed, batteryDrain int) Car {
	return Car{
        batteryDrain : batteryDrain,
        speed : speed,
        battery : 100,
    }
}

type Track struct {
    distance int
}

func NewTrack(distance int) Track {
	return Track{
        distance : distance,
    }
}

func Drive(car Car) Car {
	if car.batteryDrain > car.battery {
        return car
    }

    car.battery -= car.batteryDrain
    car.distance += car.speed

    return car
}

// CanFinish checks if a car is able to finish a certain track.
func CanFinish(car Car, track Track) bool {
	times := car.battery / car.batteryDrain
    length := times * car.speed

    if length >= track.distance {
        return true
    }

    return false
}

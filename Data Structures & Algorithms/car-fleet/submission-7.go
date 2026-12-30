type Car struct{
	start int
	speed int
}

func carFleet(target int, position []int, speed []int) int {
	cars := make([]Car, 0)
	n := len(position)
	for i := 0; i < n; i++{
		cars = append(cars, Car{start: position[i], speed: speed[i]})
	}

	slices.SortFunc(cars, func(c1,c2 Car)int{return c1.start - c2.start})

	stack := make([]int, 0)
	for i, car := range cars{
		timeToDest := float64(target - car.start)/float64(car.speed)
		for len(stack) > 0 {
			topCar := cars[stack[len(stack)-1]]
			timeForTopCar := float64(target - topCar.start)/float64(topCar.speed)
			if timeToDest < timeForTopCar{break}
			stack = stack[:len(stack)-1]
		}
		stack = append(stack, i)
	}
	return len(stack)
}

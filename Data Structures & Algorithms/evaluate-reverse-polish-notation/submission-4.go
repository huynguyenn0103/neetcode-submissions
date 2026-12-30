func evalRPN(tokens []string) int {
	stack := make([]int, 0)
	for _, token := range tokens{
		val, isNum := strconv.Atoi(token)
		if isNum == nil {
			stack = append(stack, val)
		} else {
			num1 := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			num2 := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			var result int

			switch token{
				case "+":	
					result = num2 + num1
				case "-":
					result = num2 - num1
				case "*":
					result = num2 * num1
				case "/":
					result = num2 / num1
			}
			stack = append(stack, result)
		}
	}
	return stack[len(stack)-1]
}

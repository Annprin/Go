package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strings"
)

const length = 100
const epsilon = 1e-6

type stack struct {
	top   int
	items [length]float64
}

func isDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

func isLetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

func isOperator(r rune) bool {
	return r == '+' || r == '-' || r == '*' || r == '/'
}

func priority(r rune) int {
	switch r {
	case '+', '-':
		return 1
	case '*', '/':
		return 2
	default:
		return 0
	}
}

func intopost(infix string) string {
	var postfix strings.Builder
	st := make([]rune, 0)
	//st = append(st, '(')
	for _, r := range infix {
		if r == ' ' {
			continue
		}
		// if isDigit(r) || isLetter(r) {
		// 	postfix.WriteRune(r)
		if isDigit(r) || isLetter(r) {
			postfix.WriteRune(r)
		} else if r == '(' {
			st = append(st, r)
		} else if r == ')' {
			for len(st) > 0 && st[len(st)-1] != '(' {
				postfix.WriteRune(st[len(st)-1])
				st = st[:len(st)-1]
			}
			st = st[:len(st)-1]
		} else if isOperator(r) {
			for len(st) > 0 && priority(st[len(st)-1]) >= priority(r) {
				postfix.WriteRune(st[len(st)-1])
				st = st[:len(st)-1]
			}
			st = append(st, r)
		} else {
			fmt.Printf("Undefined character %c\n", r)
		}
	}
	for len(st) > 0 {
		postfix.WriteRune(st[len(st)-1])
		st = st[:len(st)-1]
	}
	return postfix.String()
}

func oper(symb rune, op1 float64, op2 float64) (float64, error) {
	switch symb {
	case '+':
		return op1 + op2, nil
	case '-':
		return op1 - op2, nil
	case '*':
		return op1 * op2, nil
	case '/':
		if math.Abs(op2) < epsilon {
			return 0.0, fmt.Errorf("Division by zero or too small a value")
		}
		return op1 / op2, nil
	default:
		return 0.0, nil
	}
}

func (s *stack) push(x float64) {
	s.items[s.top+1] = x
	s.top++
}

func (s *stack) pop() float64 {
	if s.top == -1 {
		return 0
	}
	s.top--
	return s.items[s.top+1]
}

func eva(postfix string) (float64, error) {
	var opndstk stack
	for _, r := range postfix {
		if isDigit(r) {
			opndstk.push(float64(r - '0'))
		} else if isOperator(r) {
			opnd2 := opndstk.pop()
			opnd1 := opndstk.pop()
			val, error := oper(r, opnd1, opnd2)
			if error != nil {
				return 0.0, error
			}
			opndstk.push(val)
		}
	}
	return opndstk.pop(), nil
}

func isValidExpression(infix string) error {
	// Проверка скобок
	openCount := 0
	for _, r := range infix {
		if r == '(' {
			openCount++
		} else if r == ')' {
			openCount--
			if openCount < 0 {
				return fmt.Errorf("the number of opening and closing brackets does not match!")
			}
		}
	}
	if openCount != 0 {
		return fmt.Errorf("the number of opening and closing brackets does not match!")
	}

	// Проверка на наличие некорректных символов
	for _, r := range infix {
		if !isDigit(r) && !isOperator(r) && r != '(' && r != ')' && r != ' ' {
			return fmt.Errorf("an unidentified character has been entered")
		}
	}

	return nil
}

func Calc(expression string) (float64, error) {
	err := isValidExpression(expression)
	if err != nil {
		return 0.0, err
	}
	postfix := intopost(expression)
	value, err := eva(postfix)
	if err != nil {
		return 0.0, err
	}
	return value, nil
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter infix: ")
	infix, _ := reader.ReadString('\n')
	infix = strings.TrimSpace(infix)
	value, error := Calc(infix)
	if error != nil {
		fmt.Printf("%v\n", error)
	} else {
		fmt.Printf("Value is: %.2f\n", value)
	}
}

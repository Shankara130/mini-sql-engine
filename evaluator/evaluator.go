package evaluator

import (
	"mini-sql-engine/ast"
	"strconv"
)

func Evaluate(expr ast.Expression, row map[string]string) bool {
	switch e := expr.(type) {

	case *ast.BinaryExpression:
		left := Evaluate(e.Left, row)
		right := Evaluate(e.Right, row)

		switch e.Operator {
		case "AND":
			return left && right
		case "OR":
			return left || right
		default:
			return false
		}

	case *ast.UnaryExpression:
		value := Evaluate(e.Expr, row)
		if e.Operator == "NOT" {
			return !value
		}
		return false

	case *ast.ComparisonExpression:
		return evaluateComparison(e, row)

	default:
		return false
	}
}

func evaluateComparison(e *ast.ComparisonExpression, row map[string]string) bool {
	leftValue := row[e.Column]

	literal, ok := e.Value.(*ast.Literal)
	if !ok {
		return false
	}

	rightValue := literal.Value.(string)

	// Try numeric comparison first
	leftNum, err1 := strconv.ParseFloat(leftValue, 64)
	rightNum, err2 := strconv.ParseFloat(rightValue, 64)

	if err1 == nil && err2 == nil {
		switch e.Operator {
		case "=":
			return leftNum == rightNum
		case ">":
			return leftNum > rightNum
		case "<":
			return leftNum < rightNum
		case ">=":
			return leftNum >= rightNum
		case "<=":
			return leftNum <= rightNum
		case "!=":
			return leftNum != rightNum
		}
	}

	// String comparison fallback
	switch e.Operator {
	case "=":
		return leftValue == rightValue
	case "!=":
		return leftValue != rightValue
	}

	return false
}

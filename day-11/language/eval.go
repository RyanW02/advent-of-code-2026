package language

import (
	"fmt"

	"github.com/RyanW02/advent-of-code-2026/day-011/language/ast"
	"github.com/RyanW02/advent-of-code-2026/day-011/language/lexer"
)

type Heap map[string]any

func Eval(node ast.Node, heap Heap) (any, error) {
	switch v := node.(type) {
	case *ast.LiteralNode[int]:
		return v.Value, nil
	case *ast.IdentifierNode:
		value, ok := heap[v.Name]
		if !ok {
			return nil, fmt.Errorf("identifier \"%s\" referenced, but value not set on heap", v.Name)
		}

		return value, nil
	case *ast.UnaryNode:
		return evalUnaryNode(v, heap)
	case *ast.BinaryNode:
		return evalBinaryNode(v, heap)
	case *ast.ConditionalNode:
		conditionIsTrue, err := evalBinaryNode(v.Condition, heap)
		if err != nil {
			return nil, err
		}

		casted, ok := conditionIsTrue.(bool)
		if !ok {
			return nil, fmt.Errorf("expected boolean expression for if statement condition, got: %T", conditionIsTrue)
		}

		if !casted {
			return nil, nil
		}

		return Eval(v.Branch, heap)
	case *ast.BlockNode:
		for i, declaration := range v.Declarations {
			res, err := Eval(declaration, heap)
			if err != nil {
				return nil, err
			}

			if i == len(v.Declarations)-1 {
				return res, nil
			}
		}

		panic("bad state: final declaration didn't return")
	default:
		panic(fmt.Sprintf("unknown node type: %T", v))
	}
}

func evalUnaryNode(node *ast.UnaryNode, heap Heap) (any, error) {
	operand, err := Eval(node.Operand, heap)
	if err != nil {
		return nil, err
	}

	switch node.Operator {
	case lexer.TokenTypeMinus:
		if val, ok := operand.(int); ok {
			return -val, nil
		} else {
			return nil, fmt.Errorf("invalid operand type for unary minus: %T", operand)
		}
	default:
		return nil, fmt.Errorf("unknown unary operator: %v", node.Operator)
	}
}

func evalBinaryNode(node *ast.BinaryNode, heap Heap) (any, error) {
	rhs, err := Eval(node.Right, heap)
	if err != nil {
		return nil, err
	}

	if node.Operator == lexer.TokenTypeEquals {
		identifier, ok := node.Left.(*ast.IdentifierNode)
		if !ok {
			return nil, fmt.Errorf("expected identifier on left hand side of assignment, got %T", node.Left)
		}

		heap[identifier.Name] = rhs
		return nil, nil
	} else {
		lhs, err := Eval(node.Left, heap)
		if err != nil {
			return nil, err
		}

		switch node.Operator {
		case lexer.TokenTypeGreaterThan, lexer.TokenTypeLessThan, lexer.TokenTypePlus, lexer.TokenTypeMinus:
			parsedLhs, ok := lhs.(int)
			if !ok {
				return nil, fmt.Errorf("expected integer operand for greater than operator, got %T", parsedLhs)
			}

			parsedRhs, ok := rhs.(int)
			if !ok {
				return nil, fmt.Errorf("expected integer operand for greater than operator, got %T", parsedRhs)
			}

			return performIntegerOperation(node.Operator, parsedLhs, parsedRhs)
		default:
			return nil, fmt.Errorf("unexpected operator for binary node: %T", node.Operator)
		}
	}
}

func performIntegerOperation(operator lexer.TokenType, lhs, rhs int) (any, error) {
	if operator == lexer.TokenTypeGreaterThan {
		return lhs > rhs, nil
	} else if operator == lexer.TokenTypeLessThan {
		return lhs < rhs, nil
	} else if operator == lexer.TokenTypePlus {
		return lhs + rhs, nil
	} else if operator == lexer.TokenTypeMinus {
		return lhs - rhs, nil
	} else {
		return nil, fmt.Errorf("unexpected operator: %v", operator)
	}
}

package ast

import "github.com/RyanW02/advent-of-code-2026/day-011/language/lexer"

type (
	Node interface {
	}

	LiteralNode[T any] struct {
		Value T
	}

	IdentifierNode struct {
		Name string
	}

	UnaryNode struct {
		Operator lexer.TokenType
		Operand  Node
	}

	BinaryNode struct {
		Left     Node
		Right    Node
		Operator lexer.TokenType
	}

	ConditionalNode struct {
		Condition *BinaryNode
		Branch    Node
	}

	BlockNode struct {
		Declarations []Node
	}
)

func NewLiteralNode[T any](value T) *LiteralNode[T] {
	return &LiteralNode[T]{
		Value: value,
	}
}

func NewIdentifierNode(name string) *IdentifierNode {
	return &IdentifierNode{
		Name: name,
	}
}

func NewUnaryNode(operator lexer.TokenType, operand Node) *UnaryNode {
	return &UnaryNode{
		Operator: operator,
		Operand:  operand,
	}
}

func NewBinaryNode(left Node, right Node, operator lexer.TokenType) *BinaryNode {
	return &BinaryNode{
		Left:     left,
		Right:    right,
		Operator: operator,
	}
}

func NewConditionalNode(condition *BinaryNode, branch Node) *ConditionalNode {
	return &ConditionalNode{
		Condition: condition,
		Branch:    branch,
	}
}

func NewBlockNode(declarations []Node) *BlockNode {
	return &BlockNode{
		Declarations: declarations,
	}
}

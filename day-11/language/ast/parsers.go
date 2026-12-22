package ast

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/RyanW02/advent-of-code-2026/day-011/language/lexer"
)

type Parser func(*TokenReader) (Node, int, error)

var _ Parser = ParseLiteral

func ParseLiteral(reader *TokenReader) (Node, int, error) {
	token, n, err := reader.Read()
	if err != nil {
		return nil, n, err
	}

	switch v := token.(type) {
	case *lexer.LiteralToken[int]:
		return NewLiteralNode(v.Value), n, nil
	default:
		return nil, n, fmt.Errorf("expected a literal token, got %T", token)
	}
}

var _ Parser = ParseIdentifier

func ParseIdentifier(reader *TokenReader) (Node, int, error) {
	token, n, err := reader.Read()
	if err != nil {
		return nil, n, err
	}

	if identifierToken, ok := token.(*lexer.IdentifierToken); ok {
		return NewIdentifierNode(identifierToken.Name), n, nil
	}

	return nil, n, fmt.Errorf("expected an identifier token, got %T", token)
}

var _ Parser = ParseIfStatement

func ParseIfStatement(reader *TokenReader) (Node, int, error) {
	token, n, err := reader.Read()
	if err != nil {
		return nil, n, err
	}

	if keywordToken, ok := token.(*lexer.KeywordToken); !ok || keywordToken.Type() != lexer.TokenTypeIf {
		return nil, n, fmt.Errorf("expected if statement")
	}

	expression, m, err := ParseExpression(reader)
	if err != nil {
		return nil, n + m, err
	}

	return expression, n + m, nil
}

var _ Parser = ParseExpression

func ParseExpression(reader *TokenReader) (Node, int, error) {
	operand, n, err := parseOperand(reader)
	if err != nil {
		return nil, n, err
	}

	for {
		next, err := reader.Peek()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			} else {
				return nil, n, err
			}
		}

		operator, ok := next.(*lexer.OperatorToken)
		if !ok {
			break
		}

		// Advance the reader
		if err := reader.Skip(1); err != nil {
			return nil, n, err
		}
		n++

		rhs, m, err := parseOperand(reader)
		if err != nil {
			return nil, n + m, err
		}

		operand = NewBinaryNode(operand, rhs, operator.Type())
		n += m
	}

	return operand, n, nil
}

func parseOperand(reader *TokenReader) (Node, int, error) {
	return greedyParse(reader, ParseLiteral, ParseIdentifier, ParseUnaryExpression)
}

var _ Parser = ParseUnaryExpression

func ParseUnaryExpression(reader *TokenReader) (Node, int, error) {
	token, n, err := reader.Read()
	if err != nil {
		return nil, n, err
	}

	if operatorToken, ok := token.(*lexer.OperatorToken); ok {
		switch operatorToken.Type() {
		case lexer.TokenTypeMinus:
			expression, m, err := parseOperand(reader)
			if err != nil {
				return nil, n + m, err
			}

			return NewUnaryNode(lexer.TokenTypeMinus, expression), n + m, nil
		default:
			return nil, n, fmt.Errorf("unexpected additive operator token type: %v", operatorToken.Type())
		}
	}

	return nil, n, fmt.Errorf("expected a unary operator token, got %T", token)
}

var _ Parser = ParseBinaryExpression

func ParseBinaryExpression(reader *TokenReader) (Node, int, error) {
	lhs, n, err := ParseExpression(reader)
	if err != nil {
		return nil, n, err
	}

	token, m, err := reader.Read()
	if err != nil {
		return nil, n + m, err
	}

	var operatorType lexer.TokenType
	if operatorToken, ok := token.(*lexer.OperatorToken); ok {
		switch operatorToken.Type() {
		case lexer.TokenTypePlus, lexer.TokenTypeMinus:
			operatorType = operatorToken.Type()
		default:
			return nil, n + m, fmt.Errorf("unexpected additive operator token type: %v", operatorToken.Type())
		}
	}

	rhs, o, err := ParseExpression(reader)
	if err != nil {
		return nil, n + m + o, err
	}

	return NewBinaryNode(lhs, rhs, operatorType), n + m + o, nil
}

var _ Parser = ParseAssigment

func ParseAssigment(reader *TokenReader) (Node, int, error) {
	identifier, n, err := ParseIdentifier(reader)
	if err != nil {
		return nil, n, err
	}

	token, m, err := reader.Read()
	if err != nil {
		return nil, n + m, err
	}

	if operatorToken, ok := token.(*lexer.OperatorToken); !ok || operatorToken.Type() != lexer.TokenTypeEquals {
		return nil, n + m, fmt.Errorf("expected assignment operator token, got %T", token)
	}

	expression, o, err := ParseExpression(reader)
	if err != nil {
		return nil, n + m + o, err
	}

	return NewBinaryNode(identifier, expression, lexer.TokenTypeEquals), n + m + o, err
}

var _ Parser = ParseDeclaration

func ParseDeclaration(reader *TokenReader) (Node, int, error) {
	parseControlFlowAssignment := func(reader *TokenReader) (Node, int, error) {
		assignment, n, err := ParseAssigment(reader)
		if err != nil {
			return nil, n, err
		}

		ifStatement, m, err := ParseIfStatement(reader)
		if err != nil {
			return nil, n + m, err
		}

		ifStatementNode, ok := ifStatement.(*BinaryNode)
		if !ok {
			panic(fmt.Sprintf("bad state: ParseIfStatement returned non-binary node: %T", ifStatementNode))
		}

		return NewConditionalNode(ifStatementNode, assignment), n + m, err
	}

	return greedyParse(reader, parseControlFlowAssignment, ParseAssigment, ParseExpression)
}

var _ Parser = ParseProgram

func ParseProgram(reader *TokenReader) (Node, int, error) {
	var declarations []Node

	var n int
	for {
		if reader.Remaining() == 0 {
			break
		}

		declaration, m, err := ParseDeclaration(reader)
		n += m
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}

			return nil, n, err
		}

		declarations = append(declarations, declaration)
	}

	return NewBlockNode(declarations), n, nil
}

func greedyParse(reader *TokenReader, parsers ...Parser) (Node, int, error) {
	var errs []error
	for _, parser := range parsers {
		if node, n, err := parser(reader); err == nil {
			return node, n, nil
		} else {
			errs = append(errs, err)
			reader.Skip(-n)
		}
	}

	prefixedErrs := make([]string, len(errs))
	for i, err := range errs {
		prefixedErrs[i] = fmt.Sprintf("[1] %v", err)
	}

	return nil, 0, errors.New(strings.Join(prefixedErrs, " "))
}

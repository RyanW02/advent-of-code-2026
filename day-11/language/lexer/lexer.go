package lexer

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"iter"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Lexer func(io.Reader) iter.Seq[Token]

var _ Lexer = Lex

func Lex(r io.Reader) iter.Seq[Token] {
	reader := bufio.NewReader(r)

	return func(yield func(Token) bool) {
		var position, line int
		for c, _, err := reader.ReadRune(); checkError(err); c, _, err = reader.ReadRune() {
			position++

			var token Token
			switch {
			case c == '\n':
				line++
				position = 0
				fallthrough
			case unicode.IsSpace(c):
				continue
			case c == '=':
				token = NewOperatorToken(TokenTypeEquals)
			case c == '+':
				token = NewOperatorToken(TokenTypePlus)
			case c == '-':
				token = NewOperatorToken(TokenTypeMinus)
			case c == '>':
				token = NewOperatorToken(TokenTypeGreaterThan)
			case c == '<':
				token = NewOperatorToken(TokenTypeLessThan)
			case unicode.IsDigit(c):
				var buf strings.Builder
				buf.WriteRune(c)

				if err := readWhile(reader, &buf, unicode.IsDigit); err != nil {
					panic(err)
				}

				parsed, err := strconv.Atoi(buf.String())
				if err != nil {
					panic(fmt.Sprintf("failed to parse integer literal: %v", err))
				}

				token = NewLiteralToken(parsed)
			case unicode.IsLetter(c):
				var buf strings.Builder
				buf.WriteRune(c)

				// First character of the identifier cannot be an integer, but subsequent ones can
				if err := readWhile(reader, &buf, func(r rune) bool {
					return unicode.IsLetter(r) || unicode.IsDigit(r)
				}); err != nil {
					panic(err)
				}

				switch v := (buf.String()); v {
				case "if":
					token = NewKeywordToken(TokenTypeIf)
				default:
					token = NewIdentifierToken(v)
				}
			default:
				panic(fmt.Sprintf("Unknown lexeme \"%c\" at line %d, position %d", c, line, position))
			}

			if !yield(token) {
				return
			}
		}
	}
}

func readWhile(reader *bufio.Reader, buffer *strings.Builder, condition func(rune) bool) error {
	for {
		next, err := peekRune(reader)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}

			return err
		}

		if unicode.IsSpace(next) {
			break
		}

		if condition(next) {
			// Advance reader
			if _, _, err := reader.ReadRune(); err != nil {
				return err
			}

			if _, err := buffer.WriteRune(next); err != nil {
				return err
			}
		} else {
			break
		}
	}

	return nil
}

func checkError(err error) bool {
	if err != nil {
		if errors.Is(err, io.EOF) {
			return false
		}

		panic(fmt.Sprintf("failed to read rune: %v", err))
	}

	return true
}

func peekRune(r *bufio.Reader) (rune, error) {
	for peekBytes := 4; peekBytes > 0; peekBytes-- {
		b, err := r.Peek(peekBytes)
		if err == nil {
			decoded, _ := utf8.DecodeRune(b)
			if decoded == utf8.RuneError {
				return utf8.RuneError, fmt.Errorf("Rune error")
			}

			return decoded, nil
		}
	}

	return utf8.RuneError, io.EOF
}

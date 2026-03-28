/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package lexer

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Lexer struct {
	input   string
	pos     int
	line    int
	col     int
	tokens  []Token
	current int
}

func New(input string) *Lexer {
	l := &Lexer{
		input:  input,
		line:   1,
		col:    1,
		tokens: make([]Token, 0),
	}
	l.tokenize()
	return l
}

func (l *Lexer) tokenize() {
	for l.pos < len(l.input) {
		l.skipWhitespace()
		if l.pos >= len(l.input) {
			break
		}

		ch := l.input[l.pos]
		r, _ := utf8.DecodeRuneInString(l.input[l.pos:])

		if ch == '-' && l.peek(1) == '-' {
			l.advance()
			l.advance()
			if level := l.checkBracketLevel(); level >= 0 {
				l.skipBlockComment(level)
			} else {
				l.skipLineComment()
			}
			continue
		}

		switch {
		case unicode.IsDigit(r):
			l.readNumber()
		case ch == '"' || ch == '\'':
			l.readString(ch)
		case unicode.IsLetter(r) || ch == '_':
			l.readIdent()
		case ch == '.' && l.peek(1) == '.' && l.peek(2) == '.':
			l.addToken(TokVarArg, "...")
			l.advance()
			l.advance()
			l.advance()
		case ch == '.' && l.peek(1) == '.':
			l.addToken(TokConcat, "..")
			l.advance()
			l.advance()
		case ch == '.':
			l.addToken(TokDot, ".")
			l.advance()
		case ch == '=' && l.peek(1) == '=':
			l.addToken(TokEq, "==")
			l.advance()
			l.advance()
		case ch == '~' && l.peek(1) == '=':
			l.addToken(TokNeq, "~=")
			l.advance()
			l.advance()
		case ch == '<' && l.peek(1) == '=':
			l.addToken(TokLe, "<=")
			l.advance()
			l.advance()
		case ch == '>' && l.peek(1) == '=':
			l.addToken(TokGe, ">=")
			l.advance()
			l.advance()
		case ch == '+':
			l.addToken(TokPlus, "+")
			l.advance()
		case ch == '-':
			l.addToken(TokMinus, "-")
			l.advance()
		case ch == '*':
			l.addToken(TokStar, "*")
			l.advance()
		case ch == '/' && l.peek(1) == '/':
			l.addToken(TokFloorDiv, "//")
			l.advance()
			l.advance()
		case ch == '/':
			l.addToken(TokSlash, "/")
			l.advance()
		case ch == '%':
			l.addToken(TokPercent, "%")
			l.advance()
		case ch == '^':
			l.addToken(TokCaret, "^")
			l.advance()
		case ch == '<':
			l.addToken(TokLt, "<")
			l.advance()
		case ch == '>':
			l.addToken(TokGt, ">")
			l.advance()
		case ch == '=':
			l.addToken(TokAssign, "=")
			l.advance()
		case ch == '(':
			l.addToken(TokLParen, "(")
			l.advance()
		case ch == ')':
			l.addToken(TokRParen, ")")
			l.advance()
		case ch == '{':
			l.addToken(TokLBrace, "{")
			l.advance()
		case ch == '}':
			l.addToken(TokRBrace, "}")
			l.advance()
		case ch == '[':
			if l.peek(1) == '[' || l.peek(1) == '=' {
				if l.readBracketString() {
					continue
				}
			}
			l.addToken(TokLBracket, "[")
			l.advance()
		case ch == ']':
			l.addToken(TokRBracket, "]")
			l.advance()
		case ch == ',':
			l.addToken(TokComma, ",")
			l.advance()
		case ch == ';':
			l.addToken(TokSemicolon, ";")
			l.advance()
		case ch == '#':
			l.addToken(TokHash, "#")
			l.advance()
		case ch == ':' && l.peek(1) == ':':
			l.addToken(TokDColon, "::")
			l.advance()
			l.advance()
		case ch == ':':
			l.addToken(TokColon, ":")
			l.advance()
		default:
			l.addToken(TokError, string(ch))
			l.advance()
		}
	}
	l.addToken(TokEOF, "")
}

func (l *Lexer) advance() {
	if l.pos < len(l.input) {
		if l.input[l.pos] == '\n' {
			l.line++
			l.col = 1
		} else {
			l.col++
		}
		l.pos++
	}
}

func (l *Lexer) peek(offset int) byte {
	pos := l.pos + offset
	if pos < len(l.input) {
		return l.input[pos]
	}
	return 0
}

func (l *Lexer) skipWhitespace() {
	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
			l.advance()
		} else {
			break
		}
	}
}

func (l *Lexer) skipLineComment() {
	for l.pos < len(l.input) && l.input[l.pos] != '\n' {
		l.advance()
	}
}

func (l *Lexer) checkBracketLevel() int {
	if l.pos >= len(l.input) || l.input[l.pos] != '[' {
		return -1
	}
	pos := l.pos + 1
	level := 0
	for pos < len(l.input) && l.input[pos] == '=' {
		level++
		pos++
	}
	if pos < len(l.input) && l.input[pos] == '[' {
		return level
	}
	return -1
}

func (l *Lexer) skipBlockComment(level int) {
	l.advance() // skip [
	for i := 0; i < level; i++ {
		l.advance() // skip =
	}
	l.advance() // skip [
	for l.pos < len(l.input) {
		if l.input[l.pos] == ']' {
			l.advance()
			closeLevel := 0
			for l.pos < len(l.input) && l.input[l.pos] == '=' {
				closeLevel++
				l.advance()
			}
			if closeLevel == level && l.pos < len(l.input) && l.input[l.pos] == ']' {
				l.advance()
				return
			}
		} else {
			l.advance()
		}
	}
}

func (l *Lexer) readBracketString() bool {
	startPos := l.pos
	startLine := l.line
	startCol := l.col
	l.advance() // skip first [
	level := 0
	for l.pos < len(l.input) && l.input[l.pos] == '=' {
		level++
		l.advance()
	}
	if l.pos >= len(l.input) || l.input[l.pos] != '[' {
		// Not a bracket string, restore position
		l.pos = startPos
		l.line = startLine
		l.col = startCol
		return false
	}
	l.advance() // skip second [
	// Skip immediate newline after opening bracket per Lua spec
	if l.pos < len(l.input) && l.input[l.pos] == '\r' {
		l.advance()
	}
	if l.pos < len(l.input) && l.input[l.pos] == '\n' {
		l.advance()
	}
	var sb strings.Builder
	for l.pos < len(l.input) {
		if l.input[l.pos] == ']' {
			l.advance()
			closeLevel := 0
			for l.pos < len(l.input) && l.input[l.pos] == '=' {
				closeLevel++
				l.advance()
			}
			if closeLevel == level && l.pos < len(l.input) && l.input[l.pos] == ']' {
				l.addTokenAt(TokString, sb.String(), startLine, startCol)
				l.advance()
				return true
			}
			// Not the right closing bracket, add consumed chars to string
			sb.WriteByte(']')
			for i := 0; i < closeLevel; i++ {
				sb.WriteByte('=')
			}
			continue
		}
		sb.WriteByte(l.input[l.pos])
		l.advance()
	}
	l.addToken(TokError, "unterminated bracket string")
	return true
}

func (l *Lexer) readNumber() {
	start := l.pos
	startLine := l.line
	startCol := l.col
	if l.input[l.pos] == '0' && l.pos+1 < len(l.input) && (l.input[l.pos+1] == 'x' || l.input[l.pos+1] == 'X') {
		l.advance()
		l.advance()
		for l.pos < len(l.input) && isHexDigit(l.input[l.pos]) {
			l.advance()
		}
		value := l.input[start:l.pos]
		l.addTokenAt(TokNumber, value, startLine, startCol)
		return
	}
	hasDot := false
	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if unicode.IsDigit(rune(ch)) {
			l.advance()
		} else if ch == '.' && !hasDot {
			// Only allow one dot, and not if followed by another dot (.. is concat)
			if l.peek(1) == '.' {
				break
			}
			hasDot = true
			l.advance()
		} else if (ch == 'e' || ch == 'E') && l.pos+1 < len(l.input) {
			next := l.input[l.pos+1]
			if !unicode.IsDigit(rune(next)) && next != '+' && next != '-' {
				break
			}
			if next == '+' || next == '-' {
				if l.pos+2 >= len(l.input) || !unicode.IsDigit(rune(l.input[l.pos+2])) {
					break
				}
			}
			l.advance()
			if l.pos < len(l.input) && (l.input[l.pos] == '+' || l.input[l.pos] == '-') {
				l.advance()
			}
		} else {
			break
		}
	}
	value := l.input[start:l.pos]
	l.addTokenAt(TokNumber, value, startLine, startCol)
}

func (l *Lexer) readString(quote byte) {
	startLine := l.line
	startCol := l.col
	l.advance()
	var sb strings.Builder
	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if ch == quote {
			value := sb.String()
			l.addTokenAt(TokString, value, startLine, startCol)
			l.advance()
			return
		}
		if ch == '\\' && l.pos+1 < len(l.input) {
			l.advance()
			next := l.input[l.pos]
			switch next {
			case 'n':
				sb.WriteByte('\n')
				l.advance()
			case 't':
				sb.WriteByte('\t')
				l.advance()
			case 'r':
				sb.WriteByte('\r')
				l.advance()
			case '\\':
				sb.WriteByte('\\')
				l.advance()
			case '"':
				sb.WriteByte('"')
				l.advance()
			case '\'':
				sb.WriteByte('\'')
				l.advance()
			case 'a':
				sb.WriteByte('\a')
				l.advance()
			case 'b':
				sb.WriteByte('\b')
				l.advance()
			case 'f':
				sb.WriteByte('\f')
				l.advance()
			case 'v':
				sb.WriteByte('\v')
				l.advance()
			case '0':
				sb.WriteByte(0)
				l.advance()
			case 'x':
				l.advance()
				hexStart := l.pos
				for l.pos < len(l.input) && l.pos < hexStart+2 && isHexDigit(l.input[l.pos]) {
					l.advance()
				}
				if l.pos > hexStart {
					n, _ := strconv.ParseUint(l.input[hexStart:l.pos], 16, 8)
					sb.WriteByte(byte(n))
				}
			default:
				sb.WriteByte(next)
				l.advance()
			}
			continue
		}
		if ch == '\n' {
			break
		}
		sb.WriteByte(ch)
		l.advance()
	}
	l.addToken(TokError, "unterminated string")
}

func (l *Lexer) readIdent() {
	start := l.pos
	startLine := l.line
	startCol := l.col
	for l.pos < len(l.input) {
		r, size := utf8.DecodeRuneInString(l.input[l.pos:])
		if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_') {
			break
		}
		for i := 0; i < size; i++ {
			l.advance()
		}
	}
	value := l.input[start:l.pos]
	tokType := l.lookupIdent(value)
	l.addTokenAt(tokType, value, startLine, startCol)
}

func (l *Lexer) lookupIdent(ident string) TokenType {
	switch ident {
	case "nil":
		return TokNil
	case "true":
		return TokTrue
	case "false":
		return TokFalse
	case "and":
		return TokAnd
	case "or":
		return TokOr
	case "not":
		return TokNot
	case "local":
		return TokLocal
	case "if":
		return TokIf
	case "then":
		return TokThen
	case "else":
		return TokElse
	case "elseif":
		return TokElseif
	case "end":
		return TokEnd
	case "function":
		return TokFunction
	case "return":
		return TokReturn
	case "while":
		return TokWhile
	case "do":
		return TokDo
	case "for":
		return TokFor
	case "break":
		return TokBreak
	case "goto":
		return TokGoto
	case "in":
		return TokIn
	case "repeat":
		return TokRepeat
	case "until":
		return TokUntil
	default:
		return TokIdent
	}
}

func (l *Lexer) addToken(t TokenType, value string) {
	l.tokens = append(l.tokens, Token{
		Type:  t,
		Value: value,
		Line:  l.line,
		Col:   l.col,
	})
}

func (l *Lexer) addTokenAt(t TokenType, value string, line, col int) {
	l.tokens = append(l.tokens, Token{
		Type:  t,
		Value: value,
		Line:  line,
		Col:   col,
	})
}

func (l *Lexer) NextToken() Token {
	if l.current >= len(l.tokens) {
		return Token{Type: TokEOF}
	}
	tok := l.tokens[l.current]
	l.current++
	return tok
}

func (l *Lexer) PeekToken() Token {
	if l.current >= len(l.tokens) {
		return Token{Type: TokEOF}
	}
	return l.tokens[l.current]
}

func (l *Lexer) AllTokens() []Token {
	return l.tokens
}

func isHexDigit(ch byte) bool {
	return (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
}

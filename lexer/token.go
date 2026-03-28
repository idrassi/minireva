/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package lexer

type TokenType int

const (
	TokEOF TokenType = iota
	TokError
	TokNumber
	TokString
	TokIdent
	TokNil
	TokTrue
	TokFalse
	TokAnd
	TokOr
	TokNot
	TokLocal
	TokIf
	TokThen
	TokElse
	TokEnd
	TokFunction
	TokReturn
	TokPlus
	TokMinus
	TokStar
	TokSlash
	TokFloorDiv
	TokPercent
	TokCaret
	TokEq
	TokNeq
	TokLt
	TokLe
	TokGt
	TokGe
	TokAssign
	TokLParen
	TokRParen
	TokLBrace
	TokRBrace
	TokLBracket
	TokRBracket
	TokComma
	TokConcat
	TokWhile
	TokDo
	TokFor
	TokSemicolon
	TokDot
	TokHash
	TokBreak
	TokGoto
	TokIn
	TokColon
	TokElseif
	TokRepeat
	TokUntil
	TokVarArg
	TokDColon
)

type Token struct {
	Type  TokenType
	Value string
	Line  int
	Col   int
}

func (t TokenType) String() string {
	switch t {
	case TokEOF:
		return "EOF"
	case TokError:
		return "Error"
	case TokNumber:
		return "Number"
	case TokString:
		return "String"
	case TokIdent:
		return "Ident"
	case TokNil:
		return "nil"
	case TokTrue:
		return "true"
	case TokFalse:
		return "false"
	case TokAnd:
		return "and"
	case TokOr:
		return "or"
	case TokNot:
		return "not"
	case TokLocal:
		return "local"
	case TokIf:
		return "if"
	case TokThen:
		return "then"
	case TokElse:
		return "else"
	case TokEnd:
		return "end"
	case TokFunction:
		return "function"
	case TokReturn:
		return "return"
	case TokPlus:
		return "+"
	case TokMinus:
		return "-"
	case TokStar:
		return "*"
	case TokSlash:
		return "/"
	case TokFloorDiv:
		return "//"
	case TokPercent:
		return "%"
	case TokCaret:
		return "^"
	case TokEq:
		return "=="
	case TokNeq:
		return "~="
	case TokLt:
		return "<"
	case TokLe:
		return "<="
	case TokGt:
		return ">"
	case TokGe:
		return ">="
	case TokAssign:
		return "="
	case TokLParen:
		return "("
	case TokRParen:
		return ")"
	case TokLBrace:
		return "{"
	case TokRBrace:
		return "}"
	case TokLBracket:
		return "["
	case TokRBracket:
		return "]"
	case TokComma:
		return ","
	case TokConcat:
		return ".."
	case TokWhile:
		return "while"
	case TokDo:
		return "do"
	case TokFor:
		return "for"
	case TokSemicolon:
		return ";"
	case TokDot:
		return "."
	case TokHash:
		return "#"
	case TokBreak:
		return "break"
	case TokGoto:
		return "goto"
	case TokIn:
		return "in"
	case TokColon:
		return ":"
	case TokElseif:
		return "elseif"
	case TokRepeat:
		return "repeat"
	case TokUntil:
		return "until"
	case TokVarArg:
		return "..."
	case TokDColon:
		return "::"
	default:
		return "Unknown"
	}
}

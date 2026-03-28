/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package lexer

import (
	"testing"
)

func TestNumber(t *testing.T) {
	l := New("42")
	tok := l.NextToken()
	if tok.Type != TokNumber || tok.Value != "42" {
		t.Errorf("expected Number(42), got %v(%s)", tok.Type, tok.Value)
	}
}

func TestString(t *testing.T) {
	l := New(`"hello"`)
	tok := l.NextToken()
	if tok.Type != TokString || tok.Value != "hello" {
		t.Errorf("expected String(hello), got %v(%s)", tok.Type, tok.Value)
	}
}

func TestKeywords(t *testing.T) {
	l := New("local if then else end function return true false nil and or not goto")
	keywords := []TokenType{TokLocal, TokIf, TokThen, TokElse, TokEnd, TokFunction, TokReturn, TokTrue, TokFalse, TokNil, TokAnd, TokOr, TokNot, TokGoto}
	for _, kw := range keywords {
		tok := l.NextToken()
		if tok.Type != kw {
			t.Errorf("expected %v, got %v", kw, tok.Type)
		}
	}
}

func TestOperators(t *testing.T) {
	l := New("+ - * / % == ~= < <= > >= = ..")
	ops := []TokenType{TokPlus, TokMinus, TokStar, TokSlash, TokPercent, TokEq, TokNeq, TokLt, TokLe, TokGt, TokGe, TokAssign, TokConcat}
	for _, op := range ops {
		tok := l.NextToken()
		if tok.Type != op {
			t.Errorf("expected %v, got %v", op, tok.Type)
		}
	}
}

func TestComment(t *testing.T) {
	l := New("-- this is a comment\n42")
	tok := l.NextToken()
	if tok.Type != TokNumber {
		t.Errorf("expected Number after comment, got %v", tok.Type)
	}
}

func TestEscapeSequences(t *testing.T) {
	l := New(`"hello\nworld"`)
	tok := l.NextToken()
	if tok.Type != TokString || tok.Value != "hello\nworld" {
		t.Errorf("expected escaped newline, got %q", tok.Value)
	}
}

func TestUTF8Identifier(t *testing.T) {
	l := New("café = 1")
	tok := l.NextToken()
	if tok.Type != TokIdent || tok.Value != "café" {
		t.Errorf("expected Ident(café), got %v(%s)", tok.Type, tok.Value)
	}
}

func TestRequireIsIdentifier(t *testing.T) {
	l := New("require")
	tok := l.NextToken()
	if tok.Type != TokIdent {
		t.Errorf("expected TokIdent for 'require', got %v", tok.Type)
	}
	if tok.Value != "require" {
		t.Errorf("expected value 'require', got %s", tok.Value)
	}
}

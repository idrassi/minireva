/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package parser

import (
	"fmt"
	"minireva/ast"
	"minireva/lexer"
	"strconv"
	"strings"
)

const maxParseDepth = 200

type Parser struct {
	lexer     *lexer.Lexer
	tok       lexer.Token
	errors    []error
	anonCount int
	depth     int
}

func New(l *lexer.Lexer) *Parser {
	p := &Parser{
		lexer:  l,
		errors: make([]error, 0),
	}
	p.next()
	return p
}

func (p *Parser) next() {
	p.tok = p.lexer.NextToken()
}

func (p *Parser) peek() lexer.Token {
	return p.lexer.PeekToken()
}

func (p *Parser) addErrorAt(line, col int, msg string) {
	p.errors = append(p.errors, &ParseError{
		Line: line,
		Col:  col,
		Msg:  msg,
	})
}

func (p *Parser) expect(t lexer.TokenType) bool {
	if p.tok.Type != t {
		p.addErrorAt(p.tok.Line, p.tok.Col, fmt.Sprintf("expected %s, got %s", t, p.tok.Type))
		return false
	}
	return true
}

func (p *Parser) Errors() []error {
	return p.errors
}

func (p *Parser) synchronize() {
	for p.tok.Type != lexer.TokEOF {
		switch p.tok.Type {
		case lexer.TokLocal, lexer.TokIf, lexer.TokFunction, lexer.TokReturn,
			lexer.TokWhile, lexer.TokFor, lexer.TokRepeat, lexer.TokDo,
			lexer.TokBreak, lexer.TokEnd, lexer.TokElse, lexer.TokElseif, lexer.TokUntil:
			return
		}
		p.next()
	}
}

func (p *Parser) Parse() *ast.Program {
	prog := &ast.Program{Statements: make([]ast.Stmt, 0)}
	for p.tok.Type != lexer.TokEOF {
		if stmt := p.parseStmt(); stmt != nil {
			prog.Statements = append(prog.Statements, stmt)
			if _, ok := stmt.(*ast.ReturnStmt); ok && p.tok.Type != lexer.TokEOF {
				p.addErrorAt(p.tok.Line, p.tok.Col, "return must be the last statement in a block")
				for p.tok.Type != lexer.TokEOF {
					p.next()
				}
			}
		} else {
			p.next()
		}
	}
	return prog
}

func (p *Parser) parseStmt() ast.Stmt {
	switch p.tok.Type {
	case lexer.TokLocal:
		return p.parseLocalDecl()
	case lexer.TokIf:
		return p.parseIf()
	case lexer.TokFunction:
		return p.parseFunctionDecl()
	case lexer.TokReturn:
		return p.parseReturn()
	case lexer.TokWhile:
		return p.parseWhile()
	case lexer.TokFor:
		return p.parseFor()
	case lexer.TokRepeat:
		return p.parseRepeat()
	case lexer.TokDo:
		return p.parseDoBlock()
	case lexer.TokBreak:
		line := p.tok.Line
		p.next()
		return &ast.BreakStmt{Line: line}
	case lexer.TokGoto:
		return p.parseGoto()
	case lexer.TokDColon:
		return p.parseLabel()
	case lexer.TokIdent:
		return p.parseIdentStmt()
	default:
		return p.parseExprStmt()
	}
}

func (p *Parser) parseIdentStmt() ast.Stmt {
	if p.peek().Type == lexer.TokAssign || p.peek().Type == lexer.TokComma {
		return p.parseAssignmentOrMultiAssign()
	}
	return p.parseExprStmt()
}

func (p *Parser) parseLabel() ast.Stmt {
	line := p.tok.Line
	p.next()
	if p.tok.Type != lexer.TokIdent {
		p.addErrorAt(p.tok.Line, p.tok.Col, "expected label name")
		return nil
	}
	name := p.tok.Value
	p.next()
	if p.tok.Type != lexer.TokDColon {
		p.addErrorAt(p.tok.Line, p.tok.Col, "expected '::' to close label")
		return nil
	}
	p.next()
	return &ast.LabelStmt{Name: name, Line: line}
}

func (p *Parser) parseGoto() ast.Stmt {
	line := p.tok.Line
	p.next()
	if p.tok.Type != lexer.TokIdent {
		p.addErrorAt(p.tok.Line, p.tok.Col, "expected label name after goto")
		return nil
	}
	name := p.tok.Value
	p.next()
	return &ast.GotoStmt{Label: name, Line: line}
}

func (p *Parser) parseLocalDecl() ast.Stmt {
	line := p.tok.Line
	p.next()
	if p.tok.Type == lexer.TokFunction {
		p.next()
		if !p.expect(lexer.TokIdent) {
			p.addErrorAt(p.tok.Line, p.tok.Col, "expected function name")
			return nil
		}
		name := p.tok.Value
		p.next()
		params, varArg := p.parseParamList()
		body := p.parseFunctionBody()
		return &ast.LocalDecl{
			Names:  []string{name},
			Values: []ast.Expr{&ast.FunctionLiteral{Name: name, Params: params, VarArg: varArg, Body: body, Line: line}},
			Line:   line,
		}
	}
	names := p.parseNameList()
	if len(names) == 0 {
		p.addErrorAt(p.tok.Line, p.tok.Col, "expected identifier after 'local'")
		return nil
	}
	var values []ast.Expr
	if p.tok.Type == lexer.TokAssign {
		p.next()
		values = p.parseExprList()
	}
	return &ast.LocalDecl{Names: names, Values: values, Line: line}
}

func (p *Parser) parseNameList() []string {
	names := make([]string, 0)
	for p.tok.Type == lexer.TokIdent {
		names = append(names, p.tok.Value)
		p.next()
		if p.tok.Type == lexer.TokComma {
			p.next()
		} else {
			break
		}
	}
	return names
}

func (p *Parser) parseAssignmentOrMultiAssign() ast.Stmt {
	line := p.tok.Line
	targets := make([]ast.Expr, 0)
	targets = append(targets, &ast.Identifier{Name: p.tok.Value, Line: line})
	p.next()
	for p.tok.Type == lexer.TokComma {
		p.next()
		if p.tok.Type != lexer.TokIdent {
			p.addErrorAt(p.tok.Line, p.tok.Col, "expected identifier in assignment target")
			return nil
		}
		tLine := p.tok.Line
		targets = append(targets, &ast.Identifier{Name: p.tok.Value, Line: tLine})
		p.next()
	}
	if !p.expect(lexer.TokAssign) {
		return nil
	}
	p.next()
	values := p.parseExprList()
	return &ast.Assignment{Targets: targets, Values: values, Line: line}
}

func (p *Parser) parseAssignmentTarget() ast.Expr {
	if p.tok.Type != lexer.TokIdent {
		return nil
	}
	line := p.tok.Line
	name := p.tok.Value
	p.next()
	if p.tok.Type == lexer.TokLBracket {
		p.next()
		index := p.parseExpr()
		if !p.expect(lexer.TokRBracket) {
			return nil
		}
		p.next()
		return &ast.IndexExpr{Table: &ast.Identifier{Name: name, Line: line}, Index: index, Line: line}
	}
	return &ast.Identifier{Name: name, Line: line}
}

func (p *Parser) parseIf() ast.Stmt {
	line := p.tok.Line
	p.next()
	condition := p.parseExpr()
	if !p.expect(lexer.TokThen) {
		p.synchronize()
		return nil
	}
	p.next()
	thenBlock := p.parseBlock()
	var elsifChain []ast.ElsifBranch
	for p.tok.Type == lexer.TokElseif {
		ecLine := p.tok.Line
		p.next()
		ec := ast.ElsifBranch{Line: ecLine}
		ec.Condition = p.parseExpr()
		if !p.expect(lexer.TokThen) {
			p.synchronize()
			return nil
		}
		p.next()
		ec.Body = p.parseBlock()
		elsifChain = append(elsifChain, ec)
	}
	var elseBlock []ast.Stmt
	if p.tok.Type == lexer.TokElse {
		p.next()
		elseBlock = p.parseBlock()
	}
	if !p.expect(lexer.TokEnd) {
		p.synchronize()
		return nil
	}
	p.next()
	return &ast.IfStmt{Condition: condition, ThenBlock: thenBlock, ElsifChain: elsifChain, ElseBlock: elseBlock, Line: line}
}

func (p *Parser) parseBlock() []ast.Stmt {
	stmts := make([]ast.Stmt, 0)
	for p.tok.Type != lexer.TokEOF && p.tok.Type != lexer.TokElse && p.tok.Type != lexer.TokElseif && p.tok.Type != lexer.TokEnd && p.tok.Type != lexer.TokUntil {
		prev := p.tok
		if stmt := p.parseStmt(); stmt != nil {
			stmts = append(stmts, stmt)
			if _, ok := stmt.(*ast.ReturnStmt); ok && p.tok.Type != lexer.TokEOF && p.tok.Type != lexer.TokElse && p.tok.Type != lexer.TokElseif && p.tok.Type != lexer.TokEnd && p.tok.Type != lexer.TokUntil {
				p.addErrorAt(p.tok.Line, p.tok.Col, "return must be the last statement in a block")
				for p.tok.Type != lexer.TokEOF && p.tok.Type != lexer.TokElse && p.tok.Type != lexer.TokElseif && p.tok.Type != lexer.TokEnd && p.tok.Type != lexer.TokUntil {
					p.next()
				}
			}
		} else if p.tok == prev {
			p.next()
		}
	}
	return stmts
}

func (p *Parser) parseFunctionDecl() ast.Stmt {
	line := p.tok.Line
	p.next()
	if !p.expect(lexer.TokIdent) {
		return nil
	}
	name := p.tok.Value
	p.next()
	if p.tok.Type == lexer.TokDot || p.tok.Type == lexer.TokColon {
		var table ast.Expr = &ast.Identifier{Name: name, Line: line}
		for p.tok.Type == lexer.TokDot {
			p.next()
			if !p.expect(lexer.TokIdent) {
				return nil
			}
			field := p.tok.Value
			p.next()
			if p.tok.Type == lexer.TokDot || p.tok.Type == lexer.TokColon {
				table = &ast.IndexExpr{Table: table, Index: &ast.StringLiteral{Value: field}, Line: line}
			} else {
				params, varArg := p.parseParamList()
				body := p.parseFunctionBody()
				fnLit := &ast.FunctionLiteral{Name: field, Params: params, VarArg: varArg, Body: body, Line: line}
				return &ast.IndexAssign{Table: table, Index: &ast.StringLiteral{Value: field, Line: line}, Value: fnLit, Line: line}
			}
		}
		if p.tok.Type == lexer.TokColon {
			p.next()
			if !p.expect(lexer.TokIdent) {
				return nil
			}
			field := p.tok.Value
			p.next()
			params, varArg := p.parseParamList()
			params = append([]string{"self"}, params...)
			body := p.parseFunctionBody()
			fnLit := &ast.FunctionLiteral{Name: field, Params: params, VarArg: varArg, Body: body, Line: line}
			return &ast.IndexAssign{Table: table, Index: &ast.StringLiteral{Value: field, Line: line}, Value: fnLit, Line: line}
		}
		return nil
	}
	params, varArg := p.parseParamList()
	body := p.parseFunctionBody()
	return &ast.FunctionDecl{Name: name, Params: params, VarArg: varArg, Body: body, Line: line}
}

func (p *Parser) parseParamList() ([]string, bool) {
	if !p.expect(lexer.TokLParen) {
		return nil, false
	}
	p.next()
	params := make([]string, 0)
	varArg := false
	if p.tok.Type == lexer.TokVarArg {
		p.next()
		varArg = true
	} else {
		for p.tok.Type == lexer.TokIdent {
			params = append(params, p.tok.Value)
			p.next()
			if p.tok.Type == lexer.TokComma {
				if p.peek().Type == lexer.TokVarArg {
					p.next()
					p.next()
					varArg = true
					break
				}
				p.next()
			}
		}
		if !varArg && p.tok.Type == lexer.TokComma && p.peek().Type == lexer.TokVarArg {
			p.next()
			p.next()
			varArg = true
		}
	}
	if !p.expect(lexer.TokRParen) {
		return params, varArg
	}
	p.next()
	return params, varArg
}

func (p *Parser) parseFunctionBody() []ast.Stmt {
	stmts := make([]ast.Stmt, 0)
	for p.tok.Type != lexer.TokEOF && p.tok.Type != lexer.TokEnd {
		prev := p.tok
		if p.tok.Type == lexer.TokReturn {
			stmts = append(stmts, p.parseReturn())
			if p.tok.Type != lexer.TokEOF && p.tok.Type != lexer.TokEnd {
				p.addErrorAt(p.tok.Line, p.tok.Col, "return must be the last statement in a block")
				for p.tok.Type != lexer.TokEOF && p.tok.Type != lexer.TokEnd {
					p.next()
				}
			}
		} else if stmt := p.parseStmt(); stmt != nil {
			stmts = append(stmts, stmt)
		} else if p.tok == prev {
			p.next()
		}
	}
	if !p.expect(lexer.TokEnd) {
		return stmts
	}
	p.next()
	return stmts
}

func (p *Parser) parseReturn() ast.Stmt {
	line := p.tok.Line
	p.next()
	var values []ast.Expr
	if p.tok.Type != lexer.TokEOF && p.tok.Type != lexer.TokEnd && p.tok.Type != lexer.TokElse && p.tok.Type != lexer.TokElseif && p.tok.Type != lexer.TokUntil {
		values = p.parseExprList()
	}
	return &ast.ReturnStmt{Values: values, Line: line}
}

func (p *Parser) parseWhile() ast.Stmt {
	line := p.tok.Line
	p.next()
	condition := p.parseExpr()
	if !p.expect(lexer.TokDo) {
		p.synchronize()
		return nil
	}
	p.next()
	body := p.parseBlock()
	if !p.expect(lexer.TokEnd) {
		p.synchronize()
		return nil
	}
	p.next()
	return &ast.WhileStmt{Condition: condition, Body: body, Line: line}
}

func (p *Parser) parseRepeat() ast.Stmt {
	line := p.tok.Line
	p.next()
	body := p.parseBlock()
	if !p.expect(lexer.TokUntil) {
		p.synchronize()
		return nil
	}
	p.next()
	condition := p.parseExpr()
	return &ast.RepeatStmt{Body: body, Condition: condition, Line: line}
}

func (p *Parser) parseDoBlock() ast.Stmt {
	line := p.tok.Line
	p.next()
	body := p.parseBlock()
	if !p.expect(lexer.TokEnd) {
		p.synchronize()
		return nil
	}
	p.next()
	return &ast.DoBlock{Body: body, Line: line}
}

func (p *Parser) parseFor() ast.Stmt {
	line := p.tok.Line
	p.next()
	if !p.expect(lexer.TokIdent) {
		p.synchronize()
		return nil
	}
	varName := p.tok.Value
	p.next()
	if p.tok.Type == lexer.TokAssign {
		return p.parseNumericFor(varName, line)
	}
	return p.parseGenericFor(varName, line)
}

func (p *Parser) parseNumericFor(varName string, line int) ast.Stmt {
	p.next()
	start := p.parseExpr()
	if !p.expect(lexer.TokComma) {
		p.synchronize()
		return nil
	}
	p.next()
	end := p.parseExpr()
	var step ast.Expr
	if p.tok.Type == lexer.TokComma {
		p.next()
		step = p.parseExpr()
	}
	if !p.expect(lexer.TokDo) {
		p.synchronize()
		return nil
	}
	p.next()
	body := p.parseBlock()
	if !p.expect(lexer.TokEnd) {
		p.synchronize()
		return nil
	}
	p.next()
	return &ast.ForStmt{VarName: varName, Start: start, End: end, Step: step, Body: body, Line: line}
}

func (p *Parser) parseGenericFor(firstVar string, line int) ast.Stmt {
	varNames := []string{firstVar}
	for p.tok.Type == lexer.TokComma {
		p.next()
		if !p.expect(lexer.TokIdent) {
			p.synchronize()
			return nil
		}
		varNames = append(varNames, p.tok.Value)
		p.next()
	}
	if !p.expect(lexer.TokIn) {
		p.synchronize()
		return nil
	}
	p.next()
	iterator := p.parseExpr()
	if !p.expect(lexer.TokDo) {
		p.synchronize()
		return nil
	}
	p.next()
	body := p.parseBlock()
	if !p.expect(lexer.TokEnd) {
		p.synchronize()
		return nil
	}
	p.next()
	return &ast.GenericForStmt{VarNames: varNames, Iterator: iterator, Body: body, Line: line}
}

func (p *Parser) parseExprStmt() ast.Stmt {
	line := p.tok.Line
	expr := p.parseExpr()
	if isLValue(expr) {
		if p.tok.Type == lexer.TokComma {
			// Multi-target assignment: a[1], b, c[2] = x, y, z
			targets := []ast.Expr{expr}
			for p.tok.Type == lexer.TokComma {
				p.next()
				t := p.parseExpr()
				if t != nil {
					targets = append(targets, t)
				}
			}
			if !p.expect(lexer.TokAssign) {
				return nil
			}
			p.next()
			values := p.parseExprList()
			return &ast.Assignment{Targets: targets, Values: values, Line: line}
		}
		if p.tok.Type == lexer.TokAssign {
			if idx, ok := expr.(*ast.IndexExpr); ok {
				p.next()
				value := p.parseExpr()
				return &ast.IndexAssign{Table: idx.Table, Index: idx.Index, Value: value, Line: line}
			}
			if ident, ok := expr.(*ast.Identifier); ok {
				p.next()
				values := p.parseExprList()
				return &ast.Assignment{Targets: []ast.Expr{ident}, Values: values, Line: line}
			}
		}
	}
	return &ast.ExprStmt{Expr: expr, Line: line}
}

func isLValue(expr ast.Expr) bool {
	switch expr.(type) {
	case *ast.Identifier, *ast.IndexExpr:
		return true
	}
	return false
}

func (p *Parser) parseExprList() []ast.Expr {
	exprs := make([]ast.Expr, 0)
	if e := p.parseExpr(); e != nil {
		exprs = append(exprs, e)
	}
	for p.tok.Type == lexer.TokComma {
		p.next()
		if e := p.parseExpr(); e != nil {
			exprs = append(exprs, e)
		}
	}
	return exprs
}

func (p *Parser) parseExpr() ast.Expr {
	p.depth++
	defer func() { p.depth-- }()
	if p.depth > maxParseDepth {
		p.addErrorAt(p.tok.Line, p.tok.Col, "expression nesting too deep")
		return &ast.NilLiteral{}
	}
	return p.parseOr()
}

func (p *Parser) parseOr() ast.Expr {
	line := p.tok.Line
	left := p.parseAnd()
	for p.tok.Type == lexer.TokOr {
		p.next()
		right := p.parseAnd()
		left = &ast.BinaryExpr{Left: left, Op: "or", Right: right, Line: line}
	}
	return left
}

func (p *Parser) parseAnd() ast.Expr {
	line := p.tok.Line
	left := p.parseComparison()
	for p.tok.Type == lexer.TokAnd {
		p.next()
		right := p.parseComparison()
		left = &ast.BinaryExpr{Left: left, Op: "and", Right: right, Line: line}
	}
	return left
}

func (p *Parser) parseComparison() ast.Expr {
	left := p.parseConcat()
	for {
		line := p.tok.Line
		var op string
		switch p.tok.Type {
		case lexer.TokEq:
			op = "=="
		case lexer.TokNeq:
			op = "~="
		case lexer.TokLt:
			op = "<"
		case lexer.TokLe:
			op = "<="
		case lexer.TokGt:
			op = ">"
		case lexer.TokGe:
			op = ">="
		default:
			return left
		}
		p.next()
		right := p.parseConcat()
		left = &ast.BinaryExpr{Left: left, Op: op, Right: right, Line: line}
	}
}

func (p *Parser) parseConcat() ast.Expr {
	left := p.parseAdditive()
	if p.tok.Type == lexer.TokConcat {
		line := p.tok.Line
		p.next()
		right := p.parseConcat()
		return &ast.BinaryExpr{Left: left, Op: "..", Right: right, Line: line}
	}
	return left
}

func (p *Parser) parseAdditive() ast.Expr {
	left := p.parseMultiplicative()
	for {
		line := p.tok.Line
		var op string
		switch p.tok.Type {
		case lexer.TokPlus:
			op = "+"
		case lexer.TokMinus:
			op = "-"
		default:
			return left
		}
		p.next()
		right := p.parseMultiplicative()
		left = &ast.BinaryExpr{Left: left, Op: op, Right: right, Line: line}
	}
}

func (p *Parser) parseMultiplicative() ast.Expr {
	left := p.parseUnary()
	for {
		line := p.tok.Line
		var op string
		switch p.tok.Type {
		case lexer.TokStar:
			op = "*"
		case lexer.TokSlash:
			op = "/"
		case lexer.TokPercent:
			op = "%"
		case lexer.TokFloorDiv:
			op = "//"
		default:
			return left
		}
		p.next()
		right := p.parseUnary()
		left = &ast.BinaryExpr{Left: left, Op: op, Right: right, Line: line}
	}
}

func (p *Parser) parseUnary() ast.Expr {
	if p.tok.Type == lexer.TokMinus {
		line := p.tok.Line
		p.next()
		right := p.parseUnary()
		return &ast.UnaryExpr{Op: "-", Right: right, Line: line}
	}
	if p.tok.Type == lexer.TokNot {
		line := p.tok.Line
		p.next()
		right := p.parseUnary()
		return &ast.UnaryExpr{Op: "not", Right: right, Line: line}
	}
	if p.tok.Type == lexer.TokHash {
		line := p.tok.Line
		p.next()
		right := p.parseUnary()
		return &ast.UnaryExpr{Op: "#", Right: right, Line: line}
	}
	return p.parsePower()
}

func (p *Parser) parsePower() ast.Expr {
	base := p.parseCall()
	if p.tok.Type == lexer.TokCaret {
		line := p.tok.Line
		p.next()
		exp := p.parseUnary()
		return &ast.BinaryExpr{Left: base, Op: "^", Right: exp, Line: line}
	}
	return base
}

func (p *Parser) parseCall() ast.Expr {
	expr := p.parsePrimary()
	for {
		if p.tok.Type == lexer.TokColon {
			line := p.tok.Line
			p.next()
			if !p.expect(lexer.TokIdent) {
				return expr
			}
			method := p.tok.Value
			p.next()
			if !p.expect(lexer.TokLParen) {
				return expr
			}
			p.next()
			args := make([]ast.Expr, 0)
			args = append(args, expr)
			for p.tok.Type != lexer.TokRParen && p.tok.Type != lexer.TokEOF {
				args = append(args, p.parseExpr())
				if p.tok.Type == lexer.TokComma {
					p.next()
				}
			}
			if !p.expect(lexer.TokRParen) {
				return expr
			}
			p.next()
			methodExpr := &ast.IndexExpr{Table: expr, Index: &ast.StringLiteral{Value: method}, Line: line}
			expr = &ast.CallExpr{Function: methodExpr, Args: args, Method: true, MethodObj: expr, Line: line}
		} else if p.tok.Type == lexer.TokLParen {
			line := p.tok.Line
			p.next()
			args := make([]ast.Expr, 0)
			for p.tok.Type != lexer.TokRParen && p.tok.Type != lexer.TokEOF {
				args = append(args, p.parseExpr())
				if p.tok.Type == lexer.TokComma {
					p.next()
				}
			}
			if !p.expect(lexer.TokRParen) {
				return expr
			}
			p.next()
			expr = &ast.CallExpr{Function: expr, Args: args, Line: line}
		} else if p.tok.Type == lexer.TokLBracket {
			line := p.tok.Line
			p.next()
			index := p.parseExpr()
			if !p.expect(lexer.TokRBracket) {
				return expr
			}
			p.next()
			expr = &ast.IndexExpr{Table: expr, Index: index, Line: line}
		} else if p.tok.Type == lexer.TokDot {
			line := p.tok.Line
			p.next()
			if !p.expect(lexer.TokIdent) {
				return expr
			}
			field := p.tok.Value
			p.next()
			expr = &ast.IndexExpr{Table: expr, Index: &ast.StringLiteral{Value: field}, Line: line}
		} else {
			break
		}
	}
	return expr
}

func (p *Parser) parsePrimary() ast.Expr {
	switch p.tok.Type {
	case lexer.TokNumber:
		line := p.tok.Line
		isInt, intVal, floatVal := p.parseNumberLiteral(p.tok.Value)
		p.next()
		if isInt {
			return &ast.NumberLiteral{Value: floatVal, IsInteger: true, IntVal: intVal, Line: line}
		}
		return &ast.NumberLiteral{Value: floatVal, Line: line}
	case lexer.TokString:
		line := p.tok.Line
		val := p.tok.Value
		p.next()
		return &ast.StringLiteral{Value: val, Line: line}
	case lexer.TokTrue:
		line := p.tok.Line
		p.next()
		return &ast.BoolLiteral{Value: true, Line: line}
	case lexer.TokFalse:
		line := p.tok.Line
		p.next()
		return &ast.BoolLiteral{Value: false, Line: line}
	case lexer.TokNil:
		line := p.tok.Line
		p.next()
		return &ast.NilLiteral{Line: line}
	case lexer.TokIdent:
		line := p.tok.Line
		name := p.tok.Value
		p.next()
		return &ast.Identifier{Name: name, Line: line}
	case lexer.TokFunction:
		return p.parseFunctionLiteral()
	case lexer.TokVarArg:
		line := p.tok.Line
		p.next()
		return &ast.VarArgExpr{Line: line}
	case lexer.TokLBrace:
		return p.parseTableLiteral()
	case lexer.TokLParen:
		p.next()
		expr := p.parseExpr()
		if !p.expect(lexer.TokRParen) {
			return expr
		}
		p.next()
		return expr
	default:
		p.addErrorAt(p.tok.Line, p.tok.Col, fmt.Sprintf("unexpected token %s", p.tok.Type))
		p.next()
		return &ast.NilLiteral{}
	}
}

func (p *Parser) parseNumberLiteral(s string) (bool, int64, float64) {
	if strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X") {
		u, err := strconv.ParseUint(s[2:], 16, 64)
		if err != nil {
			return false, 0, 0
		}
		return true, int64(u), float64(int64(u))
	}
	if strings.ContainsAny(s, ".eE") {
		val, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return false, 0, 0
		}
		return false, 0, val
	}
	i, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		val, _ := strconv.ParseFloat(s, 64)
		return false, 0, val
	}
	return true, i, float64(i)
}

func (p *Parser) parseFunctionLiteral() ast.Expr {
	line := p.tok.Line
	p.next()
	params, varArg := p.parseParamList()
	body := p.parseFunctionBody()
	p.anonCount++
	return &ast.FunctionLiteral{Params: params, VarArg: varArg, Body: body, Line: line}
}

func (p *Parser) parseTableLiteral() ast.Expr {
	line := p.tok.Line
	p.next()
	entries := make([]ast.TableEntry, 0)
	arrayIndex := 1
	for p.tok.Type != lexer.TokRBrace && p.tok.Type != lexer.TokEOF {
		var entry ast.TableEntry
		if p.tok.Type == lexer.TokVarArg {
			p.next()
			entry.Key = &ast.NumberLiteral{Value: float64(arrayIndex), IsInteger: true, IntVal: int64(arrayIndex)}
			arrayIndex++
			entry.Value = &ast.VarArgExpr{}
			entries = append(entries, entry)
			if p.tok.Type == lexer.TokComma || p.tok.Type == lexer.TokSemicolon {
				p.next()
			}
			continue
		} else if p.tok.Type == lexer.TokIdent && p.peek().Type == lexer.TokAssign {
			entry.Key = &ast.StringLiteral{Value: p.tok.Value}
			p.next()
			p.next()
			entry.Value = p.parseExpr()
		} else if p.tok.Type == lexer.TokLBracket {
			p.next()
			entry.Key = p.parseExpr()
			if !p.expect(lexer.TokRBracket) {
				break
			}
			p.next()
			if !p.expect(lexer.TokAssign) {
				break
			}
			p.next()
			entry.Value = p.parseExpr()
		} else {
			entry.Key = &ast.NumberLiteral{Value: float64(arrayIndex), IsInteger: true, IntVal: int64(arrayIndex)}
			arrayIndex++
			entry.Value = p.parseExpr()
		}
		entries = append(entries, entry)
		if p.tok.Type == lexer.TokComma || p.tok.Type == lexer.TokSemicolon {
			p.next()
		} else {
			break
		}
	}
	if !p.expect(lexer.TokRBrace) {
		return &ast.TableLiteral{Entries: entries, Line: line}
	}
	p.next()
	return &ast.TableLiteral{Entries: entries, Line: line}
}

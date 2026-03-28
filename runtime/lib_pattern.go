/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package runtime

import (
	"unicode"
)

const maxPatternDepth = 200

func simpleMatchByte(text, pattern string, init int) (int, int) {
	for i := init; i <= len(text); i++ {
		end := matchPatternByte(text[i:], pattern)
		if end >= 0 {
			return i, i + end
		}
	}
	return -1, -1
}

func matchPatternByte(text, pattern string) int {
	ti, pi := 0, 0
	return mpMatchByte(text, pattern, &ti, &pi)
}

func mpMatchByte(text, pattern string, ti, pi *int) int {
	return mpMatchWithCapturesByte(text, pattern, ti, pi, nil, 0)
}

func mpMatchWithCapturesByte(text, pattern string, ti, pi *int, captures *[][]byte, depth int) int {
	if depth > maxPatternDepth {
		return -1
	}
	for *pi < len(pattern) {
		if *ti > len(text) {
			return -1
		}

		c := pattern[*pi]

		if c == '[' && *pi+1 < len(pattern) {
			classEnd := findCharClassEndByte(pattern, *pi+1)
			if classEnd >= 0 {
				if classEnd+1 < len(pattern) && isQuantifierByte(pattern[classEnd+1]) {
					return mpMatchCharSetQuantByte(text, pattern, ti, pi, depth)
				}
				classSet := pattern[*pi+1 : classEnd]
				if *ti < len(text) && matchCharClassSetByte(text[*ti], classSet) {
					*ti++
					*pi = classEnd + 1
					continue
				} else {
					return -1
				}
			}
		}

		if *pi+2 < len(pattern) && pattern[*pi] == '%' && isQuantifierByte(pattern[*pi+2]) {
			if pattern[*pi+1] == 'b' && *pi+3 < len(pattern) {
				return mpMatchBalancedByte(text, pattern, ti, pi)
			}
			return mpMatchSingleClassWithCapturesByte(text, pattern, ti, pi, captures, depth)
		}
		switch pattern[*pi] {
		case '%':
			if *pi+1 < len(pattern) {
				classChar := pattern[*pi+1]
				if classChar == 'b' && *pi+3 < len(pattern) {
					open := pattern[*pi+2]
					close := pattern[*pi+3]
					if *ti < len(text) && text[*ti] == open {
						d := 1
						pos := *ti + 1
						for pos < len(text) && d > 0 {
							if text[pos] == open {
								d++
							} else if text[pos] == close {
								d--
							}
							if d > 0 {
								pos++
							}
						}
						if d == 0 {
							*ti = pos + 1
							*pi += 4
							continue
						}
					}
					return -1
				}
				if classChar == 'f' && *pi+2 < len(pattern) && pattern[*pi+2] == '[' {
					classEnd := findCharClassEndByte(pattern, *pi+3)
					if classEnd < 0 {
						return -1
					}
					classSet := pattern[*pi+3 : classEnd]
					prevMatch := *ti > 0 && matchCharClassSetByte(text[*ti-1], classSet)
					currMatch := *ti < len(text) && matchCharClassSetByte(text[*ti], classSet)
					if !prevMatch && currMatch {
						*pi = classEnd + 1
						continue
					}
					return -1
				}
				if *ti < len(text) && matchClassSingleByte(text[*ti], classChar) {
					*ti++
					*pi += 2
				} else {
					return -1
				}
			} else {
				return -1
			}
		case '(':
			closeIdx := findCloseParenByte(pattern, *pi+1)
			if closeIdx < 0 {
				return -1
			}
			if closeIdx+1 < len(pattern) && isGroupQuantByte(pattern[closeIdx+1]) {
				return mpMatchGroupQuantByte(text, pattern, ti, pi, captures, depth)
			}
			*pi++
			capStart := *ti
			cEnd := mpMatchWithCapturesByte(text, pattern, ti, pi, captures, depth+1)
			if cEnd < 0 {
				return -1
			}
			if captures != nil {
				*captures = append(*captures, []byte(text[capStart:cEnd]))
			}
		case ')':
			*pi++
			return *ti
		case '^':
			if *ti != 0 {
				return -1
			}
			*pi++
		case '$':
			if *ti != len(text) {
				return -1
			}
			*pi++
		default:
			if *ti < len(text) && text[*ti] == c {
				*ti++
				*pi++
			} else {
				return -1
			}
		}
	}
	return *ti
}

func mpMatchSingleClassWithCapturesByte(text, pattern string, ti, pi *int, captures *[][]byte, depth int) int {
	classChar := pattern[*pi+1]
	quant := pattern[*pi+2]
	*pi += 3

	minCount := 0
	greedy := true
	switch quant {
	case '*':
		minCount = 0
	case '+':
		minCount = 1
	case '?':
		minCount = 0
	case '-':
		minCount = 0
		greedy = false
	default:
		return -1
	}

	count := 0
	for *ti+count < len(text) && matchClassSingleByte(text[*ti+count], classChar) {
		count++
	}

	var capBase int
	if captures != nil {
		capBase = len(*captures)
	}

	if greedy {
		for count >= minCount {
			if captures != nil {
				*captures = (*captures)[:capBase]
			}
			restTi := *ti + count
			restPi := *pi
			if end := mpMatchWithCapturesByte(text, pattern, &restTi, &restPi, captures, depth+1); end >= 0 {
				*ti = end
				*pi = restPi
				return end
			}
			count--
		}
	} else {
		for count2 := minCount; count2 <= count; count2++ {
			if captures != nil {
				*captures = (*captures)[:capBase]
			}
			restTi := *ti + count2
			restPi := *pi
			if end := mpMatchWithCapturesByte(text, pattern, &restTi, &restPi, captures, depth+1); end >= 0 {
				*ti = end
				*pi = restPi
				return end
			}
		}
	}

	if captures != nil {
		*captures = (*captures)[:capBase]
	}
	return -1
}

func mpMatchBalancedByte(text, pattern string, ti, pi *int) int {
	open := pattern[*pi+2]
	close := pattern[*pi+3]
	if *ti >= len(text) || text[*ti] != open {
		return -1
	}
	d := 1
	pos := *ti + 1
	for pos < len(text) && d > 0 {
		if text[pos] == open {
			d++
		} else if text[pos] == close {
			d--
		}
		if d > 0 {
			pos++
		}
	}
	if d != 0 {
		return -1
	}
	*ti = pos + 1
	*pi += 4
	return *ti
}

func mpMatchCharSetQuantByte(text, pattern string, ti, pi *int, depth int) int {
	classEnd := findCharClassEndByte(pattern, *pi+1)
	if classEnd < 0 {
		return -1
	}
	classSet := pattern[*pi+1 : classEnd]
	quant := pattern[classEnd+1]
	*pi = classEnd + 2

	minCount := 0
	greedy := true
	switch quant {
	case '*':
		minCount = 0
	case '+':
		minCount = 1
	case '?':
		minCount = 0
	case '-':
		minCount = 0
		greedy = false
	default:
		return -1
	}

	count := 0
	for *ti+count < len(text) && matchCharClassSetByte(text[*ti+count], classSet) {
		count++
	}

	if greedy {
		for count >= minCount {
			restTi := *ti + count
			restPi := *pi
			if end := mpMatchWithCapturesByte(text, pattern, &restTi, &restPi, nil, depth+1); end >= 0 {
				*ti = end
				*pi = restPi
				return end
			}
			count--
		}
	} else {
		for count2 := minCount; count2 <= count; count2++ {
			restTi := *ti + count2
			restPi := *pi
			if end := mpMatchWithCapturesByte(text, pattern, &restTi, &restPi, nil, depth+1); end >= 0 {
				*ti = end
				*pi = restPi
				return end
			}
		}
	}
	return -1
}

func mpMatchGroupQuantByte(text, pattern string, ti, pi *int, captures *[][]byte, depth int) int {
	*pi++
	closeIdx := findCloseParenByte(pattern, *pi)
	if closeIdx < 0 {
		return -1
	}
	quant := pattern[closeIdx+1]
	subPat := pattern[*pi:closeIdx]
	afterPi := closeIdx + 2

	minCount := 1
	greedy := true
	switch quant {
	case '*':
		minCount = 0
	case '?':
		minCount = 0
	default:
		minCount = 1
	}

	positions := []int{*ti}
	for {
		localTi := 0
		localPi := 0
		cEnd := mpMatchByte(text[*ti:], subPat, &localTi, &localPi)
		if cEnd < 0 || localTi == 0 {
			break
		}
		*ti += localTi
		positions = append(positions, *ti)
		if *ti > len(text) {
			break
		}
	}

	if greedy {
		for i := len(positions) - 1; i >= minCount; i-- {
			restTi := positions[i]
			restPi := afterPi
			if end := mpMatchWithCapturesByte(text, pattern, &restTi, &restPi, captures, depth+1); end >= 0 {
				if captures != nil && i > 0 {
					lastStart := positions[i-1]
					lastEnd := positions[i]
					*captures = append(*captures, []byte(text[lastStart:lastEnd]))
				}
				return end
			}
		}
	} else {
		for i := minCount; i < len(positions); i++ {
			restTi := positions[i]
			restPi := afterPi
			if end := mpMatchWithCapturesByte(text, pattern, &restTi, &restPi, captures, depth+1); end >= 0 {
				if captures != nil && i > 0 {
					lastStart := positions[i-1]
					lastEnd := positions[i]
					*captures = append(*captures, []byte(text[lastStart:lastEnd]))
				}
				return end
			}
		}
	}
	return -1
}

func matchClassSingleByte(c byte, class byte) bool {
	r := rune(c)
	switch class {
	case 'd':
		return r >= '0' && r <= '9'
	case 'D':
		return !(r >= '0' && r <= '9')
	case 'a':
		return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
	case 'A':
		return !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'))
	case 'l':
		return r >= 'a' && r <= 'z'
	case 'L':
		return !(r >= 'a' && r <= 'z')
	case 'u':
		return r >= 'A' && r <= 'Z'
	case 'U':
		return !(r >= 'A' && r <= 'Z')
	case 'w':
		return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
	case 'W':
		return !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9'))
	case 's':
		return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f' || r == '\v'
	case 'S':
		return !(r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f' || r == '\v')
	case 'p':
		return unicode.IsPrint(r) && !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9'))
	case 'P':
		return !unicode.IsPrint(r) || ((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9'))
	case 'c':
		return r < 32 || r == 127
	case 'C':
		return !(r < 32 || r == 127)
	case '.':
		return true
	default:
		return c == class
	}
}

func isQuantifierByte(c byte) bool {
	return c == '*' || c == '+' || c == '-' || c == '?'
}

func isGroupQuantByte(c byte) bool {
	return c == '*' || c == '+' || c == '?'
}

func findCharClassEndByte(pattern string, start int) int {
	for i := start; i < len(pattern); i++ {
		if pattern[i] == ']' && i > start {
			return i
		}
	}
	return -1
}

func matchCharClassSetByte(c byte, classSet string) bool {
	if len(classSet) == 0 {
		return false
	}
	inverted := false
	i := 0
	if classSet[0] == '^' {
		inverted = true
		i = 1
	}
	for ; i < len(classSet); i++ {
		if classSet[i] == '%' && i+1 < len(classSet) {
			if matchClassSingleByte(c, classSet[i+1]) {
				return !inverted
			}
			i++
			continue
		}
		if i+2 < len(classSet) && classSet[i+1] == '-' && classSet[i+2] != ']' {
			if c >= classSet[i] && c <= classSet[i+2] {
				return !inverted
			}
			i += 2
			continue
		}
		if c == classSet[i] {
			return !inverted
		}
	}
	return inverted
}

func extractCapturesByte(text, pattern string, start, end int) [][]byte {
	captures := make([][]byte, 0)
	ti := 0
	pi := 0
	cEnd := mpMatchWithCapturesByte(text[start:end], pattern, &ti, &pi, &captures, 0)
	_ = cEnd
	return captures
}

func findCloseParenByte(pattern string, start int) int {
	depth := 1
	for i := start; i < len(pattern); i++ {
		if pattern[i] == '%' {
			if i+1 < len(pattern) && pattern[i+1] == 'b' {
				i += 3
				continue
			}
			if i+1 < len(pattern) && pattern[i+1] == 'f' {
				if i+2 < len(pattern) && pattern[i+2] == '[' {
					end := findCharClassEndByte(pattern, i+3)
					if end >= 0 {
						i = end
						continue
					}
				}
			}
			i++
			continue
		}
		if pattern[i] == '(' {
			depth++
		} else if pattern[i] == ')' {
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func LibStringMatch(args []Value) Value {
	if len(args) < 2 {
		return Nil
	}
	s := strVal(args[0])
	pattern := strVal(args[1])
	n := len(s)
	init := 1
	if len(args) >= 3 {
		init = int(numArg(args[2]))
	}
	if init < 0 {
		init = n + init + 1
	}
	if init < 1 {
		init = 1
	}
	if init > n+1 {
		return Nil
	}

	start, end := simpleMatchByte(s, pattern, init-1)
	if start < 0 {
		return Nil
	}

	captures := extractCapturesByte(s, pattern, start, end)
	if len(captures) > 0 {
		vals := make([]Value, len(captures))
		for i, c := range captures {
			if c == nil {
				vals[i] = Nil
			} else {
				vals[i] = String(string(c))
			}
		}
		return Pack(vals...)
	}
	return String(s[start:end])
}

type gmatchIteratorByte struct {
	text    string
	pattern string
	pos     int
}

func (it *gmatchIteratorByte) next() Value {
	if it.pos > len(it.text) {
		return Nil
	}
	start, end := simpleMatchByte(it.text, it.pattern, it.pos)
	if start < 0 {
		return Nil
	}
	captures := extractCapturesByte(it.text, it.pattern, start, end)
	it.pos = end
	if it.pos == start {
		it.pos++
	}
	if len(captures) > 0 {
		vals := make([]Value, len(captures))
		for i, c := range captures {
			if c == nil {
				vals[i] = Nil
			} else {
				vals[i] = String(string(c))
			}
		}
		return Pack(vals...)
	}
	return String(it.text[start:end])
}

func LibStringGmatch(args []Value) Value {
	if len(args) < 2 {
		return Nil
	}
	s := strVal(args[0])
	pattern := strVal(args[1])
	it := &gmatchIteratorByte{
		text:    s,
		pattern: pattern,
		pos:     0,
	}
	return &FuncVal{Fn: func([]Value) Value {
		return it.next()
	}}
}

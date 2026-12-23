package rules

import (
	"strings"
	"unicode/utf8"
)

var rustMultiPunct = []string{"..=", "::", "->", "=>", "==", "!=", "<=", ">=", "&&", "||", "..", "+=", "-="}

// rustTokenize splits Rust source into the same token kinds as the JS
// lexer: identifiers, punctuation, strings (string, raw string, byte string,
// char and byte literals, all as jsString with the decoded text) and
// numbers. Comments and whitespace are dropped, and so are items marked
// #[cfg(test)], which hold test code. Like the JS lexer it never fails, and
// it is a single pass over the input.
func rustTokenize(src []byte) []jsToken {
	s := string(src)
	var toks []jsToken
	line := 1
	emit := func(k jsKind, text string, l int) { toks = append(toks, jsToken{Kind: k, Text: text, Line: l}) }
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '\n':
			line++
			i++
		case c == ' ' || c == '\t' || c == '\r' || c == '\f' || c == '\v':
			i++
		case strings.HasPrefix(s[i:], "//"):
			for i < len(s) && s[i] != '\n' {
				i++
			}
		case strings.HasPrefix(s[i:], "/*"):
			depth := 0
			for i < len(s) {
				if strings.HasPrefix(s[i:], "/*") {
					depth++
					i += 2
					continue
				}
				if strings.HasPrefix(s[i:], "*/") {
					depth--
					i += 2
					if depth == 0 {
						break
					}
					continue
				}
				if s[i] == '\n' {
					line++
				}
				i++
			}
		case c == 'r' || c == 'b' && i+1 < len(s) && s[i+1] == 'r':
			// r"..", r#".."#, br".." raw strings; otherwise an identifier.
			j := i + 1
			if c == 'b' {
				j++
			}
			hashes := 0
			for j < len(s) && s[j] == '#' {
				hashes++
				j++
			}
			if j < len(s) && s[j] == '"' {
				end := strings.Index(s[j+1:], "\""+strings.Repeat("#", hashes))
				if end < 0 {
					end = len(s) - j - 1
				}
				body := s[j+1 : j+1+end]
				emit(jsString, body, line)
				line += strings.Count(body, "\n")
				i = j + 1 + end + 1 + hashes
				continue
			}
			i = rustIdent(s, i, line, &toks)
		case c == 'b' && i+1 < len(s) && (s[i+1] == '"' || s[i+1] == '\''):
			i++ // byte string or byte literal: lex the literal that follows
		case c == '"':
			text, n, nl := rustQuoted(s[i:], '"')
			emit(jsString, text, line)
			line += nl
			i += n
		case c == '\'':
			// A char literal ('G', '\n', '\u{57}') or a lifetime ('a).
			if i+1 < len(s) && s[i+1] == '\\' {
				text, n, nl := rustQuoted(s[i:], '\'')
				emit(jsString, text, line)
				line += nl
				i += n
				continue
			}
			_, size := utf8.DecodeRuneInString(s[i+1:])
			if size > 0 && i+1+size < len(s) && s[i+1+size] == '\'' {
				emit(jsString, s[i+1:i+1+size], line)
				i += size + 2
				continue
			}
			emit(jsPunct, "'", line)
			i++
		case c >= '0' && c <= '9':
			j := i
			for j < len(s) && (isIdentByte(s[j]) || s[j] == '.' && j+1 < len(s) && s[j+1] >= '0' && s[j+1] <= '9') {
				j++
			}
			emit(jsNumber, strings.ReplaceAll(s[i:j], "_", ""), line)
			i = j
		case isIdentByte(c) || c >= utf8.RuneSelf:
			i = rustIdent(s, i, line, &toks)
		default:
			p := s[i : i+1]
			for _, m := range rustMultiPunct {
				if strings.HasPrefix(s[i:], m) {
					p = m
					break
				}
			}
			emit(jsPunct, p, line)
			i += len(p)
		}
	}
	return dropCfgTest(toks)
}

func isIdentByte(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// rustIdent lexes an identifier (including r#raw identifiers) at s[i].
func rustIdent(s string, i, line int, toks *[]jsToken) int {
	j := i
	if strings.HasPrefix(s[i:], "r#") {
		j += 2
	}
	start := j
	for j < len(s) {
		if isIdentByte(s[j]) {
			j++
			continue
		}
		if s[j] >= utf8.RuneSelf {
			_, size := utf8.DecodeRuneInString(s[j:])
			j += size
			continue
		}
		break
	}
	if j == start {
		*toks = append(*toks, jsToken{Kind: jsPunct, Text: s[i : i+1], Line: line})
		return i + 1
	}
	*toks = append(*toks, jsToken{Kind: jsIdent, Text: s[start:j], Line: line})
	return j
}

// rustQuoted reads a quoted literal starting at s[0] == q and returns its
// decoded text, the bytes consumed and the newlines inside it.
func rustQuoted(s string, q byte) (string, int, int) {
	var b strings.Builder
	nl := 0
	i := 1
	for i < len(s) && s[i] != q {
		if s[i] == '\n' {
			nl++
		}
		if s[i] == '\\' && i+1 < len(s) {
			switch s[i+1] {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case '\\', '"', '\'':
				b.WriteByte(s[i+1])
			case '\n':
				nl++ // line continuation
			default:
				b.WriteByte('\\')
				b.WriteByte(s[i+1])
			}
			i += 2
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	if i < len(s) {
		i++
	}
	return b.String(), i, nl
}

// dropCfgTest removes items marked #[cfg(test)]: the attribute, the item
// header and its braced body. Only the outermost marked items are dropped,
// in one pass.
func dropCfgTest(toks []jsToken) []jsToken {
	out := toks[:0:0]
	at := func(i int, k jsKind, text string) bool {
		return i < len(toks) && toks[i].Kind == k && toks[i].Text == text
	}
	for i := 0; i < len(toks); i++ {
		if at(i, jsPunct, "#") && at(i+1, jsPunct, "[") && at(i+2, jsIdent, "cfg") && at(i+3, jsPunct, "(") &&
			at(i+4, jsIdent, "test") && at(i+5, jsPunct, ")") && at(i+6, jsPunct, "]") {
			j := i + 7
			for j < len(toks) && !at(j, jsPunct, "{") && !at(j, jsPunct, ";") {
				j++
			}
			if at(j, jsPunct, "{") {
				depth := 0
				for ; j < len(toks); j++ {
					if at(j, jsPunct, "{") {
						depth++
					} else if at(j, jsPunct, "}") {
						depth--
						if depth == 0 {
							break
						}
					}
				}
			}
			i = j
			continue
		}
		out = append(out, toks[i])
	}
	return out
}

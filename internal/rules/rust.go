package rules

// Rust shapes for P30-ADDR-001, P30-TS-001 and P30-XDR-001. Rust files are
// tokenized by rustTokenize into the JS token kinds and indexed with
// indexTokens, so these matchers use the same bracket index and stay
// linear in the file size.

// rustRegexCtors are calls whose first string argument is a regex:
// Regex::new, RegexBuilder::new, RegexSet::new and the regex! /
// lazy_regex! / lazy_regex::regex! macros.
var rustRegexTypes = map[string]bool{"Regex": true, "RegexBuilder": true, "RegexSet": true}
var rustRegexMacros = map[string]bool{"regex": true, "lazy_regex": true, "regex_is_match": true}

// rustWMarkers show code that already handles W addresses.
var rustWMarkers = map[string]bool{"MuxedContract": true, "MUXED_CONTRACT": true}

// Address types whose match arms are checked. A match on ScAddress (stellar-xdr)
// or Strkey (stellar-strkey) with a Contract arm but no MuxedContract arm.
var rustAddressEnums = map[string]bool{"ScAddress": true, "ScAddressType": true, "Strkey": true}

func rustAddressObs(f *jsFile) []observation {
	toks, at := f.toks, f.at
	var obs []observation
	strArg := func(i int) (string, bool) { // i is "("; allows a leading &
		j := i + 1
		if at(j, jsPunct, "&") {
			j++
		}
		if at(j, jsString, "") {
			return toks[j].Text, true
		}
		return "", false
	}
	for i, t := range toks {
		switch {
		// Regex::new("^[GC][A-Z2-7]{55}$")
		case t.Kind == jsIdent && rustRegexTypes[t.Text] && at(i+1, jsPunct, "::") && at(i+2, jsIdent, "new") && at(i+3, jsPunct, "("):
			if p, ok := strArg(i + 3); ok {
				if k, ok := regexAllowlist(p); ok {
					obs = append(obs, observation{pos: i, line: t.Line, construct: cRegex, kinds: k})
				}
			}
		// regex!("^[GC]...")
		case t.Kind == jsIdent && rustRegexMacros[t.Text] && at(i+1, jsPunct, "!") && at(i+2, jsPunct, "("):
			if p, ok := strArg(i + 2); ok {
				if k, ok := regexAllowlist(p); ok {
					obs = append(obs, observation{pos: i, line: t.Line, construct: cRegex, kinds: k})
				}
			}
		// ['G', 'M', 'C']
		case at(i, jsPunct, "["):
			var k kindSet
			j, n := i+1, 0
			for at(j, jsString, "") && len(toks[j].Text) == 1 && k.add(toks[j].Text[0]) {
				n++
				j++
				if !at(j, jsPunct, ",") {
					break
				}
				j++
			}
			if n >= 2 && at(j, jsPunct, "]") {
				obs = append(obs, observation{pos: i, line: t.Line, construct: cLetterList, kinds: k})
			}
		// "GMC".contains(c)
		case t.Kind == jsString && len(t.Text) >= 2 && at(i+1, jsPunct, ".") && at(i+2, jsIdent, "contains") && at(i+3, jsPunct, "("):
			if k, ok := lettersOf(t.Text); ok {
				obs = append(obs, observation{pos: i, line: t.Line, construct: cLetterList, kinds: k})
			}
		}
	}

	// Prefix tests per statement: s.starts_with('G') || s.starts_with("C").
	start := 0
	for i := 0; i <= len(toks); i++ {
		if i < len(toks) && !(toks[i].Kind == jsPunct && (toks[i].Text == ";" || toks[i].Text == "{" || toks[i].Text == "}")) {
			continue
		}
		obs = append(obs, rustStatement(toks[start:i], start)...)
		start = i + 1
	}

	// match addr { ScAddress::Contract(..) => .., _ => .. }: one pass over
	// the tokens that sit directly in a match body.
	bodies := matchBodies(f)
	arms := map[int]*observation{}
	var armOrder []int
	for j := range toks {
		open := f.encl[j]
		kw, ok := bodies[open]
		if !ok {
			continue
		}
		o := arms[open]
		if o == nil {
			o = &observation{pos: kw, line: toks[kw].Line, construct: cTypeSwitch, exhaustive: true}
			arms[open] = o
			armOrder = append(armOrder, open)
		}
		switch {
		case toks[j].Kind == jsIdent && rustAddressEnums[toks[j].Text] && at(j+1, jsPunct, "::") && at(j+2, jsIdent, ""):
			switch toks[j+2].Text {
			case "Contract":
				o.contractCase = true
			case "MuxedContract":
				o.muxedContractCase = true
			}
		case at(j, jsIdent, "_") && at(j+1, jsPunct, "=>"):
			o.hasDefault = true
		}
	}
	for _, open := range armOrder {
		if o := arms[open]; o.contractCase {
			obs = append(obs, *o)
		}
	}
	obs = append(obs, rustMatchesLetters(f)...)
	markWNearby(f, obs, func(t jsToken) bool { return t.Kind == jsIdent && rustWMarkers[t.Text] })
	return obs
}

// rustMatchesLetters finds matches!(x, 'G' | 'M' | 'C') and
// matches!(s.chars().next(), Some('G' | 'C')): single-letter char patterns
// joined by | directly inside a matches! group or one group below it. One
// pass over the tokens.
func rustMatchesLetters(f *jsFile) []observation {
	toks, at := f.toks, f.at
	isMatches := func(open int) bool {
		return open >= 2 && at(open, jsPunct, "(") && at(open-1, jsPunct, "!") && at(open-2, jsIdent, "matches")
	}
	sets := map[int]kindSet{}
	var order []int
	for j, t := range toks {
		if t.Kind != jsString || len(t.Text) != 1 || !(at(j-1, jsPunct, "|") || at(j+1, jsPunct, "|")) {
			continue
		}
		owner := -1
		if b := f.encl[j]; b >= 0 && isMatches(b) {
			owner = b
		} else if b >= 0 {
			if b2 := f.encl[b]; b2 >= 0 && isMatches(b2) {
				owner = b2
			}
		}
		if owner < 0 {
			continue
		}
		k, seen := sets[owner]
		if !seen {
			order = append(order, owner)
		}
		k.add(t.Text[0])
		sets[owner] = k
	}
	var obs []observation
	for _, open := range order {
		if k := sets[open]; k.size() >= 2 {
			obs = append(obs, observation{pos: open - 2, line: toks[open-2].Line, construct: cLetterList, kinds: k})
		}
	}
	return obs
}

// matchBodies maps the opening brace of every `match <expr> {` body to the
// index of its match keyword. The scrutinee is looked at for at most 64
// tokens, so the search is linear.
func matchBodies(f *jsFile) map[int]int {
	out := map[int]int{}
	for i := range f.toks {
		if !f.at(i, jsIdent, "match") {
			continue
		}
		for j := i + 1; j < len(f.toks) && j < i+64; j++ {
			if f.at(j, jsPunct, "{") {
				if f.match[j] > j {
					out[j] = i
				}
				break
			}
			if f.at(j, jsPunct, ";") || f.at(j, jsPunct, "}") {
				break
			}
		}
	}
	return out
}

// rustStatement finds prefix tests on one receiver within a statement:
// recv.starts_with('G'), recv.starts_with("G"), recv.chars().next() == Some('G')
// and recv.as_bytes()[0] == b'G'.
func rustStatement(toks []jsToken, base int) []observation {
	at := func(i int, kind jsKind, text string) bool {
		return i >= 0 && i < len(toks) && toks[i].Kind == kind && (text == "" || toks[i].Text == text)
	}
	letter := func(i int) (byte, bool) {
		if at(i, jsString, "") && len(toks[i].Text) == 1 {
			return toks[i].Text[0], true
		}
		return 0, false
	}
	prefixes := map[string]kindSet{}
	firstLine := map[string]int{}
	firstPos := map[string]int{}
	var order []string
	note := func(recv string, l byte, line, pos int) {
		k := prefixes[recv]
		if !k.add(l) {
			return
		}
		if _, seen := firstLine[recv]; !seen {
			firstLine[recv], firstPos[recv] = line, base+pos
			order = append(order, recv)
		}
		prefixes[recv] = k
	}
	for i := range toks {
		switch {
		case at(i, jsPunct, ".") && at(i+1, jsIdent, "starts_with") && at(i+2, jsPunct, "(") && at(i+4, jsPunct, ")"):
			if l, ok := letter(i + 3); ok {
				note(jsReceiver(toks, i), l, toks[i].Line, i)
			}
		case at(i, jsPunct, ".") && at(i+1, jsIdent, "chars") && at(i+2, jsPunct, "(") && at(i+3, jsPunct, ")") &&
			at(i+4, jsPunct, ".") && at(i+5, jsIdent, "next") && at(i+6, jsPunct, "(") && at(i+7, jsPunct, ")") &&
			at(i+8, jsPunct, "==") && at(i+9, jsIdent, "Some") && at(i+10, jsPunct, "(") && at(i+12, jsPunct, ")"):
			if l, ok := letter(i + 11); ok {
				note(jsReceiver(toks, i), l, toks[i].Line, i)
			}
		case at(i, jsPunct, ".") && at(i+1, jsIdent, "as_bytes") && at(i+2, jsPunct, "(") && at(i+3, jsPunct, ")") &&
			at(i+4, jsPunct, "[") && at(i+5, jsNumber, "0") && at(i+6, jsPunct, "]") && at(i+7, jsPunct, "=="):
			if l, ok := letter(i + 8); ok {
				note(jsReceiver(toks, i), l, toks[i].Line, i)
			}
		}
	}
	var obs []observation
	for _, recv := range order {
		if k := prefixes[recv]; k.size() >= 2 {
			obs = append(obs, observation{pos: firstPos[recv], line: firstLine[recv], construct: cPrefixTest, kinds: k})
		}
	}
	return obs
}

// markWNearby sets wNearby on allowlist observations whose outermost
// enclosing brace block (the function, approximately) also has a W marker.
// At top level the whole file is the scope.
func markWNearby(f *jsFile, obs []observation, isMarker func(jsToken) bool) {
	n := len(f.toks)
	markers := make([]int, n+1)
	outer := make([]int, n) // outermost enclosing "{" of each token, -1 at top level
	for i, t := range f.toks {
		markers[i+1] = markers[i]
		if isMarker(t) {
			markers[i+1]++
		}
		outer[i] = -1
		if b := f.encl[i]; b >= 0 {
			outer[i] = outer[b]
			if outer[i] < 0 && f.toks[b].Text == "{" {
				outer[i] = b
			}
		}
	}
	for i := range obs {
		o := &obs[i]
		if o.construct == cTypeSwitch || o.pos < 0 || o.pos >= n {
			continue
		}
		lo, hi := 0, n
		if b := outer[o.pos]; b >= 0 && f.match[b] > b {
			lo, hi = b, f.match[b]
		}
		o.wNearby = markers[hi]-markers[lo] > 0
	}
}

// rustTimestampCall reports whether toks[i:] starts `ledger ( ) . timestamp ( )`.
func rustTimestampCall(f *jsFile, i int) bool {
	return f.at(i, jsIdent, "ledger") && f.at(i+1, jsPunct, "(") && f.at(i+2, jsPunct, ")") &&
		f.at(i+3, jsPunct, ".") && f.at(i+4, jsIdent, "timestamp") && f.at(i+5, jsPunct, "(") && f.at(i+6, jsPunct, ")")
}

func rustCloseTimeObs(f *jsFile) []closeTimeObs {
	toks, at := f.toks, f.at
	n := len(toks)
	calls := make([]int, n+1) // calls[i] = timestamp calls starting before i
	for i := range toks {
		calls[i+1] = calls[i]
		if rustTimestampCall(f, i) {
			calls[i+1]++
		}
	}
	has := func(lo, hi int) bool { return lo >= 0 && hi <= n && lo < hi && calls[hi]-calls[lo] > 0 }
	timeLike := func(t jsToken) bool {
		return t.Kind == jsIdent && (t.Text == "timestamp" || hasSuffixFold(t.Text, "_timestamp") || hasSuffixFold(t.Text, "_ts"))
	}
	firstComma := make([]int, n) // first top-level "," inside each "(", -1 if none
	for i := range toks {
		firstComma[i] = -1
		if at(i, jsPunct, ",") {
			if b := f.encl[i]; b >= 0 && firstComma[b] < 0 {
				firstComma[b] = i
			}
		}
	}
	var obs []closeTimeObs
	for i, t := range toks {
		switch {
		// x / (env.ledger().timestamp() - last)
		case (at(i, jsPunct, "/") || at(i, jsPunct, "%")) && at(i+1, jsPunct, "("):
			open := i + 1
			if c := f.match[open]; c > open && f.firstMinus[open] > 0 && has(open, c) {
				obs = append(obs, closeTimeObs{line: t.Line, division: true})
			}
		// storage().set(&env.ledger().timestamp(), ...) and DataKey::X(env.ledger().timestamp())
		case at(i, jsPunct, ".") && (at(i+1, jsIdent, "set") || at(i+1, jsIdent, "has") || at(i+1, jsIdent, "get")) && at(i+2, jsPunct, "("):
			open := i + 2
			end := f.match[open]
			if end < 0 {
				continue
			}
			first := end
			if c := firstComma[open]; c > open {
				first = c
			}
			if has(open+1, first) {
				obs = append(obs, closeTimeObs{line: t.Line, key: true})
			}
		// assert!(now > last_timestamp) where one side is the ledger timestamp
		case at(i, jsPunct, ">") || at(i, jsPunct, "<") || at(i, jsPunct, ">=") || at(i, jsPunct, "<="):
			if i < 1 || i+1 >= n {
				continue
			}
			left := i >= 1 && (at(i-1, jsPunct, ")") && i >= 7 && rustTimestampCall(f, i-7) || timeLike(toks[i-1]))
			right := rustTimestampCall(f, i+1) || timeLike(toks[i+1]) || at(i+1, jsIdent, "env") && rustTimestampCall(f, i+3)
			if left && right && (has(max(0, i-8), i) || has(i+1, min(n, i+10))) {
				obs = append(obs, closeTimeObs{line: t.Line})
			}
		}
	}
	return obs
}

func hasSuffixFold(s, suffix string) bool {
	if len(s) < len(suffix) {
		return false
	}
	tail := s[len(s)-len(suffix):]
	for i := 0; i < len(tail); i++ {
		a, b := tail[i], suffix[i]
		if 'A' <= a && a <= 'Z' {
			a += 'a' - 'A'
		}
		if a != b {
			return false
		}
	}
	return true
}

// Rust stellar-xdr names (30.0.0, evidence E24).
var (
	rustLedgerTypes   = map[string]bool{"LedgerHeader": true, "LedgerHeaderHistoryEntry": true, "LedgerCloseMeta": true, "StellarValue": true}
	rustDecodeMethods = map[string]bool{"from_xdr": true, "from_xdr_base64": true, "read_xdr": true, "read_xdr_iter": true, "from_xdr_iter": true}
)

func rustLedgerObs(f *jsFile) ledgerObservations {
	toks, at := f.toks, f.at
	var lo ledgerObservations
	for i, t := range toks {
		switch {
		case lo.decodeLine == 0 && t.Kind == jsIdent && rustLedgerTypes[t.Text] && at(i+1, jsPunct, "::") && at(i+2, jsIdent, "") && rustDecodeMethods[toks[i+2].Text]:
			lo.decodeLine, lo.decodeWhat = t.Line, t.Text+"::"+toks[i+2].Text
		}
	}
	type arm struct {
		kw           int
		old, ms, def bool
	}
	bodies := matchBodies(f)
	seen := map[int]*arm{}
	var order []int
	for j := range toks {
		open := f.encl[j]
		kw, ok := bodies[open]
		if !ok {
			continue
		}
		a := seen[open]
		if a == nil {
			a = &arm{kw: kw}
			seen[open] = a
			order = append(order, open)
		}
		if at(j, jsIdent, "StellarValueExt") && at(j+1, jsPunct, "::") && at(j+2, jsIdent, "") {
			switch toks[j+2].Text {
			case "Signed", "EmptyTxSet":
				a.old = true
			case "SignedMs", "EmptyTxSetMs":
				a.ms = true
			}
		}
		if at(j, jsIdent, "_") && at(j+1, jsPunct, "=>") {
			a.def = true
		}
	}
	for _, open := range order {
		// Without a default the match stops compiling on stellar-xdr 30,
		// which is safe; with one, _MS ledgers fall through to it.
		if a := seen[open]; a.old && !a.ms && a.def {
			lo.other = append(lo.other, valueTypeSwitchFinding(toks[a.kw].Line, true))
		}
	}
	return lo
}

package latexpdf

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var texFontSizePattern = regexp.MustCompile(`^([0-9]+(?:\.[0-9]*)?|\.[0-9]+)\s*(pt|bp)?$`)

// parseTeXFontSize consumes \fontsize{<size>}{<baselineskip>} and returns the
// size relative to a 10pt base, matching the scale used by latexTextSizes.
func parseTeXFontSize(source string, commandEnd int) (float64, int, bool) {
	cursor := skipTeXSpace(source, commandEnd)
	sizeText, next, ok := parseBraced(source, cursor)
	if !ok {
		return 0, commandEnd, false
	}
	cursor = skipTeXSpace(source, next)
	if _, end, ok := parseBraced(source, cursor); ok {
		next = end
	}
	match := texFontSizePattern.FindStringSubmatch(strings.TrimSpace(sizeText))
	if match == nil {
		return 0, next, false
	}
	points, err := strconv.ParseFloat(match[1], 64)
	if err != nil || points <= 0 {
		return 0, next, false
	}
	return roundTexScale(points / 10), next, true
}

func roundTexScale(value float64) float64 {
	return math.Round(value*10000) / 10000
}

func (context *latexRenderContext) applySetLength(source, command string, commandEnd int) (int, bool) {
	if command != "setlength" && command != "addtolength" {
		return 0, false
	}
	cursor := skipTeXSpace(source, commandEnd)
	register, next, ok := parseBraced(source, cursor)
	if !ok {
		return 0, false
	}
	cursor = skipTeXSpace(source, next)
	value, end, ok := parseBraced(source, cursor)
	if !ok {
		return 0, false
	}
	register = strings.TrimSpace(register)
	if register != `\fboxsep` {
		return 0, false
	}
	points, valid := parseTeXDimensionPoints(value)
	if !valid {
		return end, true
	}
	if command == "addtolength" {
		context.fboxSep += points
	} else {
		context.fboxSep = points
	}
	if context.fboxSep < 0 {
		context.fboxSep = 0
	}
	return end, true
}

var texDimensionPattern = regexp.MustCompile(`^([+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+))\s*(pt|bp|mm|cm|in|em|ex)?$`)

func parseTeXDimensionPoints(value string) (float64, bool) {
	match := texDimensionPattern.FindStringSubmatch(strings.TrimSpace(value))
	if match == nil {
		return 0, false
	}
	number, err := strconv.ParseFloat(match[1], 64)
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
		return 0, false
	}
	switch match[2] {
	case "", "pt", "bp":
		return number, true
	case "mm":
		return number * 72.27 / 25.4, true
	case "cm":
		return number * 72.27 / 2.54, true
	case "in":
		return number * 72.27, true
	case "em":
		return number * 10, true
	case "ex":
		return number * 4.3, true
	default:
		return number, true
	}
}

func formatTeXPoints(points float64) string {
	text := strconv.FormatFloat(points, 'f', 3, 64)
	text = strings.TrimRight(strings.TrimRight(text, "0"), ".")
	if text == "" || text == "-0" {
		text = "0"
	}
	return text + "pt"
}

func normalizeTeXTarget(target string) string {
	target = strings.TrimSpace(target)
	return strings.NewReplacer("{", "", "}", "").Replace(target)
}

var texSimpleLengthPattern = regexp.MustCompile(`^([+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+))\s*(pt|bp|mm|cm|in|em|ex)$`)

// texExpressionCSS handles ordinary dimensions and the simple \dimexpr
// arithmetic used by \parbox widths such as \dimexpr\linewidth-2\fboxsep\relax.
func (context *latexRenderContext) texExpressionCSS(source string) (string, bool) {
	source = strings.TrimSpace(source)
	if source == "" {
		return "", false
	}
	if strings.HasPrefix(source, `\dimexpr`) {
		expression := strings.TrimSpace(strings.TrimPrefix(source, `\dimexpr`))
		expression = strings.TrimSpace(strings.TrimSuffix(expression, `\relax`))
		return context.texDimexprCSS(expression)
	}
	if css, ok := texLengthCSS(source); ok {
		return css, true
	}
	if length, ok := context.texLengthTermCSS(source); ok {
		return length, true
	}
	return "", false
}

func (context *latexRenderContext) texLengthTermCSS(term string) (string, bool) {
	term = strings.TrimSpace(term)
	if term == "" {
		return "", false
	}
	switch term {
	case `\linewidth`, `\textwidth`, `\columnwidth`, `\hsize`:
		return "100%", true
	case `\fboxsep`:
		return formatTeXPoints(context.fboxSep), true
	}
	if match := regexp.MustCompile(`^([0-9]+(?:\.[0-9]*)?|\.[0-9]+)\s*\\fboxsep$`).FindStringSubmatch(term); match != nil {
		coefficient, _ := strconv.ParseFloat(match[1], 64)
		return formatTeXPoints(coefficient * context.fboxSep), true
	}
	if match := texSimpleLengthPattern.FindStringSubmatch(term); match != nil {
		number, _ := strconv.ParseFloat(match[1], 64)
		unit := match[2]
		if unit == "bp" || unit == "" {
			unit = "pt"
		}
		return fmt.Sprintf("%g%s", number, unit), true
	}
	return "", false
}

func (context *latexRenderContext) texDimexprCSS(expression string) (string, bool) {
	expression = strings.ReplaceAll(expression, " ", "")
	if expression == "" {
		return "", false
	}
	var terms []string
	var signs []byte
	position := 0
	for position < len(expression) {
		sign := byte('+')
		if expression[position] == '+' || expression[position] == '-' {
			sign = expression[position]
			position++
		}
		start := position
		for position < len(expression) && expression[position] != '+' && expression[position] != '-' {
			position++
		}
		term := expression[start:position]
		css, ok := context.texLengthTermCSS(term)
		if !ok {
			return "", false
		}
		if len(terms) == 0 && sign == '-' {
			css = "-" + css
			sign = '+'
		}
		terms = append(terms, css)
		signs = append(signs, sign)
	}
	if len(terms) == 0 {
		return "", false
	}
	if len(terms) == 1 {
		if signs[0] == '-' {
			return "calc(-1 * " + terms[0] + ")", true
		}
		return terms[0], true
	}
	var builder strings.Builder
	builder.WriteString("calc(")
	builder.WriteString(terms[0])
	for index := 1; index < len(terms); index++ {
		builder.WriteByte(' ')
		builder.WriteByte(signs[index])
		builder.WriteByte(' ')
		builder.WriteString(terms[index])
	}
	builder.WriteByte(')')
	return builder.String(), true
}

func parseTeXRule(source string, commandEnd int) (int, string) {
	cursor := commandEnd
	height := "0.4pt"
	for {
		position := skipTeXSpace(source, cursor)
		if position >= len(source) || source[position] == '\\' || source[position] == '}' {
			return cursor, height
		}
		remaining := source[position:]
		matched := false
		for _, key := range []string{"width", "height", "depth"} {
			if !strings.HasPrefix(remaining, key) {
				continue
			}
			afterKey := position + len(key)
			if afterKey < len(source) && (unicode.IsLetter(rune(source[afterKey])) || source[afterKey] == '@') {
				continue
			}
			after := skipTeXSpace(source, afterKey)
			if after < len(source) && source[after] == '=' {
				after = skipTeXSpace(source, after+1)
			}
			start := after
			for after < len(source) && !unicode.IsSpace(rune(source[after])) &&
				source[after] != '\\' && source[after] != '}' && source[after] != '{' {
				after++
			}
			value := source[start:after]
			if key == "height" && value != "" {
				height = canonicalCSSTeXDimension(value)
			}
			cursor = after
			matched = true
			break
		}
		if !matched {
			return cursor, height
		}
	}
}

func canonicalCSSTeXDimension(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if match := texSimpleLengthPattern.FindStringSubmatch(value); match != nil {
		unit := match[2]
		if unit == "bp" {
			unit = "pt"
		}
		return match[1] + unit
	}
	return value
}

func validTeXDimension(value string) bool {
	value = strings.TrimSpace(value)
	return value != "" && value != "0"
}

func (context *latexRenderContext) selectIfNum(source string, commandEnd int) (selected string, next, branchOffset int, ok bool) {
	condition, branchStart, ok := context.parseIfNumCondition(source, commandEnd)
	if !ok {
		return "", 0, 0, false
	}
	position := branchStart
	depth := 1
	alternative := -1
	end := -1
	for position < len(source) {
		relative := strings.IndexByte(source[position:], '\\')
		if relative < 0 {
			break
		}
		position += relative
		command, commandEnd := readTeXCommand(source, position)
		if commandEnd <= position {
			position++
			continue
		}
		if strings.HasPrefix(command, "if") {
			depth++
		} else if command == "fi" {
			depth--
			if depth == 0 {
				end = commandEnd
				break
			}
		} else if command == "else" && depth == 1 {
			alternative = position
		}
		position = commandEnd
	}
	if end < 0 {
		return "", 0, 0, false
	}
	trueEnd := end - len(`\fi`)
	falseStart := trueEnd
	selectedStart := branchStart
	if alternative >= 0 {
		trueEnd = alternative
		falseStart = alternative + len(`\else`)
	}
	if condition {
		selected = source[branchStart:trueEnd]
	} else if alternative >= 0 {
		selected = source[falseStart : end-len(`\fi`)]
		selectedStart = falseStart
	}
	return selected, end, selectedStart, true
}

func (context *latexRenderContext) parseIfNumCondition(source string, position int) (bool, int, bool) {
	first, position, ok := context.parseTeXNumberOperand(source, position)
	if !ok {
		return false, position, false
	}
	position = skipTeXSpace(source, position)
	if position >= len(source) {
		return false, position, false
	}
	relation := source[position]
	if relation != '<' && relation != '>' && relation != '=' {
		return false, position, false
	}
	position++
	second, position, ok := context.parseTeXNumberOperand(source, position)
	if !ok {
		return false, position, false
	}
	switch relation {
	case '<':
		return first < second, position, true
	case '>':
		return first > second, position, true
	default:
		return first == second, position, true
	}
}

func (context *latexRenderContext) parseTeXNumberOperand(source string, position int) (int, int, bool) {
	position = skipTeXSpace(source, position)
	if position >= len(source) {
		return 0, position, false
	}
	if source[position] == '{' {
		inner, end, ok := parseBraced(source, position)
		if !ok {
			return 0, position, false
		}
		value, valid := context.parseTeXInteger(inner)
		return value, end, valid
	}
	sign := 1
	if source[position] == '-' || source[position] == '+' {
		if source[position] == '-' {
			sign = -1
		}
		position++
		position = skipTeXSpace(source, position)
	}
	if position < len(source) && source[position] == '\\' {
		command, end := readTeXCommand(source, position)
		if command != "value" {
			return 0, position, false
		}
		cursor := skipTeXSpace(source, end)
		name, after, ok := parseBraced(source, cursor)
		if !ok {
			return 0, position, false
		}
		return sign * context.counterValue(strings.TrimSpace(name)), after, true
	}
	start := position
	for position < len(source) && source[position] >= '0' && source[position] <= '9' {
		position++
	}
	if start == position {
		return 0, position, false
	}
	value, _ := strconv.Atoi(source[start:position])
	return sign * value, position, true
}

func (context *latexRenderContext) parseTeXInteger(text string) (int, bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return 0, false
	}
	sign := 1
	if text[0] == '-' || text[0] == '+' {
		if text[0] == '-' {
			sign = -1
		}
		text = strings.TrimSpace(text[1:])
	}
	if strings.HasPrefix(text, `\value`) {
		commandEnd := len(`\value`)
		if commandEnd < len(text) && (unicode.IsLetter(rune(text[commandEnd])) || text[commandEnd] == '@') {
			return 0, false
		}
		cursor := skipTeXSpace(text, commandEnd)
		name, end, ok := parseBraced(text, cursor)
		if !ok || skipTeXSpace(text, end) != len(text) {
			return 0, false
		}
		return sign * context.counterValue(strings.TrimSpace(name)), true
	}
	for _, r := range text {
		if r < '0' || r > '9' {
			return 0, false
		}
	}
	value, err := strconv.Atoi(text)
	if err != nil {
		return 0, false
	}
	return sign * value, true
}

func (context *latexRenderContext) counterValue(name string) int {
	if name == "page" {
		if context.page <= 0 {
			return 1
		}
		return context.page
	}
	return 0
}

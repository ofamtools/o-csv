package formats

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"
)

func ParseDelim(value string) (rune, error) {
	aliases := map[string]rune{"": 0, "auto": 0, "comma": ',', ",": ',', "tab": '\t', `\t`: '\t', "\t": '\t', "semicolon": ';', ";": ';', "pipe": '|', "|": '|'}
	if d, ok := aliases[strings.ToLower(value)]; ok {
		return d, nil
	}
	r := []rune(value)
	if len(r) == 1 && r[0] != '"' && r[0] != '\n' && r[0] != '\r' {
		return r[0], nil
	}
	return 0, fmt.Errorf("--delim %q: one character, or comma, tab, semicolon, pipe", value)
}
func DelimName(d rune) string {
	names := map[rune]string{',': "comma", '\t': "tab", ';': "semicolon", '|': "pipe"}
	if s, ok := names[d]; ok {
		return s
	}
	return string(d)
}
func DetectDelim(sample []byte) rune {
	best, bestScore, bestFields := ',', 0, 1
	for _, d := range []rune{',', '\t', ';', '|'} {
		fields, score := delimiterScore(sample, d)
		if score > bestScore || score == bestScore && score > 0 && fields > bestFields {
			best, bestScore, bestFields = d, score, fields
		}
	}
	return best
}
func delimiterScore(sample []byte, delim rune) (int, int) {
	r := csv.NewReader(bytes.NewReader(sample))
	r.Comma, r.FieldsPerRecord, r.LazyQuotes = delim, -1, true
	counts := map[int]int{}
	for {
		row, err := r.Read()
		if err != nil {
			break
		}
		counts[len(row)]++
	}
	return bestCount(counts)
}
func bestCount(counts map[int]int) (int, int) {
	fields, score := 1, 0
	for n, c := range counts {
		if n > 1 && (c > score || c == score && n > fields) {
			fields, score = n, c
		}
	}
	return fields, score
}

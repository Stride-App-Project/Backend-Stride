package util

import "strings"

// EscapeLike membuat teks aman dipakai di pencarian LIKE/ILIKE:
// tanda % dan _ yang diketik user dianggap huruf biasa, bukan wildcard.
func EscapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

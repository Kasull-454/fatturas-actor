package fattura

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// Cents legge un importo dell'XML ("1234.5", "-12.00", "0.12345678") in
// centesimi, arrotondando a metà per eccesso. Vuoto o non valido è 0.
func Cents(s string) int64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	neg := false
	switch s[0] {
	case '-':
		neg, s = true, s[1:]
	case '+':
		s = s[1:]
	}
	intPart, frac, _ := strings.Cut(s, ".")
	if intPart == "" {
		intPart = "0"
	}
	n, err := strconv.ParseInt(intPart, 10, 64)
	if err != nil {
		return 0
	}
	frac += "000"
	c, err := strconv.ParseInt(frac[:2], 10, 64)
	if err != nil {
		return 0
	}
	v := n*100 + c
	if frac[2] >= '5' && frac[2] <= '9' {
		v++
	}
	if neg {
		v = -v
	}
	return v
}

// Float legge un numero dell'XML (quantità, percentuali, prezzi).
func Float(s string) float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0
	}
	return v
}

// Date legge una data dell'XML (AAAA-MM-GG).
func Date(s string) time.Time {
	s = strings.TrimSpace(s)
	if len(s) > 10 {
		s = s[:10]
	}
	t, err := time.ParseInLocation("2006-01-02", s, time.Local)
	if err != nil {
		return time.Time{}
	}
	return t
}

// FormatDate è la data all'italiana (GG-MM-AAAA, come nel foglio di stile
// AssoSoftware), o il testo com'era se non è una data.
func FormatDate(s string) string {
	t := Date(s)
	if t.IsZero() {
		return s
	}
	return t.Format("02-01-2006")
}

// Euro scrive centesimi come "1.234,56".
func Euro(cents int64) string {
	neg := cents < 0
	if neg {
		cents = -cents
	}
	i, f := cents/100, cents%100
	s := groupThousands(strconv.FormatInt(i, 10)) + "," + pad2(f)
	if neg {
		s = "-" + s
	}
	return s
}

// Number scrive un numero dell'XML all'italiana, con almeno min e al più
// max decimali: "1234.50000000" → "1.234,50".
func Number(s string, minDec, maxDec int) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return s
	}
	return FormatFloat(v, minDec, maxDec)
}

// FormatFloat scrive v all'italiana, con almeno minDec e al più maxDec
// decimali.
func FormatFloat(v float64, minDec, maxDec int) string {
	neg := v < 0
	v = math.Abs(v)
	t := strconv.FormatFloat(v, 'f', maxDec, 64)
	ip, fp, _ := strings.Cut(t, ".")
	fp = strings.TrimRight(fp, "0")
	for len(fp) < minDec {
		fp += "0"
	}
	out := groupThousands(ip)
	if fp != "" {
		out += "," + fp
	}
	if neg && strings.Trim(out, "0,.") != "" {
		out = "-" + out
	}
	return out
}

func groupThousands(s string) string {
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	pre := len(s) % 3
	if pre > 0 {
		b.WriteString(s[:pre])
	}
	for i := pre; i < len(s); i += 3 {
		if b.Len() > 0 {
			b.WriteByte('.')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

func pad2(n int64) string {
	if n < 10 {
		return "0" + strconv.FormatInt(n, 10)
	}
	return strconv.FormatInt(n, 10)
}

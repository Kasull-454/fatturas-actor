package fattura

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

// ErrNonFattura dice che il file è un XML, ma non una fattura: una ricevuta
// dello SdI, un metadato, un altro documento.
var ErrNonFattura = errors.New("non è una fattura elettronica")

// Load legge una fattura da un file .xml o .xml.p7m.
func Load(path string) (*FatturaElettronica, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(data)
}

// Parse legge una fattura: XML, oppure busta CAdES (.p7m) in DER o in
// base64.
func Parse(data []byte) (*FatturaElettronica, error) {
	x, err := Unwrap(data)
	if err != nil {
		return nil, err
	}
	dec := xml.NewDecoder(bytes.NewReader(x))
	dec.CharsetReader = charsetReader
	dec.Strict = false
	var f FatturaElettronica
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("XML non valido: %w", err)
	}
	if !strings.HasPrefix(f.XMLName.Local, "FatturaElettronica") {
		return nil, ErrNonFattura
	}
	if f.XMLName.Local == "FatturaElettronicaSemplificata" {
		return nil, errors.New("fattura semplificata (FSM10): non ancora supportata")
	}
	if len(f.Bodies) == 0 {
		return nil, errors.New("la fattura non ha nessun corpo (FatturaElettronicaBody)")
	}
	return &f, nil
}

// Unwrap dà l'XML di un file: lo stesso se è già XML, quello firmato se è
// una busta .p7m.
func Unwrap(data []byte) ([]byte, error) {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	if t := bytes.TrimLeft(data, " \t\r\n"); len(t) > 0 && t[0] == '<' {
		return t, nil
	}
	// .p7m in base64 (alcuni gestionali e le PEC li salvano così).
	if t := bytes.TrimSpace(data); len(t) > 0 && isBase64(t) {
		clean := bytes.Map(func(r rune) rune {
			if r == '\r' || r == '\n' || r == ' ' || r == '\t' {
				return -1
			}
			return r
		}, t)
		if dec, err := base64.StdEncoding.DecodeString(string(clean)); err == nil {
			data = dec
		}
	}
	if x := fromCMS(data); x != nil {
		return bytes.TrimPrefix(x, []byte("\xef\xbb\xbf")), nil
	}
	// Ultima possibilità: l'XML è nella busta in un pezzo solo.
	if i := bytes.Index(data, []byte("<?xml")); i >= 0 {
		if j := bytes.LastIndex(data, []byte("FatturaElettronica>")); j > i {
			return data[i : j+len("FatturaElettronica>")], nil
		}
	}
	return nil, errors.New("formato non riconosciuto: né XML né busta .p7m")
}

func isBase64(b []byte) bool {
	n := min(len(b), 512)
	for _, c := range b[:n] {
		switch {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9',
			c == '+', c == '/', c == '=', c == '\r', c == '\n':
		default:
			return false
		}
	}
	return true
}

// fromCMS cerca nella busta PKCS#7 (BER: lunghezze anche indefinite, OCTET
// STRING anche spezzate in pezzi) il contenuto firmato che è una fattura.
func fromCMS(data []byte) []byte {
	var found []byte
	var walk func(b []byte, depth int)
	walk = func(b []byte, depth int) {
		for len(b) > 0 && found == nil && depth < 64 {
			tag, constructed, content, rest, ok := berNext(b)
			if !ok {
				return
			}
			if tag == 0x04 { // OCTET STRING
				v := content
				if constructed {
					v = octets(content, 0)
				}
				if bytes.Contains(v, []byte("FatturaElettronicaHeader")) {
					found = v
					return
				}
			} else if constructed {
				walk(content, depth+1)
			}
			b = rest
		}
	}
	walk(data, 0)
	return found
}

// octets concatena i pezzi di una OCTET STRING costruita.
func octets(b []byte, depth int) []byte {
	var out []byte
	for len(b) > 0 && depth < 64 {
		tag, constructed, content, rest, ok := berNext(b)
		if !ok {
			break
		}
		if tag == 0x04 {
			if constructed {
				out = append(out, octets(content, depth+1)...)
			} else {
				out = append(out, content...)
			}
		}
		b = rest
	}
	return out
}

// berNext legge un elemento BER: il primo byte del tag senza il bit
// "costruito" (0x04 è OCTET STRING), se è costruito, il contenuto e il resto.
func berNext(b []byte) (tag byte, constructed bool, content, rest []byte, ok bool) {
	if len(b) < 2 {
		return
	}
	if b[0] == 0 && b[1] == 0 { // fine di un contenuto a lunghezza indefinita
		return
	}
	id := b[0]
	constructed = id&0x20 != 0
	tag = id &^ 0x20 // classe e numero, senza il bit "costruito"
	i := 1
	if id&0x1f == 0x1f { // tag lungo
		for i < len(b) && b[i]&0x80 != 0 {
			i++
		}
		i++
	}
	if i >= len(b) {
		return
	}
	l := int(b[i])
	i++
	if l == 0x80 { // indefinita: fino a 00 00, contando gli annidati
		if !constructed {
			return
		}
		end := indefiniteEnd(b[i:], 0)
		if end < 0 {
			return
		}
		return tag, constructed, b[i : i+end], b[i+end+2:], true
	}
	if l&0x80 != 0 {
		n := l & 0x7f
		if n > 4 || i+n > len(b) {
			return
		}
		l = 0
		for _, c := range b[i : i+n] {
			l = l<<8 | int(c)
		}
		i += n
	}
	if l < 0 || i+l > len(b) {
		return
	}
	return tag, constructed, b[i : i+l], b[i+l:], true
}

// indefiniteEnd è dove finisce un contenuto a lunghezza indefinita (la
// posizione dello 00 00 che lo chiude), o -1.
func indefiniteEnd(b []byte, depth int) int {
	pos := 0
	for depth < 64 {
		if len(b)-pos < 2 {
			return -1
		}
		if b[pos] == 0 && b[pos+1] == 0 {
			return pos
		}
		_, _, _, rest, ok := berNext(b[pos:])
		if !ok {
			return -1
		}
		pos = len(b) - len(rest)
	}
	return -1
}

// charsetReader accetta le codifiche che si trovano nelle fatture oltre a
// UTF-8: ISO-8859-1 (Latin-1), ISO-8859-15 e Windows-1252.
func charsetReader(label string, in io.Reader) (io.Reader, error) {
	switch strings.ToLower(strings.TrimSpace(label)) {
	case "utf-8", "utf8", "":
		return in, nil
	case "iso-8859-1", "iso8859-1", "latin1", "latin-1":
		return charmap.ISO8859_1.NewDecoder().Reader(in), nil
	case "iso-8859-15", "latin9":
		return charmap.ISO8859_15.NewDecoder().Reader(in), nil
	case "windows-1252", "cp1252":
		return charmap.Windows1252.NewDecoder().Reader(in), nil
	}
	return nil, fmt.Errorf("codifica %q non supportata", label)
}

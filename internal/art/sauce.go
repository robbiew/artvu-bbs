package art

import (
	"encoding/binary"
	"strings"
)

type Sauce struct {
	Present                                  bool
	Title, Author, Group, Date, Font         string
	Width, Height, DataType, FileType, Flags int
	Comments                                 []string
}

func ParseSauce(data []byte) (Sauce, []byte) {
	s := Sauce{}
	if len(data) < 128 || string(data[len(data)-128:len(data)-121]) != "SAUCE00" {
		return s, data
	}
	r := data[len(data)-128:]
	body := data[:len(data)-128]
	text := func(b []byte) string { return strings.TrimRight(string(b), " \x00") }
	s = Sauce{Present: true, Title: text(r[7:42]), Author: text(r[42:62]), Group: text(r[62:82]), Date: text(r[82:90]), DataType: int(r[94]), FileType: int(r[95]), Width: int(binary.LittleEndian.Uint16(r[96:98])), Height: int(binary.LittleEndian.Uint16(r[98:100])), Flags: int(r[105]), Font: text(r[106:128])}
	n := int(r[104])
	size := 5 + 64*n
	if n > 0 && len(body) >= size && string(body[len(body)-size:len(body)-size+5]) == "COMNT" {
		c := body[len(body)-size+5:]
		for i := 0; i < n; i++ {
			s.Comments = append(s.Comments, text(c[i*64:(i+1)*64]))
		}
		body = body[:len(body)-size]
	}
	return s, []byte(strings.TrimRight(string(body), "\x1a"))
}

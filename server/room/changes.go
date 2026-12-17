package room

import (
	"encoding/json"
	"errors"
	"unicode/utf16"
)

// maxCodeUnits caps the size of one language's code, in UTF-16 code units
// (about 1 MB of ASCII).
const maxCodeUnits = 1 << 20

var errBadChanges = errors.New("malformed code changes")

// applyChanges applies a CodeMirror ChangeSet, in the JSON form that
// ChangeSet.toJSON produces, to doc and returns the new text.
//
// The JSON is a list of sections. A number keeps that many characters. A
// list [n, line1, line2, ...] removes n characters and inserts the lines,
// joined by "\n". Lengths count UTF-16 code units, as CodeMirror does, and
// the sections must cover the whole document.
func applyChanges(doc string, raw json.RawMessage) (string, error) {
	var sections []json.RawMessage
	if err := json.Unmarshal(raw, &sections); err != nil {
		return "", errBadChanges
	}
	src := utf16.Encode([]rune(doc))
	out := make([]uint16, 0, len(src))
	pos := 0
	for _, section := range sections {
		var keep int
		if err := json.Unmarshal(section, &keep); err == nil {
			if keep < 0 || pos+keep > len(src) {
				return "", errBadChanges
			}
			out = append(out, src[pos:pos+keep]...)
			pos += keep
			continue
		}

		var replace []json.RawMessage
		if err := json.Unmarshal(section, &replace); err != nil || len(replace) == 0 {
			return "", errBadChanges
		}
		var remove int
		if err := json.Unmarshal(replace[0], &remove); err != nil || remove < 0 || pos+remove > len(src) {
			return "", errBadChanges
		}
		pos += remove
		for i, line := range replace[1:] {
			var text string
			if err := json.Unmarshal(line, &text); err != nil {
				return "", errBadChanges
			}
			if i > 0 {
				out = append(out, '\n')
			}
			out = append(out, utf16.Encode([]rune(text))...)
		}
		if len(out) > maxCodeUnits {
			return "", errTooLarge
		}
	}
	if pos != len(src) {
		return "", errBadChanges
	}
	return string(utf16.Decode(out)), nil
}

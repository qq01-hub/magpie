package gateway

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
)

// Gemini's JSON thoughtSignature is a bytes field, so even an opaque relay
// envelope must be standard base64 on the wire (#6540). Its original text
// follows this mark inside the encoded bytes and is restored on the way in
const geminiWireMark = "magpie:thought-signature:v1:"

func geminiWireSignature(sig string) string {
	b, err := base64.StdEncoding.DecodeString(sig)
	if err == nil && base64.StdEncoding.EncodeToString(b) == sig && !bytes.HasPrefix(b, []byte(geminiWireMark)) {
		return sig
	}
	// A real signature whose bytes begin with our mark is escaped too, so
	// unpacking exactly one layer never mistakes it for one we wrapped
	return base64.StdEncoding.EncodeToString([]byte(geminiWireMark + sig))
}

func geminiUnwireSignature(sig string) string {
	b, err := base64.StdEncoding.DecodeString(sig)
	if err == nil && base64.StdEncoding.EncodeToString(b) == sig && bytes.HasPrefix(b, []byte(geminiWireMark)) {
		return string(b[len(geminiWireMark):])
	}
	return sig
}

const (
	geminiWireOther = iota
	geminiWireRoot
	geminiWireResponse
	geminiWireCandidates
	geminiWireCandidate
	geminiWireContent
	geminiWireParts
	geminiWirePart
)

type geminiWireScope struct {
	kind  byte
	place int
	key   bool
	field string
}

// geminiSignatureWire only holds a part's signature string. Ordinary text,
// images and tool arguments keep streaming, including in a whole JSON reply
// too large to keep for inspection. A field of the same name under a tool's
// args is data, never a Gemini signature
type geminiSignatureWire struct {
	by              string
	stack           []geminiWireScope
	quoted, escaped bool
	key, signature  bool
	token           []byte
}

func (t *geminiSignatureWire) child(kind byte) int {
	if len(t.stack) == 0 {
		return geminiWireRoot
	}
	p := t.stack[len(t.stack)-1]
	switch {
	case p.place == geminiWireRoot && p.kind == '[' && kind == '{':
		return geminiWireRoot // streamGenerateContent's JSON array
	case p.place == geminiWireRoot && p.field == "response" && kind == '{':
		return geminiWireResponse
	case (p.place == geminiWireRoot || p.place == geminiWireResponse) && p.field == "candidates" && kind == '[':
		return geminiWireCandidates
	case p.place == geminiWireCandidates && p.kind == '[' && kind == '{':
		return geminiWireCandidate
	case p.place == geminiWireCandidate && p.field == "content" && kind == '{':
		return geminiWireContent
	case p.place == geminiWireContent && p.field == "parts" && kind == '[':
		return geminiWireParts
	case p.place == geminiWireParts && p.kind == '[' && kind == '{':
		return geminiWirePart
	}
	return geminiWireOther
}

func (t *geminiSignatureWire) write(b []byte) []byte {
	out := make([]byte, 0, len(b))
	for _, c := range b {
		if t.quoted {
			if t.signature || t.key && len(t.token) < 128 {
				t.token = append(t.token, c)
			}
			if !t.signature {
				out = append(out, c)
			}
			if t.escaped {
				t.escaped = false
				continue
			}
			if c == '\\' {
				t.escaped = true
				continue
			}
			if c != '"' {
				continue
			}
			t.quoted = false
			if t.key {
				p := &t.stack[len(t.stack)-1]
				p.field = ""
				json.Unmarshal(t.token, &p.field)
				p.key = false
			} else if t.signature {
				var sig string
				if json.Unmarshal(t.token, &sig) == nil {
					noteSigner(sig, t.by)
					if wire := geminiWireSignature(sig); wire != sig {
						encoded, _ := marshalPlain(wire)
						out = append(out, encoded...)
					} else {
						out = append(out, t.token...)
					}
				} else {
					out = append(out, t.token...)
				}
			}
			t.token = t.token[:0]
			t.key, t.signature = false, false
			continue
		}
		switch c {
		case '"':
			t.quoted = true
			if len(t.stack) > 0 {
				p := t.stack[len(t.stack)-1]
				t.key = p.kind == '{' && p.key
				t.signature = !t.key && p.place == geminiWirePart && p.field == "thoughtSignature"
			}
			if t.key || t.signature {
				t.token = append(t.token[:0], c)
			}
		case '{', '[':
			t.stack = append(t.stack, geminiWireScope{kind: c, place: t.child(c), key: c == '{'})
		case '}', ']':
			if len(t.stack) > 0 {
				t.stack = t.stack[:len(t.stack)-1]
			}
		case ',':
			if len(t.stack) > 0 {
				p := &t.stack[len(t.stack)-1]
				p.key, p.field = p.kind == '{', ""
			}
		}
		if !t.signature {
			out = append(out, c)
		}
	}
	return out
}

func (t *geminiSignatureWire) flush() []byte {
	if !t.signature {
		return nil
	}
	// A truncated JSON string stays truncated; it cannot be repaired into
	// a signature the upstream never finished
	out := t.token
	t.token = nil
	return out
}

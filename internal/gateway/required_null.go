package gateway

import (
	"bytes"
	"encoding/json"

	"github.com/yetone/magpie/internal/lazyre"
	"github.com/yetone/magpie/internal/provider"
)

// Claude Code's tools that take no arguments carry their schema with
// required as null, and a schema can leave required out altogether; JSON
// Schema wants an array in both places, and a strict validator turns the
// whole request away for either ("Invalid schema for function 'CronList':
// at '/required': null is not of type \"array\""). xAI's own API has taken
// them filled from the start (xaiBody, #3392); a relay that validates on
// its own refuses them however it is asked, its Chat API and its Messages
// alike (agentrouter's Chat and Messages share one validator). Such an
// upstream is asked once more with every object node's required filled
// (toolsRequiredFilled), and so from then on for that provider on that API.

// requiredNullRefusal is an upstream refusing a tool's schema for a
// required that is null, named by its validator's path.
var requiredNullRefusal = lazyre.New(`(?i)required.{0,2}: null is not of type .{0,2}array`)

// requiredNullRefused is how unfit remembers a provider refusing one: the
// provider's validator, not a model, turns it away.
const requiredNullRefused = "tools[].required"

// fillsRequired reports whether p's requests on proto go with every tool
// schema's required filled.
func (s *Server) fillsRequired(p provider.Provider, proto provider.Protocol) bool {
	// xAI's own API gets them filled from the start (xaiBody)
	return p.VendorHost() != "api.x.ai" && !s.fits(p.ID, requiredNullRefused, proto)
}

// requiredFilledReq is a translated request whose tool schemas have every
// object node's required filled, and whether any was changed.
func requiredFilledReq(req *Request) (*Request, bool) {
	var tools []Tool
	for i, t := range req.Tools {
		s, changed := requiredFilledSchema(t.Schema)
		if !changed {
			continue
		}
		if tools == nil {
			tools = append([]Tool(nil), req.Tools...)
		}
		tools[i].Schema = s
	}
	if tools == nil {
		return req, false
	}
	r := *req
	r.Tools = tools
	return &r, true
}

// requiredFilledSchema is a tool's schema with every object node's
// required filled (fillRequired), and whether it changed.
func requiredFilledSchema(schema []byte) ([]byte, bool) {
	if len(schema) == 0 || !bodyHas(schema, `"properties"`) && !bodyHas(schema, `"type"`) {
		return schema, false
	}
	dec := json.NewDecoder(bytes.NewReader(schema))
	dec.UseNumber()
	var v any
	if dec.Decode(&v) != nil {
		return schema, false
	}
	if !fillRequired(v) {
		return schema, false
	}
	out, err := marshalPlain(v)
	if err != nil {
		return schema, false
	}
	return out, true
}

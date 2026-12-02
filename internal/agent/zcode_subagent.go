package agent

import (
	"encoding/json"
	"errors"

	"github.com/yetone/magpie/internal/edit"
)

const zcodeOverrides = "builtInModelSelectionOverrides"

var zcodeRoles = [...]string{zcodeOverrides + ".general-purpose", zcodeOverrides + ".Explore"}

// The single picker describes both built-ins only while they agree.
func zcodeSubagentModel(path string) string {
	var model string
	for i, role := range zcodeRoles {
		p, _ := edit.GetJSON(path, role+".providerId")
		m, _ := edit.GetJSON(path, role+".modelId")
		if p != magpieID || m == "" || i > 0 && m != model {
			return ""
		}
		model = m
	}
	return model
}

// Keep each built-in's original selection, including model-specific options.
// Other roles may be added or changed in ZCode while the picker is set.
func zcodeSetSubagents(path, model string) error {
	key := "zcode.subagents:" + path
	stashMu.Lock()
	defer stashMu.Unlock()
	m := stashLoad()
	backup := m[key]
	if backup == "" && model == "" {
		return nil
	}
	raw, err := edit.Read(path)
	if err != nil {
		return err
	}
	var was map[string]json.RawMessage
	if backup != "" {
		if err := json.Unmarshal([]byte(backup), &was); err != nil {
			return err
		}
	} else {
		was = map[string]json.RawMessage{}
		if v, ok := edit.GetJSONRaw(path, zcodeOverrides); ok {
			var roles map[string]json.RawMessage
			if json.Unmarshal([]byte(v), &roles) != nil || roles == nil {
				return errors.New("ZCode's builtInModelSelectionOverrides must be an object")
			}
			was[zcodeOverrides] = json.RawMessage(`{}`)
		}
		for _, role := range zcodeRoles {
			if v, ok := edit.GetJSONRaw(path, role); ok {
				was[role] = json.RawMessage(v)
			}
		}
	}
	var set []edit.KV
	var del []string
	for _, role := range zcodeRoles {
		if model != "" {
			set = append(set, edit.KV{Path: role + ".providerId", Value: magpieID}, edit.KV{Path: role + ".modelId", Value: model})
		} else if p, _ := edit.GetJSON(path, role+".providerId"); p == magpieID {
			current, _ := edit.GetJSONRaw(path, role)
			var fields, original map[string]json.RawMessage
			if err := json.Unmarshal([]byte(current), &fields); err != nil {
				return err
			}
			if prior := was[role]; prior != nil {
				if err := json.Unmarshal(prior, &original); err != nil || original == nil {
					set = append(set, edit.KV{Path: role, Value: prior})
					continue
				}
			}
			for _, key := range []string{"providerId", "modelId"} {
				if value, ok := original[key]; ok {
					fields[key] = value
				} else {
					delete(fields, key)
				}
			}
			if len(fields) > 0 || was[role] != nil {
				set = append(set, edit.KV{Path: role, Value: fields})
			} else {
				del = append(del, role)
			}
		}
	}
	out, err := edit.PatchJSON(raw, set, del)
	if err != nil {
		return err
	}
	if model == "" && was[zcodeOverrides] == nil {
		var state struct {
			Roles map[string]json.RawMessage `json:"builtInModelSelectionOverrides"`
		}
		if json.Unmarshal(out, &state) == nil && len(state.Roles) == 0 {
			out, err = edit.PatchJSON(out, nil, []string{zcodeOverrides})
			if err != nil {
				return err
			}
		}
	}
	if backup == "" {
		b, err := json.Marshal(was)
		if err != nil {
			return err
		}
		m[key] = string(b)
		if err := stashWrite(m); err != nil {
			return err
		}
	}
	if err := edit.WriteAtomic(path, out); err != nil {
		return err
	}
	if model == "" {
		delete(m, key)
		return stashWrite(m)
	}
	return nil
}

package provider

import "github.com/yetone/magpie/internal/catalog"

// AudioModels lists the models made for the speech and transcription APIs,
// apart from chat models that merely take or give audio, under their local
// ids and display names. Like Available it keeps models visible while the
// provider is off; callers offering them for use apply the serving filters
func (p Provider) AudioModels() []catalog.Model {
	var available []catalog.Model
	if !p.ListsOff() {
		available = p.Available()
	}
	return p.AudioModelsWithAvailable(available)
}

// AudioModelsWithAvailable lists the audio models from available along with
// the provider's other audio sources. Use it when the provider listing is
// already in hand, so drawing the editor does not build Available twice.
func (p Provider) AudioModelsWithAvailable(available []catalog.Model) []catalog.Model {
	var out []catalog.Model
	seen, names := map[string]bool{}, p.ModelNames()
	add := func(m catalog.Model) {
		own := p.OwnModelID(m.ID)
		if m.Serves == "" {
			m.Serves = catalog.ServesOf(own)
		}
		if m.Serves != catalog.ServesSpeech && m.Serves != catalog.ServesTranscription {
			return
		}
		m.ID = p.ListedModelID(own)
		if seen[m.ID] {
			return
		}
		seen[m.ID] = true
		if name := names[m.ID]; name != "" {
			m.Name = name
		} else if m.Name == "" || m.Name == own {
			m.Name = m.ID
		}
		out = append(out, m)
	}
	if !p.ListsOff() {
		for _, m := range catalog.LiveServing(p.ID, "") {
			add(m)
		}
		for _, kind := range []string{catalog.ServesTranscription, catalog.ServesSpeech} {
			for _, m := range p.PlanRetrieval(kind) {
				add(m)
			}
		}
		for _, m := range available {
			add(m)
		}
		// A plugin's chat catalog drops audio-only output and empty output
		// (WorkBuddy's TTS and transcription), so read its model snapshot too
		if p.IsPlugin() {
			for _, m := range p.Account.plugin.Models {
				add(catalog.Model{ID: m.ID, Name: m.Name})
			}
		}
	}
	for _, id := range p.Models {
		add(catalog.Model{ID: id})
	}
	return out
}

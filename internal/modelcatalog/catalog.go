// Package modelcatalog describes model profiles and which ones the Vetch guest packages.
package modelcatalog

type Model struct {
	ID            string
	File          string
	SHA256        string
	CPUMillis     int32
	MemoryBytes   int64
	ContextTokens int32
	Packaged      bool
}

var models = []Model{
	{
		ID:            "Qwen/Qwen3-0.6B",
		File:          "Qwen3-0.6B-Q8_0.gguf",
		SHA256:        "9465e63a22add5354d9bb4b99e90117043c7124007664907259bd16d043bb031",
		CPUMillis:     1000,
		MemoryBytes:   2147483648,
		ContextTokens: 2048,
		Packaged:      true,
	},
	{
		ID:            "HuggingFaceTB/SmolLM2-360M-Instruct",
		File:          "SmolLM2-360M-Instruct-Q8_0.gguf",
		SHA256:        "c004ac34cce45e03e4452bca472535bc371fcb0d07ae560bba2c57ce4a284b7b",
		CPUMillis:     1000,
		MemoryBytes:   2147483648,
		ContextTokens: 2048,
		Packaged:      false,
	},
}

func List() []Model {
	return append([]Model(nil), models...)
}

func Find(id string) (Model, bool) {
	for _, model := range models {
		if model.ID == id {
			return model, true
		}
	}
	return Model{}, false
}

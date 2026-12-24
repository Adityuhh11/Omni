package asr

import (
	"fmt"

	"omni/internal/enginesetup"
)

// Choice is a speech model the person can download. Words per error comes from the model's published word error rate on
// LibriSpeech test-clean (clear read speech; everyday dictation makes more mistakes), so the page can say "about 1 in 63
// words wrong".
type Choice struct {
	ID, Name, About string
	File            enginesetup.Artifact
	WordsPerError   int
	// GPUOnly is a model too slow on the processor for dictation: Whisper turbo took 8 s for 11 s of speech on the
	// development machine's processor, Parakeet Light 0.8 s.
	GPUOnly bool
	// Live is a model that can also write down words while they are spoken (live.go).
	Live bool
}

// Models are the speech models on offer, the default first. The files are handy-computer's GGUF conversions for
// transcribe.cpp, pinned to a revision and checked by SHA-256.
var Models = []Choice{
	{
		ID: "parakeet-light", Name: "Parakeet Light", About: "English. Quick on any computer, with or without a graphics card.",
		WordsPerError: 63, Live: true,
		File: enginesetup.Artifact{
			Name:   "Parakeet Light (Parakeet Unified English 0.6B, Q5_K_M)",
			URL:    "https://huggingface.co/handy-computer/parakeet-unified-en-0.6b-gguf/resolve/843b1b175ace04f5a89d379c79e2518c0d065b25/parakeet-unified-en-0.6b-Q5_K_M.gguf",
			Size:   540795264,
			SHA256: "f9def6f9b4e83ab7d006df3e1b676dfa1f973a3b6da232a9c99fcaa66bcd2836",
		},
	},
	{
		ID: "parakeet", Name: "Parakeet", About: "English. The larger build of the same model; slower on the processor.",
		WordsPerError: 62, Live: true,
		File: enginesetup.Artifact{
			Name:   "Parakeet (Parakeet Unified English 0.6B, Q8_0)",
			URL:    "https://huggingface.co/handy-computer/parakeet-unified-en-0.6b-gguf/resolve/843b1b175ace04f5a89d379c79e2518c0d065b25/parakeet-unified-en-0.6b-Q8_0.gguf",
			Size:   731357568,
			SHA256: "4b50b6dd862bf6e346929aaf4f5eaacec003bfa3f56462d6c874b41ef2f38795",
		},
	},
	{
		ID: "whisper-turbo", Name: "Whisper Large v3 Turbo", About: "English. Needs a graphics card.",
		WordsPerError: 50, GPUOnly: true,
		File: enginesetup.Artifact{
			Name:   "Whisper Large v3 Turbo (Q8_0)",
			URL:    "https://huggingface.co/handy-computer/whisper-large-v3-turbo-gguf/resolve/18ada752005f5fddef499256f9a458d0b37a203a/whisper-large-v3-turbo-Q8_0.gguf",
			Size:   886381728,
			SHA256: "257aa7ec9121c22c167d5e2c49e3e76b4ba0e6e27ebc13074eba0a80f8190220",
		},
	},
}

// Find returns the model with this id.
func Find(id string) (Choice, error) {
	for _, c := range Models {
		if c.ID == id {
			return c, nil
		}
	}
	return Choice{}, fmt.Errorf("no speech model %q", id)
}

// Licenses are where each model's licence is, for the page to link: Parakeet is under NVIDIA's Open Model License,
// Whisper under MIT, and transcribe.cpp under MIT.
var Licenses = map[string]string{
	"parakeet-light": "https://www.nvidia.com/en-us/agreements/enterprise-software/nvidia-open-model-license/",
	"parakeet":       "https://www.nvidia.com/en-us/agreements/enterprise-software/nvidia-open-model-license/",
	"whisper-turbo":  "https://github.com/openai/whisper/blob/main/LICENSE",
}

// Hosts are the servers a download talks to, for the page to show before the person agrees.
var Hosts = []string{"github.com", "huggingface.co"}

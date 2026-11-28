package asr

// Backend is where a model runs, as transcribe.cpp's transcribe_backend_request numbers it.
type Backend int32

const (
	Auto   Backend = 0 // the discrete graphics card, then an integrated one, then the processor
	CPU    Backend = 1
	Metal  Backend = 2
	Vulkan Backend = 3
)

// SampleRate is the only audio the models take: 16 kHz mono float32 in [-1, 1].
const SampleRate = 16000

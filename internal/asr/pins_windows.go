package asr

import "omni/internal/enginesetup"

// Runtime is transcribe.cpp's Windows build: transcribe.dll and ggml, with the processor backends for each kind of x86
// processor and Vulkan for any graphics card. The archive wraps everything in one folder.
var Runtime = enginesetup.Artifact{
	Name:   "transcribe.cpp 0.5.1 (Vulkan)",
	URL:    "https://github.com/handy-computer/transcribe.cpp/releases/download/v0.5.1/transcribe-native-0.5.1-windows-x86_64-cpu-vulkan.tar.gz",
	Size:   17824610,
	SHA256: "166c38a7f65bed1ee2d6e7b688e7e99da3092469e185ecb1edd618231164bf86",
	Strip:  true,
}

// libName is the library inside the runtime's folder.
const libName = "transcribe.dll"

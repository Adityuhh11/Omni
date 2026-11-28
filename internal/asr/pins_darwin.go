package asr

import "omni/internal/enginesetup"

// Runtime is not pinned on a Mac yet: dictation's Mac milestone pins the Metal build.
var Runtime enginesetup.Artifact

// libName is the library inside the runtime's folder.
const libName = "libtranscribe.dylib"

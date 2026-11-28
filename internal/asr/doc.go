// Package asr is speech-to-text: it runs Parakeet and Whisper models through transcribe.cpp, one ggml runtime for every
// speech model, on the graphics card or the processor.
//
// The library is loaded only in a child process (`omni asr`), never in the launcher: registering a GPU backend runs driver
// code, and a crash there must not take the launcher with it.
package asr

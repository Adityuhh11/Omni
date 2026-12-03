package aitools

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"omni/internal/audio"
	"omni/internal/chat"
)

const (
	dictationResults = 30
	transcriptChars  = 60_000 // about an hour of speech
)

func (d Deps) dictationTools() []chat.Local {
	group := chat.Local{Group: "dictation", GroupTitle: "Dictation",
		Prompt: "You can search what the person dictated with search_dictations, and turn a WAV recording on this computer into text with transcribe_audio."}
	var out []chat.Local
	if d.DictationHistory != nil {
		search := group
		search.Busy = "Searching your dictations"
		search.Def = chat.ObjectTool("search_dictations", "Find what the person dictated, newest first: each with when, where it went and the "+
			"text. Matches words.", map[string]string{"query": "words it contains, or empty for the newest"})
		search.Run = d.searchDictations
		out = append(out, search)
	}
	if d.Transcribe != nil {
		transcribe := group
		transcribe.Busy = "Transcribing a recording"
		transcribe.Def = chat.ObjectTool("transcribe_audio", "Turn a WAV recording on this computer into text with the speech model on this computer.",
			map[string]string{"path": "the full path of the .wav file"}, "path")
		transcribe.Run = d.transcribeAudio
		out = append(out, transcribe)
	}
	return out
}

func (d Deps) searchDictations(_ context.Context, args map[string]string) (string, []chat.Source, error) {
	h := d.DictationHistory()
	if h == nil {
		return "The person keeps no dictation history: it is off in Omni's settings, under Dictation.", nil, nil
	}
	found, err := h.Search(args["query"], dictationResults)
	if err != nil {
		return "", nil, err
	}
	if len(found) == 0 {
		return "No dictation matches “" + args["query"] + "”.", nil, nil
	}
	var b strings.Builder
	for _, e := range found {
		where := e.App
		if e.Site != "" {
			where += ", " + e.Site
		}
		fmt.Fprintf(&b, "- %s, into %s: %s\n", e.At.Local().Format("Mon 2 Jan 2006 15:04"), where, cut(e.Text, 2000))
	}
	return b.String(), nil, nil
}

func (d Deps) transcribeAudio(ctx context.Context, args map[string]string) (string, []chat.Source, error) {
	path := strings.Trim(strings.TrimSpace(args["path"]), `"`)
	if !filepath.IsAbs(path) {
		return "Give the full path of the recording, from the drive (or / on a Mac) to the .wav file.", nil, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return "", nil, fmt.Errorf("open the recording: %w", err)
	}
	defer f.Close()
	pcm, err := audio.DecodeWAV(f)
	if errors.Is(err, audio.ErrNotWAV) {
		return "Error: " + err.Error(), nil, nil
	}
	if err != nil {
		return "", nil, fmt.Errorf("read the recording: %w", err)
	}
	text, err := d.Transcribe(ctx, pcm)
	if err != nil {
		return "", nil, err
	}
	long := time.Duration(len(pcm)) * time.Second / audio.SampleRate
	source := []chat.Source{{Title: filepath.Base(path), Path: path}}
	if text == "" {
		return fmt.Sprintf("Nothing was heard in %s (%s long).", filepath.Base(path), long.Round(time.Second)), source, nil
	}
	return fmt.Sprintf("Transcript of %s (%s long):\n%s", filepath.Base(path), long.Round(time.Second), cut(text, transcriptChars)), source, nil
}

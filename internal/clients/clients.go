// Package clients writes a guide for a stack's clients: the base URL, each
// model's name and aliases, the route it answers on, and a request to copy.
package clients

import (
	"fmt"
	"slices"
	"strings"

	"github.com/rullopat/multi-gufo/internal/stack"
)

// Route is how a client reaches a modality through llama-swap.
type Route struct {
	Kind string
	// Path is the request's path under the base URL's host. {name} stands
	// for the model's name, in routes llama-swap reaches only through
	// /upstream/<name>/.
	Path string
	// Also lists other routes the same server answers.
	Also []string
	// Example is a curl request body or form; {model} is the model's name.
	Example string
	// Notes say what a client must do beyond one request.
	Notes string
}

// Routes are the routes by Gufo modality. llama-swap routes the OpenAI-style
// ones by the request's model; the others go through /upstream/<name>/.
var Routes = map[string]Route{
	"llm": {
		Kind: "Chat", Path: "/v1/chat/completions",
		Also:    []string{"/v1/responses", "/v1/messages", "/v1/completions"},
		Example: `-H 'Content-Type: application/json' -d '{"model":"{model}","messages":[{"role":"user","content":"Hello"}]}'`,
		Notes:   "Thinking is on by default: `reasoning_effort` (`none` to `max`) changes it per request, and the reasoning comes back as `reasoning_content`. `/v1/models` lists each model's own levels in `reasoning.supported_efforts`, and the one a request without `reasoning_effort` gets in `meta.llamaswap.multi_gufo.reasoning_default`.",
	},
	"embedding": {
		Kind: "Embeddings", Path: "/v1/embeddings",
		Example: `-H 'Content-Type: application/json' -d '{"model":"{model}","input":"Hello"}'`,
	},
	"rerank": {
		Kind: "Reranking", Path: "/v1/rerank",
		Example: `-H 'Content-Type: application/json' -d '{"model":"{model}","query":"cat","documents":["a cat","a car"]}'`,
	},
	"asr": {
		Kind: "Speech to text", Path: "/v1/audio/transcriptions",
		Example: `-F model={model} -F file=@speech.wav`,
	},
	"tts": {
		Kind: "Text to speech", Path: "/v1/audio/speech",
		Also:    []string{"/v1/audio/voices?model={model}"},
		Example: `-H 'Content-Type: application/json' -d '{"model":"{model}","voice":"<a voice>","input":"Hello"}' -o speech.wav`,
		Notes:   "`GET /v1/audio/voices?model=<name>` lists the voices. A VoiceDesign checkpoint has one voice, `voice-design`, and speaks as `instructions` describes; a Base checkpoint's voice is `voice-clone`. A model that lists `meta.llamaswap.multi_gufo.reference_audio` in `/v1/models` speaks in the voice of the recording a request sends: `reference_audio`, a WAV (PCM16 or float32) of at most 30 seconds as `data:audio/wav;base64,…`, with its words in `reference_text`. Leave `voice` out: each model takes only the names it lists, and not all list `voice-clone`.",
	},
	"image": {
		Kind: "Images", Path: "/v1/images/generations",
		Also:    []string{"/v1/images/edits"},
		Example: `-H 'Content-Type: application/json' -d '{"model":"{model}","prompt":"a red fox in snow","size":"1024x1024"}'`,
		Notes:   "The image comes back as `b64_json`.",
	},
	"video": {
		Kind: "Video", Path: "/v1/videos",
		Example: `-H 'Content-Type: application/json' -d '{"model":"{model}","prompt":"a red fox in snow","size":"512x512","seconds":5}'`,
		Notes:   "Answers 202 with a job `id` at once. Poll `GET /v1/videos/<id>` until `status` is `completed`, then fetch `/v1/videos/<id>/content`; only the `POST` names the model. llama-swap keeps the model loaded while the job runs, and after it completes until the video is downloaded or 60 s pass with another model waiting. A job created through `/upstream/<name>/` has no such protection.",
	},
	"audio-generation": {
		Kind: "Music and sound", Path: "/upstream/{name}/v1/audio/music",
		Also:    []string{"/upstream/{name}/v1/audio/sound-effects"},
		Example: `-H 'Content-Type: application/json' -H 'Prefer: wait' -d '{"model":"{model}","prompt":"calm instrumental piano","duration":30}' -o song.wav`,
		Notes:   "With `Prefer: wait` the answer is the WAV; without it, a job to poll at `/upstream/<name>/v1/audio/music/<id>` and fetch from `.../<id>/content`. Lyrics go in `lyrics`, with `[Verse]` and `[Chorus]` tags.",
	},
	"decision": {
		Kind: "Decisions", Path: "/v1/systemone",
		Example: `-H 'Content-Type: application/json' -d '{"model":"{model}"}'`,
		Notes:   "The model defines the request and the answer. `/v1/models` says what it is for in `meta.llamaswap.multi_gufo.task`: `questions` takes a `state` and named `questions` of the types it lists in `questions`, `moderation` rates prompts and replies, and `personal-data` finds names, addresses and secrets in a text.",
	},
	"frame-postprocess": {
		Kind: "Upscaling and interpolation", Path: "/upstream/{name}/v1/images/upscale",
		Also:    []string{"/upstream/{name}/v1/videos/upscale", "/upstream/{name}/v1/videos/interpolate"},
		Example: `-H 'Content-Type: application/json' -d '{"model":"{model}","image":"data:image/png;base64,..."}'`,
		Notes:   "The video routes run as jobs; `Prefer: wait` holds the request until the result is ready.",
	},
	"object-generation": {
		Kind: "3D", Path: "/upstream/{name}/v1/3d/generations",
		Example: `-H 'Content-Type: application/json' -H 'Prefer: wait' -d '{"model":"{model}","image":"data:image/png;base64,..."}' -o model.glb`,
		Notes:   "A job: `Prefer: wait` returns the GLB, or poll `/upstream/<name>/v1/3d/generations/<id>`.",
	},
}

// Guide renders the guide in Markdown for clients of baseURL, the address
// llama-swap listens on (http://host:port, without /v1).
func Guide(st *stack.Stack, baseURL string) string {
	baseURL = strings.TrimSuffix(strings.TrimSuffix(baseURL, "/"), "/v1")
	var b strings.Builder
	fmt.Fprintf(&b, "# Models at %s\n\n", baseURL)
	fmt.Fprintf(&b, "Generated by `multi-gufo clients` from the stack: run it again after changing the stack.\n\n")
	fmt.Fprintf(&b, "- **Base URL** for OpenAI-compatible clients: `%s/v1`. There is no API key; send any value if a client insists on one.\n", baseURL)
	fmt.Fprintf(&b, "- **Name the model** in each request's `model` field, by its name or an alias. `GET %s/v1/models` lists them, loaded or not, with what each reads and makes (`architecture`), its context window, and its kind and route in `meta.llamaswap.multi_gufo`.\n", baseURL)
	fmt.Fprintf(&b, "- **The first request** to a model that isn't loaded waits while it loads, from a second to about a minute; llama-swap unloads others to make room.\n")
	fmt.Fprintf(&b, "- **Routes under `/upstream/<name>/`** reach the model directly: llama-swap doesn't route them by `model` yet.\n")
	if len(st.LlamaSwap.Preload) > 0 {
		fmt.Fprintf(&b, "- **Loaded at start:** %s.\n", codeList(st.LlamaSwap.Preload))
	}
	var classes []string
	for _, class := range stack.Classes {
		if models := st.AtLeastModels(class); len(models) > 0 {
			classes = append(classes, fmt.Sprintf("`%s` (%s)", stack.AtLeast(class), codeList(models)))
		}
	}
	if len(classes) > 0 {
		fmt.Fprintf(&b, "- **A size instead of a model:** %s. Each is answered by one of its models that is loaded, or else by the one that unloads the least. llama-swap chooses on every request, so a conversation can move to another model, which reads all of it again; these names don't work under `/upstream/`.\n", strings.Join(classes, "; "))
	}

	names := st.ModelNames()
	b.WriteString("\n| Name | Aliases | Kind | Route | About |\n|---|---|---|---|---|\n")
	for _, name := range names {
		m := st.Models[name]
		r := route(m.Serve)
		fmt.Fprintf(&b, "| `%s` | %s | %s | `%s` | %s |\n", name, codeList(m.Aliases), r.Kind,
			strings.ReplaceAll(r.Path, "{name}", name), cell(about(m)))
	}

	// One section per kind, in the order the table first shows them.
	var serves []string
	for _, name := range names {
		if s := st.Models[name].Serve; !slices.Contains(serves, s) {
			serves = append(serves, s)
		}
	}
	for _, serve := range serves {
		r := route(serve)
		var models []string
		for _, name := range names {
			if st.Models[name].Serve == serve {
				models = append(models, name)
			}
		}
		// The example names a model loaded at start when there is one:
		// the others may take a minute to load.
		first := models[0]
		for _, name := range models {
			if slices.Contains(st.LlamaSwap.Preload, name) {
				first = name
				break
			}
		}
		fmt.Fprintf(&b, "\n## %s\n\n", r.Kind)
		fmt.Fprintf(&b, "Models: %s.\n\n", codeList(models))
		fmt.Fprintf(&b, "`POST %s`", strings.ReplaceAll(r.Path, "{name}", "<name>"))
		if len(r.Also) > 0 {
			var also []string
			for _, a := range r.Also {
				also = append(also, "`"+strings.NewReplacer("{name}", "<name>", "{model}", "<name>").Replace(a)+"`")
			}
			fmt.Fprintf(&b, "; also %s", strings.Join(also, ", "))
		}
		b.WriteString(".")
		if r.Notes != "" {
			b.WriteString(" " + r.Notes)
		}
		b.WriteString("\n\n```sh\n")
		fmt.Fprintf(&b, "curl -sS %s%s \\\n  %s\n", baseURL, strings.ReplaceAll(r.Path, "{name}", first),
			strings.ReplaceAll(r.Example, "{model}", first))
		b.WriteString("```\n")
	}
	return b.String()
}

func route(serve string) Route {
	if r, ok := Routes[serve]; ok {
		return r
	}
	return Route{Kind: serve, Path: "/upstream/{name}/", Example: `-H 'Content-Type: application/json' -d '{"model":"{model}"}'`}
}

// ModelRoutes are the paths a model of modality serve answers on, under the
// address's host, for the model named name: its main route, then the others.
func ModelRoutes(serve, name string) (kind, path string, also []string) {
	r := route(serve)
	named := strings.NewReplacer("{name}", name, "{model}", name)
	for _, a := range r.Also {
		also = append(also, named.Replace(a))
	}
	return r.Kind, named.Replace(r.Path), also
}

// about describes a model: its description, context, and when it unloads.
func about(m stack.Model) string {
	var parts []string
	if m.Description != "" {
		parts = append(parts, strings.TrimSuffix(m.Description, "."))
	}
	if ctx := m.Arg("--context"); ctx != "" {
		s := thousands(ctx) + "-token context"
		if sessions := m.Arg("--sessions"); sessions != "" && sessions != "1" {
			s += ", " + sessions + " requests at once"
		}
		parts = append(parts, s)
	}
	if m.TTL != nil && *m.TTL > 0 {
		parts = append(parts, fmt.Sprintf("unloads after %s idle", duration(*m.TTL)))
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, "; ")
}

// thousands writes a whole number with commas: 1,048,576. Anything else is
// returned as it is.
func thousands(n string) string {
	for _, r := range n {
		if r < '0' || r > '9' {
			return n
		}
	}
	var b strings.Builder
	for i, r := range n {
		if i > 0 && (len(n)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func duration(seconds int) string {
	if seconds%60 == 0 {
		return fmt.Sprintf("%d min", seconds/60)
	}
	return fmt.Sprintf("%d s", seconds)
}

func codeList(items []string) string {
	quoted := make([]string, len(items))
	for i, item := range items {
		quoted[i] = "`" + item + "`"
	}
	return strings.Join(quoted, ", ")
}

// cell keeps a value from breaking a Markdown table row.
func cell(s string) string {
	return strings.ReplaceAll(s, "|", `\|`)
}

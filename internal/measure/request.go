package measure

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"time"
)

// Exercise sends one request of a modality's kind to a Gufo server at base
// (http://127.0.0.1:PORT) and waits for its answer, so the measurement sees
// the memory a request takes on top of loading. It returns a note when it
// sends nothing, or less than a real request.
type Exercise func(ctx context.Context, client *http.Client, base string) (note string, err error)

// Exercises are the requests by modality. A modality without one is only
// loaded.
var Exercises = map[string]Exercise{
	"llm": func(ctx context.Context, c *http.Client, base string) (string, error) {
		return "", postJSON(ctx, c, base, "/v1/chat/completions", func(model string) any {
			return map[string]any{"model": model, "max_tokens": 64,
				"messages": []map[string]string{{"role": "user", "content": "Say hi"}}}
		}, nil)
	},
	"embedding": func(ctx context.Context, c *http.Client, base string) (string, error) {
		return "", postJSON(ctx, c, base, "/v1/embeddings", func(model string) any {
			return map[string]any{"model": model, "input": "hello"}
		}, nil)
	},
	"rerank": func(ctx context.Context, c *http.Client, base string) (string, error) {
		return "", postJSON(ctx, c, base, "/v1/rerank", func(model string) any {
			return map[string]any{"model": model, "query": "cat", "documents": []string{"a cat", "a car"}}
		}, nil)
	},
	"image": func(ctx context.Context, c *http.Client, base string) (string, error) {
		return "", postJSON(ctx, c, base, "/v1/images/generations", func(model string) any {
			return map[string]any{"model": model, "prompt": "a red fox in snow"}
		}, nil)
	},
	"tts":   exerciseSpeech,
	"asr":   exerciseTranscription,
	"video": exerciseVideo,
	"audio-generation": func(ctx context.Context, c *http.Client, base string) (string, error) {
		err := runJob(ctx, c, base, "/v1/audio/music", func(model string) any {
			return map[string]any{"model": model, "prompt": "calm instrumental piano, 80 BPM", "duration": 10}
		})
		if err != nil {
			return "", err
		}
		return "made a 10 s instrumental", nil
	},
}

// exerciseSpeech speaks a sentence in the server's first voice. A Base
// checkpoint, whose only voice is voice-clone, needs a reference recording
// and is only loaded.
func exerciseSpeech(ctx context.Context, c *http.Client, base string) (string, error) {
	var voices struct {
		Voices []string `json:"voices"`
	}
	if err := getJSON(ctx, c, base+"/v1/audio/voices", &voices); err != nil {
		return "", err
	}
	if len(voices.Voices) == 0 {
		return "", errors.New("the server lists no voices")
	}
	voice := voices.Voices[0]
	if voice == "voice-clone" {
		return "a cloning checkpoint needs a reference recording: loaded only", nil
	}
	// instructions drive VoiceDesign; the other checkpoints ignore it.
	return "", postJSON(ctx, c, base, "/v1/audio/speech", func(model string) any {
		return map[string]any{"model": model, "voice": voice, "input": "Hello from Gufo, measuring this voice.",
			"instructions": "A calm, clear voice."}
	}, nil)
}

// exerciseTranscription transcribes a second of tone: enough to run the model.
func exerciseTranscription(ctx context.Context, c *http.Client, base string) (string, error) {
	model, err := servedModel(ctx, c, base)
	if err != nil {
		return "", err
	}
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if err := form.WriteField("model", model); err != nil {
		return "", err
	}
	part, err := form.CreateFormFile("file", "tone.wav")
	if err != nil {
		return "", err
	}
	if _, err := part.Write(toneWAV(16000, time.Second)); err != nil {
		return "", err
	}
	if err := form.Close(); err != nil {
		return "", err
	}
	return "", post(ctx, c, base+"/v1/audio/transcriptions", form.FormDataContentType(), body.Bytes(), nil)
}

// videoPoll is how often a video job is checked.
var videoPoll = 5 * time.Second

// exerciseVideo renders the shortest clip Gufo's video route takes, polling
// the job until it ends: its weights load lazily, so only a render shows what
// it uses.
func exerciseVideo(ctx context.Context, c *http.Client, base string) (string, error) {
	err := runJob(ctx, c, base, "/v1/videos", func(model string) any {
		return map[string]any{"model": model, "prompt": "a red fox in snow", "size": "512x512", "seconds": 5}
	})
	if err != nil {
		return "", err
	}
	return "rendered a 5 s 512x512 clip", nil
}

// runJob posts a job to a Gufo media route and polls route/{id} every
// videoPoll until it completes: video and the experimental media routes
// share the job object's id and status.
func runJob(ctx context.Context, c *http.Client, base, route string, body func(model string) any) error {
	var job struct {
		ID     string `json:"id"`
		Status string `json:"status"`
		Error  any    `json:"error"`
	}
	if err := postJSON(ctx, c, base, route, body, &job); err != nil {
		return err
	}
	if job.ID == "" {
		return fmt.Errorf("%s answered without a job id", route)
	}
	for job.Status != "completed" {
		switch job.Status {
		case "failed", "cancelled":
			return fmt.Errorf("job %s %s: %v", job.ID, job.Status, job.Error)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(videoPoll):
		}
		if err := getJSON(ctx, c, base+route+"/"+job.ID, &job); err != nil {
			return err
		}
	}
	return nil
}

// servedModel is the first model the server lists: the name it answers to.
func servedModel(ctx context.Context, c *http.Client, base string) (string, error) {
	var models struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := getJSON(ctx, c, base+"/v1/models", &models); err != nil {
		return "", err
	}
	if len(models.Data) == 0 {
		return "", errors.New("the server lists no model")
	}
	return models.Data[0].ID, nil
}

// postJSON posts the body built for the server's model name and decodes the
// answer into out when it isn't nil.
func postJSON(ctx context.Context, c *http.Client, base, path string, body func(model string) any, out any) error {
	model, err := servedModel(ctx, c, base)
	if err != nil {
		return err
	}
	data, err := json.Marshal(body(model))
	if err != nil {
		return err
	}
	return post(ctx, c, base+path, "application/json", data, out)
}

func post(ctx context.Context, c *http.Client, url, contentType string, body []byte, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", contentType)
	return do(c, req, out)
}

func getJSON(ctx context.Context, c *http.Client, url string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	return do(c, req, out)
}

func do(c *http.Client, req *http.Request, out any) error {
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("%s %s: %s: %s", req.Method, req.URL.Path, resp.Status, bytes.TrimSpace(detail))
	}
	if out == nil {
		_, err = io.Copy(io.Discard, resp.Body)
		return err
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// toneWAV is a 440 Hz tone as 16-bit mono PCM WAV.
func toneWAV(rate int, length time.Duration) []byte {
	samples := int(float64(rate) * length.Seconds())
	var buf bytes.Buffer
	write := func(v any) { _ = binary.Write(&buf, binary.LittleEndian, v) }
	buf.WriteString("RIFF")
	write(uint32(36 + samples*2))
	buf.WriteString("WAVEfmt ")
	write(uint32(16))
	write(uint16(1)) // PCM
	write(uint16(1)) // mono
	write(uint32(rate))
	write(uint32(rate * 2))
	write(uint16(2))
	write(uint16(16))
	buf.WriteString("data")
	write(uint32(samples * 2))
	for i := 0; i < samples; i++ {
		write(int16(8000 * math.Sin(2*math.Pi*440*float64(i)/float64(rate))))
	}
	return buf.Bytes()
}

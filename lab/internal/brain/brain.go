package brain

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"sync"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/toolrunner"
)

const maxToolOutput = 8000

type Brief struct {
	Persona string `json:"persona"`
	Shell   bool   `json:"shell"`
}

type State struct {
	ProcessID string   `json:"processId"`
	Turns     int      `json:"turns"`
	Commands  []string `json:"commands,omitempty"`
}

type Reply struct {
	Text string `json:"text"`
	State
}

type Brain struct {
	mu        sync.Mutex
	client    anthropic.Client
	model     string
	effort    string
	processID string
	brief     *Brief
	history   []anthropic.BetaMessageParam
	turns     int
}

type shellInput struct {
	Command string `json:"command" jsonschema:"required,description=The shell command to run"`
}

func New(model, effort string, opts ...option.RequestOption) *Brain {
	id := make([]byte, 4)
	rand.Read(id)
	return &Brain{client: anthropic.NewClient(opts...), model: model, effort: effort, processID: hex.EncodeToString(id)}
}

func (b *Brain) shellTool(commands *[]string) (anthropic.BetaTool, error) {
	var mu sync.Mutex
	return toolrunner.NewBetaToolFromJSONSchema("run_shell", "Run a command with sh in the sandbox you live in. Returns combined stdout and stderr.",
		func(ctx context.Context, in shellInput) (anthropic.BetaToolResultBlockParamContentUnion, error) {
			mu.Lock()
			*commands = append(*commands, in.Command)
			mu.Unlock()
			ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, "sh", "-c", in.Command)
			cmd.WaitDelay = time.Second
			out, err := cmd.CombinedOutput()
			if len(out) > maxToolOutput {
				out = append(out[:maxToolOutput], "\n[output truncated]"...)
			}
			text := string(out)
			if err != nil {
				text += fmt.Sprintf("\n[%v]", err)
			}
			if text == "" {
				text = "[no output]"
			}
			return anthropic.BetaToolResultBlockParamContentUnion{OfText: &anthropic.BetaTextBlockParam{Text: text}}, nil
		})
}

func (b *Brain) Chat(ctx context.Context, message string) (Reply, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.brief == nil {
		return Reply{}, errors.New("this mind has not been briefed yet")
	}
	var commands []string
	var tools []anthropic.BetaTool
	if b.brief.Shell {
		tool, err := b.shellTool(&commands)
		if err != nil {
			return Reply{}, err
		}
		tools = append(tools, tool)
	}
	messages := append(b.history[:len(b.history):len(b.history)], anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(message)))
	runner := b.client.Beta.Messages.NewToolRunner(tools, anthropic.BetaToolRunnerParams{
		BetaMessageNewParams: anthropic.BetaMessageNewParams{
			Model:        b.model,
			MaxTokens:    16000,
			System:       []anthropic.BetaTextBlockParam{{Text: b.brief.Persona}},
			Messages:     messages,
			OutputConfig: anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffort(b.effort)},
			CacheControl: anthropic.NewBetaCacheControlEphemeralParam(),
			Fallbacks:    anthropic.BetaFallbacksParamOfDefault(),
			Betas:        []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
		},
		MaxIterations: 12,
		DisableThread: true,
	})
	resp, err := runner.RunToCompletion(ctx)
	if err != nil {
		return Reply{}, err
	}
	switch resp.StopReason {
	case anthropic.BetaStopReasonEndTurn, anthropic.BetaStopReasonStopSequence:
	default:
		return Reply{}, fmt.Errorf("the model stopped early: %s", resp.StopReason)
	}
	b.history = runner.Messages()
	b.turns++
	reply := Reply{State: State{ProcessID: b.processID, Turns: b.turns, Commands: commands}}
	for _, block := range resp.Content {
		if text, ok := block.AsAny().(anthropic.BetaTextBlock); ok {
			reply.Text += text.Text
		}
	}
	return reply, nil
}

func (b *Brain) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("GET /state", func(w http.ResponseWriter, _ *http.Request) {
		b.mu.Lock()
		defer b.mu.Unlock()
		writeJSON(w, http.StatusOK, State{ProcessID: b.processID, Turns: b.turns})
	})
	mux.HandleFunc("POST /brief", func(w http.ResponseWriter, r *http.Request) {
		var brief Brief
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&brief); err != nil || brief.Persona == "" {
			http.Error(w, "send {\"persona\": \"...\"}", http.StatusBadRequest)
			return
		}
		b.mu.Lock()
		defer b.mu.Unlock()
		if b.brief != nil {
			http.Error(w, "already briefed", http.StatusConflict)
			return
		}
		b.brief = &brief
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /chat", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Message string `json:"message"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil || in.Message == "" {
			http.Error(w, "send {\"message\": \"...\"}", http.StatusBadRequest)
			return
		}
		reply, err := b.Chat(r.Context(), in.Message)
		if err != nil {
			log.Printf("chat: %v", err)
			http.Error(w, explain(err), http.StatusBadGateway)
			return
		}
		writeJSON(w, http.StatusOK, reply)
	})
	return mux
}

func explain(err error) string {
	var api *anthropic.Error
	if !errors.As(err, &api) {
		return err.Error()
	}
	switch api.StatusCode {
	case http.StatusUnauthorized:
		return "Claude API rejected the key injected by the gateway (401); check ANTHROPIC_API_KEY and rerun make noir"
	case http.StatusForbidden:
		return "request refused (403): the egress gateway or the API denied it"
	case http.StatusTooManyRequests:
		return "rate limited by the Claude API (429); wait a moment"
	default:
		return fmt.Sprintf("Claude API request failed with status %d", api.StatusCode)
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

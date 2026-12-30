package brain

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

type call struct {
	Key  string
	Body struct {
		Model    string            `json:"model"`
		Messages []json.RawMessage `json:"messages"`
		Tools    []json.RawMessage `json:"tools"`
	}
	Raw string
}

func setup(t *testing.T, answers ...string) (*httptest.Server, *[]call) {
	t.Helper()
	var calls []call
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		c := call{Key: r.Header.Get("Authorization"), Raw: string(raw)}
		json.Unmarshal(raw, &c.Body)
		n := len(calls)
		calls = append(calls, c)
		w.Header().Set("Content-Type", "application/json")
		if n >= len(answers) {
			w.WriteHeader(http.StatusUnauthorized)
			io.WriteString(w, `{"type":"error","error":{"type":"authentication_error","message":"no"}}`)
			return
		}
		io.WriteString(w, answers[n])
	}))
	t.Cleanup(api.Close)
	agent := httptest.NewServer(New("claude-opus-5-6", "low", option.WithBaseURL(api.URL), option.WithAPIKey("placeholder"), option.WithMaxRetries(0)).Handler())
	t.Cleanup(agent.Close)
	return agent, &calls
}

func message(stop, content string) string {
	return fmt.Sprintf(`{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-6","stop_reason":%q,"content":[%s],"usage":{"input_tokens":1,"output_tokens":1}}`, stop, content)
}

func post(t *testing.T, url, body string) (int, string) {
	t.Helper()
	resp, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(out)
}

func TestRemembersAcrossTurnsAndSurvivesFailure(t *testing.T) {
	agent, calls := setup(t, message("end_turn", `{"type":"text","text":"one"}`), message("end_turn", `{"type":"text","text":"two"}`))
	if code, _ := post(t, agent.URL+"/chat", `{"message":"hi"}`); code != http.StatusBadGateway {
		t.Fatalf("unbriefed chat returned %d", code)
	}
	if code, _ := post(t, agent.URL+"/brief", `{"persona":"p"}`); code != http.StatusNoContent {
		t.Fatalf("brief returned %d", code)
	}
	if code, _ := post(t, agent.URL+"/brief", `{"persona":"q"}`); code != http.StatusConflict {
		t.Fatalf("second brief returned %d", code)
	}
	post(t, agent.URL+"/chat", `{"message":"first"}`)
	_, body := post(t, agent.URL+"/chat", `{"message":"second"}`)
	if !strings.Contains(body, `"two"`) || !strings.Contains(body, `"turns":2`) {
		t.Fatalf("unexpected reply %s", body)
	}
	if code, body := post(t, agent.URL+"/chat", `{"message":"third"}`); code != http.StatusBadGateway || !strings.Contains(body, "401") {
		t.Fatalf("want a clear 401, got %d %s", code, body)
	}
	got := *calls
	if len(got) != 3 || len(got[0].Body.Messages) != 1 || len(got[1].Body.Messages) != 3 || len(got[2].Body.Messages) != 5 {
		t.Fatalf("history sizes are wrong: %d calls", len(got))
	}
	if got[0].Key != "Bearer placeholder" || len(got[0].Body.Tools) != 0 {
		t.Fatalf("key %q, tools %d", got[0].Key, len(got[0].Body.Tools))
	}
}

func TestShellToolRunsAndIsReported(t *testing.T) {
	agent, calls := setup(t,
		message("tool_use", `{"type":"tool_use","id":"toolu_1","name":"run_shell","input":{"command":"echo cell-$((40+2)); exit 3"}}`),
		message("end_turn", `{"type":"text","text":"done"}`))
	post(t, agent.URL+"/brief", `{"persona":"p","shell":true}`)
	code, body := post(t, agent.URL+"/chat", `{"message":"look around"}`)
	if code != http.StatusOK || !strings.Contains(body, "echo cell-") {
		t.Fatalf("got %d %s", code, body)
	}
	if last := (*calls)[1].Raw; !strings.Contains(last, "cell-42") || !strings.Contains(last, "exit status 3") {
		t.Fatalf("tool result was not sent back: %s", last)
	}
}

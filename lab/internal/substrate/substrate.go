package substrate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	Context  = "kind-substrate-lab"
	Atespace = "noir"
)

type Lab struct {
	Root, kubeconfig, template string
}

func Open(root string) (*Lab, error) {
	want := filepath.Join(root, ".state", "kubeconfig")
	if os.Getenv("KUBECONFIG") != want || os.Getenv("KUBECTL_CONTEXT") != Context {
		return nil, errors.New("refusing to run outside the playground; use the make targets")
	}
	template, err := os.ReadFile(filepath.Join(root, ".state", "template"))
	if err != nil {
		return nil, errors.New("the noir agents are not deployed; run make noir")
	}
	return &Lab{Root: root, kubeconfig: want, template: strings.TrimSpace(string(template))}, nil
}

func (l *Lab) command(bin string, args ...string) *exec.Cmd {
	return exec.Command(bin, append([]string{"--kubeconfig", l.kubeconfig, "--context", Context}, args...)...)
}

func (l *Lab) run(bin string, args ...string) (string, error) {
	cmd := l.command(bin, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s %s: %w: %s", bin, strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

func (l *Lab) ate(args ...string) (string, error) {
	return l.run("kubectl-ate", append(args, "-a", Atespace)...)
}

func (l *Lab) create(name string, source ...string) error {
	if _, err := l.ate(append([]string{"create", "actor", name}, source...)...); err != nil {
		return err
	}
	_, err := l.ate("create", "egress-policy", name, "-f", filepath.Join(l.Root, "manifests", "egress-policy.yaml"))
	return err
}

func (l *Lab) Create(name string) error { return l.create(name, "--template", l.template) }

func (l *Lab) Fork(from, to string) error {
	if _, err := l.ate("suspend", "actor", from, "--mode=sync"); err != nil {
		return err
	}
	tag := to + "-snapshot"
	if _, err := l.ate("create", "tag", tag, "--actor", from); err != nil {
		return err
	}
	return l.create(to, "--tag", tag, "--template", l.template)
}

func (l *Lab) Suspend(name string, durable bool) error {
	mode := "--mode=async"
	if durable {
		mode = "--mode=sync"
	}
	_, err := l.ate("suspend", "actor", name, mode)
	return err
}

func (l *Lab) Board() (string, error) { return l.ate("get", "actors") }

type actor struct {
	Metadata struct {
		Name string `json:"name"`
	} `json:"metadata"`
	Status struct {
		State            string `json:"state"`
		WorkerAssignment struct {
			WorkerPod string `json:"workerPod"`
		} `json:"workerAssignment"`
	} `json:"status"`
}

func (l *Lab) Worker(name string) string {
	out, err := l.ate("get", "actor", name, "-o", "json")
	var a actor
	if err != nil || json.Unmarshal([]byte(out), &a) != nil || a.Status.WorkerAssignment.WorkerPod == "" {
		return "unknown worker"
	}
	return a.Status.WorkerAssignment.WorkerPod
}

var ours = regexp.MustCompile(`^((vera|otto|mina|hugo|ines)(-copy-[0-9a-f]{4})?|(phoenix|houdini|janus)-[0-9a-f]{4}(-twin)?)(-snapshot)?$`)

// Substrate keeps its golden snapshots in this atespace too, so only match lab names
func names(out string) []string {
	var found []string
	for i, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if i > 0 && len(fields) > 1 && fields[0] == Atespace && ours.MatchString(fields[1]) {
			found = append(found, fields[1])
		}
	}
	return found
}

func (l *Lab) Clean() error {
	var errs []error
	for _, kind := range []string{"actor", "tag"} {
		out, err := l.ate("get", kind)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		for _, name := range names(out) {
			if kind == "actor" {
				l.ate("suspend", "actor", name)
			}
			_, err := l.ate("delete", kind, name)
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (l *Lab) DestroyWorkers() (string, error) {
	out, err := l.run("kubectl", "-n", "noir", "delete", "pods", "-l", "ate.dev/worker-pool=noir", "--wait=true")
	if err != nil {
		return "", err
	}
	if !strings.Contains(out, "deleted") {
		return "", errors.New("no worker pods matched, nothing was destroyed")
	}
	_, err = l.run("kubectl", "-n", "noir", "wait", "--for=condition=Ready", "pod", "-l", "ate.dev/worker-pool=noir", "--timeout=120s")
	return out, err
}

type Session struct {
	url string
	cmd *exec.Cmd
	log *bytes.Buffer
}

func (l *Lab) Connect(name string) (*Session, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	s := &Session{url: fmt.Sprintf("http://127.0.0.1:%d", port), log: &bytes.Buffer{}}
	s.cmd = l.command("kubectl-ate", "proxy", "actor", name, fmt.Sprintf("%d:80", port), "-a", Atespace)
	s.cmd.Stderr = s.log
	if err := s.cmd.Start(); err != nil {
		return nil, err
	}
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		if resp, err := (&http.Client{Timeout: 20 * time.Second}).Get(s.url + "/readyz"); err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return s, nil
			}
		}
		time.Sleep(150 * time.Millisecond)
	}
	s.Close()
	return nil, fmt.Errorf("%s did not wake up within a minute: %s", name, strings.TrimSpace(s.log.String()))
}

func (s *Session) Close() {
	if s.cmd.Process != nil {
		s.cmd.Process.Signal(os.Interrupt)
		done := make(chan struct{})
		go func() { s.cmd.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			s.cmd.Process.Kill()
			<-done
		}
	}
}

func (s *Session) Post(path string, in, out any) error {
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	resp, err := (&http.Client{Timeout: 5 * time.Minute}).Post(s.url+path, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		text, _ := io.ReadAll(io.LimitReader(resp.Body, 2000))
		return errors.New(strings.TrimSpace(string(text)))
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

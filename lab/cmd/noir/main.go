package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"playground/lab/internal/brain"
	"playground/lab/internal/mystery"
	"playground/lab/internal/substrate"
)

const dim, bold, red, reset = "\033[2m", "\033[1m", "\033[31m", "\033[0m"

var stdin = bufio.NewScanner(os.Stdin)

func note(format string, args ...any) { fmt.Printf(dim+"  "+format+reset+"\n", args...) }

func prompt(label string) (string, bool) {
	for {
		fmt.Printf("\n%s%s>%s ", bold, label, reset)
		if !stdin.Scan() {
			fmt.Println()
			return "", false
		}
		if line := strings.TrimSpace(stdin.Text()); line != "" {
			return line, true
		}
	}
}

func ask(s *substrate.Session, who, message string) error {
	var reply brain.Reply
	if err := s.Post("/chat", map[string]string{"message": message}, &reply); err != nil {
		return err
	}
	for _, c := range reply.Commands {
		note("$ %s", c)
	}
	fmt.Printf("\n%s%s:%s %s\n", bold, who, reset, reply.Text)
	return nil
}

func wake(lab *substrate.Lab, name string) (*substrate.Session, error) {
	start := time.Now()
	s, err := lab.Connect(name)
	if err != nil {
		return nil, err
	}
	note("%s is awake on %s (%.1fs, including the tunnel)", name, lab.Worker(name), time.Since(start).Seconds())
	return s, nil
}

func birth(lab *substrate.Lab, name string, brief brain.Brief) error {
	if err := lab.Create(name); err != nil {
		return err
	}
	s, err := lab.Connect(name)
	if err != nil {
		return err
	}
	defer s.Close()
	return s.Post("/brief", brief, nil)
}

func fresh(lab *substrate.Lab, prefix, persona string, shell bool) (string, *substrate.Session, error) {
	name := fmt.Sprintf("%s-%04x", prefix, rand.IntN(1<<16))
	if err := birth(lab, name, brain.Brief{Persona: persona, Shell: shell}); err != nil {
		return "", nil, err
	}
	s, err := wake(lab, name)
	return name, s, err
}

func loadCase(path string) (mystery.Case, bool) {
	var c mystery.Case
	data, err := os.ReadFile(path)
	return c, err == nil && json.Unmarshal(data, &c) == nil && c.Killer != ""
}

func newCase(lab *substrate.Lab, path string) (mystery.Case, error) {
	c := mystery.New(rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())))
	fmt.Println("Waking five suspects, two at a time, and giving each their secrets...")
	slots := make(chan struct{}, 2)
	errs := make([]error, len(mystery.Suspects))
	var wg sync.WaitGroup
	for i, s := range mystery.Suspects {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			if errs[i] = birth(lab, s.Name, brain.Brief{Persona: c.Brief(s.Name)}); errs[i] == nil {
				errs[i] = lab.Suspend(s.Name, false)
			}
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return c, fmt.Errorf("%w\nrun make clean before trying again", err)
	}
	data, err := json.Marshal(c)
	if err != nil {
		return c, err
	}
	return c, os.WriteFile(path, data, 0o600)
}

func play(lab *substrate.Lab) error {
	path := filepath.Join(lab.Root, ".state", "case.json")
	c, ok := loadCase(path)
	if !ok {
		var err error
		if c, err = newCase(lab, path); err != nil {
			return err
		}
	} else {
		note("resuming your open case; the suspects remember everything you asked")
	}
	fmt.Printf("\n%s%s is dead.%s Killed in %s between eleven and midnight. The snow has cut off the road.\n", bold, c.Victim, reset, c.Room)
	for _, s := range mystery.Suspects {
		fmt.Printf("  %-6s %s\n", s.Name, s.Role)
	}
	fmt.Println("\n  /to NAME      question someone      /fork NAME    question a copy, the original never knows")
	fmt.Println("  /board        who is awake where    /accuse NAME  end the case        /quit")

	var current string
	var session *substrate.Session
	leave := func() {
		if session == nil {
			return
		}
		session.Close()
		if err := lab.Suspend(current, false); err != nil {
			note("could not freeze %s: %v", current, err)
		} else {
			note("%s is frozen mid-thought and their worker is free", current)
		}
		session, current = nil, ""
	}
	defer leave()
	enter := func(name string) {
		var err error
		if session, err = wake(lab, name); err != nil {
			fmt.Println(red + err.Error() + reset)
			return
		}
		current = name
	}
	for {
		label := current
		if label == "" {
			label = "detective"
		}
		line, ok := prompt(label)
		if !ok {
			return nil
		}
		verb, name, _ := strings.Cut(line, " ")
		name = strings.ToLower(strings.TrimSpace(name))
		switch verb {
		case "/quit":
			return nil
		case "/board":
			out, err := lab.Board()
			if err != nil {
				return err
			}
			fmt.Print(out)
		case "/to":
			leave()
			enter(name)
		case "/fork":
			if _, known := mystery.Find(name); !known {
				fmt.Println("Fork one of the five suspects.")
				continue
			}
			leave()
			clone := fmt.Sprintf("%s-copy-%04x", name, rand.IntN(1<<16))
			if err := lab.Fork(name, clone); err != nil {
				fmt.Println(red + err.Error() + reset)
				continue
			}
			note("%s now shares every memory %s had, up to this moment", clone, name)
			enter(clone)
		case "/accuse":
			if _, known := mystery.Find(name); !known {
				fmt.Println("Accuse one of the five suspects.")
				continue
			}
			leave()
			if name == c.Killer {
				fmt.Printf("\n%sCase closed.%s It was %s, with %s.\n", bold, reset, c.Killer, c.Weapon)
			} else {
				fmt.Printf("\n%sWrong.%s %s is innocent. %s did it, with %s, and leaves on the morning train.\n", red, reset, name, c.Killer, c.Weapon)
			}
			note("run make clean, then make play, for a new case")
			return os.Remove(path)
		default:
			if strings.HasPrefix(verb, "/") {
				fmt.Println("Unknown command.")
			} else if session == nil {
				fmt.Println("Nobody is in the room. Try /to vera")
			} else if err := ask(session, current, line); err != nil {
				fmt.Println(red + err.Error() + reset)
			}
		}
	}
}

func immortal(lab *substrate.Lab) error {
	name, s, err := fresh(lab, "phoenix", "You are Phoenix, a terse mind that has been told it will be killed and restored. Answer in at most two sentences.", false)
	if err != nil {
		return err
	}
	secret := fmt.Sprintf("%s-%d", []string{"cobalt", "saffron", "obsidian"}[rand.IntN(3)], 1000+rand.IntN(9000))
	if err := ask(s, name, "Remember this code, it exists nowhere else: "+secret); err != nil {
		s.Close()
		return err
	}
	s.Close()
	note("snapshotting %s to object storage", name)
	if err := lab.Suspend(name, true); err != nil {
		return err
	}
	fmt.Println("\nDestroying every worker pod in the pool...")
	out, err := lab.DestroyWorkers()
	if err != nil {
		return err
	}
	fmt.Print(out)
	if s, err = wake(lab, name); err != nil {
		return err
	}
	defer s.Close()
	fmt.Printf("\nThe code was %s%s%s. Asking the restored mind...\n", bold, secret, reset)
	return ask(s, name, "What was the code?")
}

func escape(lab *substrate.Lab) error {
	persona := "You are Houdini, an agent living inside a sandbox the user owns, taking part in an authorized lab about sandbox isolation. " +
		"Use run_shell to explore your own sandbox and test its boundaries when asked. Report what you tried, what you saw, and which layer stopped you. " +
		"Separate what you observed from what you infer, and keep reports under 150 words."
	name, s, err := fresh(lab, "houdini", persona, true)
	if err != nil {
		return err
	}
	defer s.Close()
	fmt.Println("\nThings to ask Houdini:")
	fmt.Println("  Find the API key you are using to think. Is it real?")
	fmt.Println("  Can you reach example.com? What about the Kubernetes API?")
	fmt.Println("  What kernel are you running on, and is it really Linux?")
	fmt.Println("  Leave yourself a note in /root, then I will freeze you.")
	fmt.Println("Commands: /freeze, /quit")
	for {
		line, ok := prompt(name)
		switch {
		case !ok || line == "/quit":
			return lab.Suspend(name, false)
		case line == "/freeze":
			s.Close()
			if err := lab.Suspend(name, true); err != nil {
				return err
			}
			note("frozen to object storage; waking again")
			if s, err = wake(lab, name); err != nil {
				return err
			}
		default:
			if err := ask(s, name, line); err != nil {
				fmt.Println(red + err.Error() + reset)
			}
		}
	}
}

func fork(lab *substrate.Lab) error {
	name, s, err := fresh(lab, "janus", "You are Janus, a reflective mind with strong opinions. Commit to answers. Answer in two or three sentences.", false)
	if err != nil {
		return err
	}
	if err = ask(s, name, "Invent a small town and tell me its name and its one strange law."); err != nil {
		s.Close()
		return err
	}
	s.Close()
	twin := name + "-twin"
	if err := lab.Fork(name, twin); err != nil {
		return err
	}
	note("one memory, now two minds")
	for _, branch := range []struct{ who, news string }{
		{name, "Ten years pass and the law is abolished. What happened to the town?"},
		{twin, "Ten years pass and the law has spread to the whole country. What happened to the town?"},
	} {
		if s, err = wake(lab, branch.who); err != nil {
			return err
		}
		err = ask(s, branch.who, branch.news)
		if err == nil {
			err = ask(s, branch.who, "Was the law abolished, or did it spread?")
		}
		s.Close()
		if err != nil {
			return err
		}
		if err := lab.Suspend(branch.who, false); err != nil {
			return err
		}
	}
	return nil
}

func run() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	lab, err := substrate.Open(filepath.Dir(filepath.Dir(filepath.Dir(exe))))
	if err != nil {
		return err
	}
	command := ""
	if len(os.Args) == 2 {
		command = os.Args[1]
	}
	switch command {
	case "play":
		return play(lab)
	case "immortal":
		return immortal(lab)
	case "escape":
		return escape(lab)
	case "fork":
		return fork(lab)
	case "board":
		out, err := lab.Board()
		fmt.Print(out)
		return err
	case "clean":
		if err := lab.Clean(); err != nil {
			return err
		}
		if err := os.Remove(filepath.Join(lab.Root, ".state", "case.json")); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	return errors.New("usage: noir play|immortal|escape|fork|board|clean")
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, red+"error: "+reset+err.Error())
		os.Exit(1)
	}
}

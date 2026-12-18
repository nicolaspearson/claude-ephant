package editcheck

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/nicolaspearson/claude-ephant/internal/atomicfile"
)

type Settled struct {
	Fresh    Result
	Repeated Result
}

type State struct {
	// Held maps an agent, "" for the session's own, and a file's absolute path to its hinted fingerprints, each to its check.
	Held map[string]map[string]string `json:"held,omitempty"`
	// Slow maps a root to its checks that ran over their own limit.
	Slow map[string][]string `json:"slow,omitempty"`
}

// UpdateState holds the state file's lock while change runs, in case a subagent's batch, which carries its parent's session, runs beside the parent's.
func UpdateState(path string, change func(*State)) error {
	unlock, err := atomicfile.Lock(path + ".lock")
	if err != nil {
		return err
	}
	defer unlock()
	var state State
	content, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return err
	default:
		// An unreadable state starts afresh: the cost is a hint sent twice and a slow check run again.
		_ = json.Unmarshal(content, &state)
	}
	change(&state)
	content, err = json.Marshal(state)
	if err != nil {
		return err
	}
	return atomicfile.Write(path, content)
}

func (s *State) Compacted() {
	s.Held = nil
}

func (s *State) Hold(agent string, result Result) {
	for _, finding := range slices.Concat(result.Findings, result.Unformatted) {
		key := heldKey(agent, result.Root, finding.File)
		if s.Held == nil {
			s.Held = map[string]map[string]string{}
		}
		if s.Held[key] == nil {
			s.Held[key] = map[string]string{}
		}
		s.Held[key][finding.Fingerprint] = finding.Check
	}
}

func (s *State) Settle(agent string, result Result) Settled {
	settled := Settled{Fresh: Result{Checks: result.Checks, Formatted: result.Formatted, Root: result.Root}, Repeated: Result{Root: result.Root}}
	found := map[string]bool{}
	for _, finding := range slices.Concat(result.Findings, result.Unformatted) {
		found[heldKey(agent, result.Root, finding.File)+"\x00"+finding.Fingerprint] = true
	}
	for _, check := range result.Checks {
		switch check.Status {
		case OverTime:
			if s.Slow == nil {
				s.Slow = map[string][]string{}
			}
			if !slices.Contains(s.Slow[result.Root], check.Name) {
				s.Slow[result.Root] = append(s.Slow[result.Root], check.Name)
			}
		case Read:
			for _, name := range check.Files {
				key := heldKey(agent, result.Root, name)
				for held, heldCheck := range s.Held[key] {
					if heldCheck == check.Name && !found[key+"\x00"+held] {
						delete(s.Held[key], held)
					}
				}
				if len(s.Held[key]) == 0 {
					delete(s.Held, key)
				}
			}
		}
	}
	split := func(findings []Finding) ([]Finding, []Finding) {
		var fresh, repeated []Finding
		for _, finding := range findings {
			if _, held := s.Held[heldKey(agent, result.Root, finding.File)][finding.Fingerprint]; held {
				repeated = append(repeated, finding)
				continue
			}
			fresh = append(fresh, finding)
		}
		return fresh, repeated
	}
	settled.Fresh.Findings, settled.Repeated.Findings = split(result.Findings)
	settled.Fresh.Unformatted, settled.Repeated.Unformatted = split(result.Unformatted)
	return settled
}

func heldKey(agent string, root string, file string) string {
	return agent + "\x00" + filepath.Join(root, file)
}

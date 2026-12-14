package run

import (
	"context"
	"slices"
	"strings"
)

// Group is one lockstep group of the run's spec, each member a <project>/<plan>/<item>.
type Group struct {
	Members []string
	Name    string
}

// Queue is one checkout's commits its branch's upstream lacks, oldest first; Pushable counts the leading ones a push
// may carry.
type Queue struct {
	Branch   string
	Checkout string
	Commits  []Queued
	// Merge is the upstream branch as the remote names it, a full ref.
	Merge    string
	Pushable int
	Remote   string
	// Upstream is empty where the branch tracks none, and then nothing is queued.
	Upstream string
}

type Queued struct {
	// Foreign is a commit no commit event of the run holds.
	Foreign bool
	// Group is a lockstep group the commit's item is a member of and that is not ready, with the member it Waits on.
	Group   string
	Held    bool
	Item    string
	Reason  string
	SHA     string
	Subject string
	Waits   string
	member  string
}

// Cut joins each queue to the ledger and sets its Pushable, the commits before the first that is held or belongs to
// a lockstep group not ready. A group is ready when every member not in a delivered plan, keyed <project>/<plan>,
// has a commit, every member's commits are each in a checkout with a queue to push it from, and none of those commits
// is held, or lies behind a held commit or behind a commit of another group not ready: every group starts ready and
// is marked until nothing changes, since one group held holds each group queued behind it.
func Cut(state State, queues []Queue, groups []Group, delivered map[string]bool) {
	type made struct {
		item   string
		member string
	}
	tracked := map[string]bool{}
	for _, queue := range queues {
		tracked[queue.Checkout] = queue.Upstream != ""
	}
	commits := map[string]made{}
	committed := map[string]bool{}
	// A member is stranded by a commit in a checkout with no queue, one git could not read or whose branch tracks no
	// upstream: the other members' commits would go out without it.
	stranded := map[string]bool{}
	for _, tab := range state.Tabs {
		member := tab.Plan + "/" + tab.Item
		for _, commit := range tab.Commits {
			commits[commit.SHA] = made{item: tab.Item, member: member}
			committed[member], stranded[member] = true, stranded[member] || !tracked[tab.Checkout]
		}
	}
	memberOf := map[string][]int{}
	for at, group := range groups {
		for _, member := range group.Members {
			memberOf[member] = append(memberOf[member], at)
		}
	}
	for _, queue := range queues {
		for at := range queue.Commits {
			queued := &queue.Commits[at]
			by, ours := commits[queued.SHA]
			queued.Foreign, queued.Item, queued.member = !ours, by.item, by.member
			queued.Reason, queued.Held = state.Holds[queued.SHA]
		}
	}
	waits := make([]string, len(groups))
	blocked := func(at int) string {
		for _, member := range groups[at].Members {
			if !committed[member] && !delivered[member[:max(0, strings.LastIndex(member, "/"))]] || stranded[member] {
				return member
			}
		}
		for _, queue := range queues {
			behind := false
			for _, queued := range queue.Commits {
				for _, other := range memberOf[queued.member] {
					behind = behind || other != at && waits[other] != ""
				}
				behind = behind || queued.Held
				if behind && slices.Contains(memberOf[queued.member], at) {
					return queued.member
				}
			}
		}
		return ""
	}
	for changed := true; changed; {
		changed = false
		for at := range groups {
			if waits[at] == "" {
				waits[at] = blocked(at)
				changed = changed || waits[at] != ""
			}
		}
	}
	for index := range queues {
		queue := &queues[index]
		queue.Pushable = len(queue.Commits)
		for at := range queue.Commits {
			queued := &queue.Commits[at]
			for _, group := range memberOf[queued.member] {
				if waits[group] != "" && queued.Group == "" {
					queued.Group, queued.Waits = groups[group].Name, waits[group]
				}
			}
			if queued.Held || queued.Group != "" {
				queue.Pushable = min(queue.Pushable, at)
			}
		}
	}
}

// Resolve is the full sha the name stands for in the checkout, a prefix included; ok is false where it names no commit
// there.
func Resolve(ctx context.Context, checkout string, name string) (sha string, ok bool) {
	resolved, err := git(ctx, checkout, "rev-parse", "--verify", "--quiet", "--end-of-options", name+"^{commit}")
	return strings.TrimSpace(resolved), err == nil
}

// Unpushed reads the checkout's queue from git: what its branch has that the upstream it tracks lacks, each commit
// after its parents whatever their dates, so a push of one carries only commits listed before it. A branch tracking
// none, a detached HEAD included, gives a queue with no Upstream and no error.
func Unpushed(ctx context.Context, checkout string) (Queue, error) {
	queue := Queue{Checkout: checkout}
	branch, err := git(ctx, checkout, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return queue, err
	}
	queue.Branch = strings.TrimSpace(branch)
	upstream, err := git(ctx, checkout, "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{upstream}")
	if err != nil {
		return queue, nil
	}
	remote, err := git(ctx, checkout, "config", "--get", "branch."+queue.Branch+".remote")
	if err != nil {
		return queue, err
	}
	merge, err := git(ctx, checkout, "config", "--get", "branch."+queue.Branch+".merge")
	if err != nil {
		return queue, err
	}
	// A user's log.showSignature would add lines that are no commit.
	listed, err := git(ctx, checkout, "log", "--reverse", "--topo-order", "--no-show-signature", "--format=%H%x09%s", "@{upstream}..HEAD")
	if err != nil {
		return queue, err
	}
	queue.Merge, queue.Remote, queue.Upstream = strings.TrimSpace(merge), strings.TrimSpace(remote), strings.TrimSpace(upstream)
	for line := range strings.Lines(listed) {
		sha, subject, _ := strings.Cut(strings.TrimSuffix(line, "\n"), "\t")
		queue.Commits = append(queue.Commits, Queued{SHA: sha, Subject: subject})
	}
	return queue, nil
}

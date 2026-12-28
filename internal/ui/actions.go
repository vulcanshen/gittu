package ui

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	terminu "github.com/vulcanshen/terminu-go"

	"github.com/vulcanshen/gittu/internal/git"
)

const (
	item  = terminu.ItemScope
	panel = terminu.PanelScope
)

// rowKind is the kind and the name of the row under [1]'s cursor; "" when
// there is none.
func (h *historyScreen) rowKind() (kind, name string) {
	r, ok := h.cur().Current()
	if !ok || len(r.ID) < 2 {
		return "", ""
	}
	return r.ID[:2], r.ID[2:]
}

func (h *historyScreen) is(kind string) func() bool {
	return func() bool { k, _ := h.rowKind(); return k != kind }
}

func (h *historyScreen) branch() (git.Branch, bool) {
	k, name := h.rowKind()
	if k != kindBranch || h.g.snap == nil {
		return git.Branch{}, false
	}
	i := slices.IndexFunc(h.g.snap.Branches, func(b git.Branch) bool { return b.Name == name })
	if i < 0 {
		return git.Branch{}, false
	}
	return h.g.snap.Branches[i], true
}

func (h *historyScreen) remote() (git.RemoteBranch, bool) {
	k, name := h.rowKind()
	if k != kindRemote || h.g.snap == nil {
		return git.RemoteBranch{}, false
	}
	i := slices.IndexFunc(h.g.snap.Remotes, func(b git.RemoteBranch) bool { return b.Name == name })
	if i < 0 {
		return git.RemoteBranch{}, false
	}
	return h.g.snap.Remotes[i], true
}

func (h *historyScreen) stash() (git.Stash, bool) {
	k, name := h.rowKind()
	if k != kindStash || h.g.snap == nil {
		return git.Stash{}, false
	}
	i := slices.IndexFunc(h.g.snap.Stashes, func(s git.Stash) bool { return s.Ref == name })
	if i < 0 {
		return git.Stash{}, false
	}
	return h.g.snap.Stashes[i], true
}

// onCurrent reports the branch under the cursor is the one checked out: what
// works on another branch is off on it (tdp M6).
func (h *historyScreen) onCurrent() bool {
	b, ok := h.branch()
	return !ok || b.Current || !h.g.idle()
}

func (h *historyScreen) busyOr(f func() bool) func() bool {
	return func() bool { return !h.g.idle() || (f != nil && f()) }
}

// branchActions are [1]'s operations, by the kind of row (tdp P3, M2): a
// branch, a remote branch, a tag, a stash; and the panel's.
func (h *historyScreen) branchActions() []terminu.Action {
	g := h.g
	name := func() string { _, n := h.rowKind(); return n }
	off := h.busyOr(nil)
	return []terminu.Action{
		// A branch, a remote branch a local one goes with, a tag: Enter shows
		// its commit in [2]. A remote branch no local one goes with: Enter
		// checks it out as one, then shows it (the user).
		{Key: "Enter", Label: "Show", Desc: "its commit in [3]", Scope: item, Hint: "show",
			Hidden: func() bool {
				k, _ := h.rowKind()
				return k == "" || k == kindStash || k == kindRemote && !h.tracked()
			}, Do: h.showRef},
		{Key: "Enter", Label: "Check out", Desc: "as a local branch, and show it in [3]", Scope: item, Hint: "check out",
			Hidden: func() bool { k, _ := h.rowKind(); return k != kindRemote || h.tracked() }, Disabled: off,
			AskFor: h.askCheckoutRemote, Do: func() tea.Cmd { return h.checkoutRemote(true) }},
		// A branch.
		{Key: "c", Label: "Check out", Desc: "this branch", Scope: item,
			Hidden: h.is(kindBranch), Disabled: h.onCurrent,
			AskFor: func() *terminu.Ask {
				if !g.hasChanges() {
					return nil
				}
				return g.withChanges(&terminu.Ask{Title: "Check out", Subject: name(), Question: "Check out " + name() + "?", Verb: "check out"}, name())
			},
			Do: func() tea.Cmd {
				n := name()
				return g.run("Checking out…", "Checkout", func() error { return g.repo.Checkout(n, false) },
					func() tea.Cmd { return g.a.Toast(terminu.Success, "Checked out "+n) })
			}},
		{Key: "M", Label: "Merge", Desc: "it into the current branch", Scope: item,
			Hidden: h.is(kindBranch), Disabled: g.halfway(h.onCurrent), AskFor: func() *terminu.Ask { return h.g.askMerge(name()) },
			Do: func() tea.Cmd { return g.merge(name()) }},
		{Key: "b", Label: "Rebase", Desc: "the current branch onto it", Scope: item,
			Hidden: h.is(kindBranch), Disabled: g.halfway(h.onCurrent), AskFor: func() *terminu.Ask { return g.askRebase(name()) },
			Do: func() tea.Cmd { return g.rebase(name()) }},
		{Key: "r", Label: "Rename", Desc: "this branch", Scope: item,
			Hidden: h.is(kindBranch), Disabled: off, Do: func() tea.Cmd { return h.rename(name()) }},
		{Key: "x", Label: "Delete", Desc: "this branch", Scope: item, // x deletes (tdp K13)
			Hidden: h.is(kindBranch), Disabled: h.onCurrent,
			AskFor: func() *terminu.Ask {
				return &terminu.Ask{Title: "Delete", Subject: name(), Question: "Delete " + name() + "?", Verb: "delete"}
			},
			Do: func() tea.Cmd { return h.deleteBranch(name()) }},
		// Pull and Push work on the branch under the cursor, not checked out
		// (the user); on the current one they are the global ones, the
		// panel's keys first (tdp M4).
		{Key: "p", Label: "Pull", Desc: "this branch from its upstream", Scope: item,
			Hidden: h.is(kindBranch), Disabled: func() bool {
				b, ok := h.branch()
				if !ok || b.Current {
					return g.pullOff()
				}
				return off() || b.Upstream == "" || b.Gone // nothing to pull from (tdp M6)
			}, Do: func() tea.Cmd {
				if b, _ := h.branch(); !b.Current {
					return h.pullBranch(b)
				}
				return g.pull()
			}},
		{Key: "P", Label: "Push", Desc: "this branch to its upstream", Scope: item,
			Hidden: h.is(kindBranch), Disabled: func() bool {
				b, ok := h.branch()
				if !ok || b.Current {
					return g.pushOff()
				}
				return off() || g.snap == nil || g.snap.PushRemote(b.Upstream) == "" // no remote (tdp M6)
			}, Do: func() tea.Cmd {
				if b, _ := h.branch(); !b.Current {
					return h.pushBranch(b)
				}
				return g.push()
			}},
		// A remote branch.
		{Key: "c", Label: "Check out", Desc: "as a local branch tracking it", Scope: item,
			Hidden: h.is(kindRemote), Disabled: off,
			AskFor: h.askCheckoutRemote, Do: func() tea.Cmd { return h.checkoutRemote(false) }},
		{Key: "M", Label: "Merge", Desc: "it into the current branch", Scope: item,
			Hidden: h.is(kindRemote), Disabled: g.halfway(off), AskFor: func() *terminu.Ask { return g.askMerge(name()) },
			Do: func() tea.Cmd { return g.merge(name()) }},
		{Key: "b", Label: "Rebase", Desc: "the current branch onto it", Scope: item,
			Hidden: h.is(kindRemote), Disabled: g.halfway(off), AskFor: func() *terminu.Ask { return g.askRebase(name()) },
			Do: func() tea.Cmd { return g.rebase(name()) }},
		{Key: "x", Label: "Delete", Desc: "this branch on its remote", Scope: item,
			Hidden: h.is(kindRemote), Disabled: off,
			AskFor: func() *terminu.Ask {
				rb, _ := h.remote()
				return &terminu.Ask{Title: "Delete", Subject: rb.Name, Question: "Delete " + rb.Branch + " on " + rb.Remote + "?", Verb: "delete",
					Details: []string{"It is deleted for everyone using " + rb.Remote + ": it can't be undone here."}, Warn: []int{0}}
			},
			Do: func() tea.Cmd {
				rb, _ := h.remote()
				return g.run("Deleting…", "Delete", func() error { return g.repo.DeleteRemoteBranch(rb) },
					func() tea.Cmd { return g.a.Toast(terminu.Success, "Deleted "+rb.Branch+" on "+rb.Remote) })
			}},
		// A tag.
		{Key: "c", Label: "Check out", Desc: "this tag, HEAD detached", Scope: item,
			Hidden: h.is(kindTag), Disabled: off,
			AskFor: func() *terminu.Ask {
				return g.withChanges(&terminu.Ask{Title: "Check out", Subject: name(), Question: "Check out " + name() + "?", Verb: "check out",
					Details: []string{"HEAD is left detached: commits made there are on no branch."}, Warn: []int{0}}, name())
			},
			Do: func() tea.Cmd {
				n := name()
				return g.run("Checking out…", "Checkout", func() error { return g.repo.Checkout("refs/tags/"+n, true) },
					func() tea.Cmd { return g.a.Toast(terminu.Success, "Checked out "+n) })
			}},
		{Key: "x", Label: "Delete", Desc: "this tag here, not on a remote", Scope: item,
			Hidden: h.is(kindTag), Disabled: off,
			AskFor: func() *terminu.Ask {
				return &terminu.Ask{Title: "Delete", Subject: name(), Question: "Delete the tag " + name() + "?", Verb: "delete"}
			},
			Do: func() tea.Cmd {
				n := name()
				return g.run("Deleting…", "Delete", func() error { return g.repo.DeleteTag(n) },
					func() tea.Cmd { return g.a.Toast(terminu.Success, "Deleted the tag "+n) })
			}},
		{Label: "Push", Desc: "this tag to its remote", Scope: item,
			Hidden: h.is(kindTag), Disabled: func() bool {
				return off() || g.snap == nil || g.snap.PushRemote(g.snap.Upstream) == "" // no remote (tdp M6)
			}, Do: func() tea.Cmd {
				n := name()
				remote := g.snap.PushRemote(g.snap.Upstream)
				return g.run("Pushing…", "Push", func() error { return g.repo.PushTag(remote, n) },
					func() tea.Cmd { return g.a.Toast(terminu.Success, "Pushed the tag "+n+" to "+remote) })
			}},
		// A stash.
		{Key: "Enter", Label: "Show", Desc: "what it keeps, file by file", Scope: item, Hint: "show",
			Hidden: h.is(kindStash), Do: func() tea.Cmd {
				// What it keeps is its change against the commit it was made
				// on, which holds many: the files that differ (tdp note.8).
				st, _ := h.stash()
				base, name := st.SHA+"^1", "base of "+st.Ref
				h.tabs[3].ClearFilter() // going in to it (tdp panel.14, panel.10)
				g.a.Log(terminu.Info, "Opened "+st.Ref)
				return g.a.OpenDiff(h.branchP, terminu.DiffItem{Anchor: name, Other: st.Ref,
					Items: func() ([]terminu.DiffItem, error) { return h.commitItems(base, st.SHA, name, st.Ref) }})
			}},
		{Key: "a", Label: "Apply", Desc: "it to the working tree, keeping it", Scope: item,
			Hidden: h.is(kindStash), Disabled: off, Do: func() tea.Cmd { return h.applyStash(false) }},
		{Key: "o", Label: "Pop", Desc: "apply it, then drop it", Scope: item,
			Hidden: h.is(kindStash), Disabled: off, Do: func() tea.Cmd { return h.applyStash(true) }},
		{Key: "x", Label: "Drop", Desc: "delete it", Scope: item,
			Hidden: h.is(kindStash), Disabled: off,
			AskFor: func() *terminu.Ask {
				st, _ := h.stash()
				return &terminu.Ask{Title: "Drop", Subject: st.Ref, Question: "Drop " + st.Ref + "?", Verb: "drop",
					Details: []string{st.Message, "What it keeps is lost: it can't be undone here."}, Warn: []int{1}}
			},
			Do: func() tea.Cmd {
				st, _ := h.stash()
				return g.run("Dropping…", "Drop", func() error { return g.repo.StashDrop(st.Ref) },
					func() tea.Cmd { return g.a.Toast(terminu.Success, "Dropped "+st.Ref) })
			}},
		// The panel: [3] zoomed can be put back from here too (tdp screen.6).
		h.g.unzoom(),
	}
}

// showRef puts the focus on [2] with its cursor on the commit the row under
// [1]'s cursor points at, scrolled into sight (tdp K3: the user pressing
// Enter on a branch expects the graph).
func (h *historyScreen) showRef() tea.Cmd {
	r, ok := h.cur().Current()
	if !ok {
		return nil
	}
	name := r.ID[2:]
	sha := h.shaOf(r.ID)
	if !h.inGraph(sha) {
		return h.g.a.Toast(terminu.Info, name+" is not in the graph's "+strconv.Itoa(git.Limit)+" newest commits")
	}
	h.commits.ClearFilter() // an action of gittu's own puts the cursor on it (tdp panel.14)
	h.commits.Select(sha)
	return h.g.a.Focus(h.histP)
}

// tracked reports the remote branch under [1]'s cursor one a local branch
// goes with (git.Snapshot.Tracked): the graph draws it.
func (h *historyScreen) tracked() bool {
	rb, ok := h.remote()
	return ok && h.g.snap != nil && h.g.snap.Tracked(rb)
}

// askCheckoutRemote asks before the remote branch under [1]'s cursor is
// checked out: as the local branch of its name, made to track it when none.
func (h *historyScreen) askCheckoutRemote() *terminu.Ask {
	g := h.g
	rb, _ := h.remote()
	if h.hasLocal(rb.Branch) {
		return g.withChanges(&terminu.Ask{Title: "Check out", Subject: rb.Name, Question: "Check out " + rb.Branch + "?", Verb: "check out",
			Details: []string{"There is a local branch " + rb.Branch + " already: that one is checked out."}}, rb.Branch)
	}
	return g.withChanges(&terminu.Ask{Title: "Check out", Subject: rb.Name, Question: "Check out " + rb.Name + " as " + rb.Branch + "?", Verb: "check out",
		Details: []string{"A local branch " + rb.Branch + " is made, tracking " + rb.Name + "."}}, rb.Branch)
}

// checkoutRemote checks out the remote branch under [1]'s cursor; show puts
// [2]'s cursor on it after, the focus there (Enter, the user).
func (h *historyScreen) checkoutRemote(show bool) tea.Cmd {
	g := h.g
	rb, _ := h.remote()
	local := h.hasLocal(rb.Branch)
	return g.run("Checking out…", "Checkout", func() error { return g.repo.CheckoutRemote(rb, local) },
		func() tea.Cmd {
			done := g.a.Toast(terminu.Success, "Checked out "+rb.Branch)
			if !show || !h.inGraph(rb.SHA) {
				return done
			}
			h.commits.ClearFilter() // an action of gittu's own puts the cursor on it (tdp panel.14)
			h.commits.Select(rb.SHA)
			return tea.Batch(done, g.a.Focus(h.histP))
		})
}

func (h *historyScreen) hasLocal(name string) bool {
	return h.g.snap != nil && slices.ContainsFunc(h.g.snap.Branches, func(b git.Branch) bool { return b.Name == name })
}

func (h *historyScreen) applyStash(pop bool) tea.Cmd {
	g := h.g
	st, _ := h.stash()
	verb, done := "Apply", "Applied "
	if pop {
		verb, done = "Pop", "Popped "
	}
	return g.runWith(doneMsg{title: verb, ok: func() tea.Cmd { return g.a.Toast(terminu.Success, done+st.Ref) },
		conflicts: g.conflictsSaid(verb)}, verb+"ing…", func() error { return g.repo.StashApply(st.Ref, pop) })
}

// rename asks for a branch's new name (tdp text).
func (h *historyScreen) rename(old string) tea.Cmd {
	g := h.g
	return g.a.Text(terminu.TextInput{Title: "Rename", Subject: old, Glyph: glyphBranch, Prompt: "New name for " + old,
		Verb: "rename", Name: "Name", Old: old, Check: g.checkBranch,
		Done: func(n string) tea.Cmd {
			return g.run("Renaming…", "Rename", func() error { return g.repo.RenameBranch(old, n) },
				func() tea.Cmd {
					h.tabs[0].ClearFilter() // the cursor goes on the new name (tdp panel.14)
					h.tabs[0].Select(kindBranch + n)
					return g.a.Toast(terminu.Success, "Renamed "+old+" to "+n)
				})
		}})
}

// pullBranch brings a branch that is not checked out up to its upstream, only
// forward (git fetch <remote> <ref>:<branch>). One with commits of its own is
// told to be checked out to merge or rebase: git's line does not say why.
func (h *historyScreen) pullBranch(b git.Branch) tea.Cmd {
	g := h.g
	return g.runWith(doneMsg{title: "Pull",
		ok: func() tea.Cmd { return g.a.Toast(terminu.Success, "Pulled "+b.Name+" from "+b.Upstream) },
		failed: func(err error) tea.Cmd {
			if !git.NonFastForward(err) {
				return g.fail("Pull", b.Name, err)
			}
			cmd := g.a.ErrorAbout("Pull failed", b.Name, b.Name+" and "+b.Upstream+" have both moved on: it can't be fast-forwarded.",
				"Check out "+b.Name+" to merge or rebase it.")
			g.logAll(gitLines(err))
			return cmd
		}}, "Pulling…", func() error { return g.repo.PullBranch(b) })
}

// pushBranch pushes a branch that is not checked out to its upstream; one
// with none asks first, as Push does for the current one.
func (h *historyScreen) pushBranch(b git.Branch) tea.Cmd {
	g := h.g
	if b.Upstream == "" || b.UpstreamRemote == "" {
		return g.pushAndTrack(b.Name)
	}
	return g.run("Pushing…", "Push", func() error { return g.repo.PushBranch(b) },
		func() tea.Cmd { return g.a.Toast(terminu.Success, "Pushed "+b.Name+" to "+b.Upstream) })
}

// deleteBranch deletes a branch; one not merged asks again, as deleting it
// loses its commits.
func (h *historyScreen) deleteBranch(name string) tea.Cmd {
	g := h.g
	return g.runWith(doneMsg{title: "Delete",
		ok: func() tea.Cmd { return g.a.Toast(terminu.Success, "Deleted "+name) },
		failed: func(err error) tea.Cmd {
			if !errors.Is(err, git.ErrNotMerged) {
				return g.fail("Delete", name, err)
			}
			return g.a.Confirm(terminu.Ask{Title: "Delete", Subject: name, Question: "Delete " + name + " anyway?", Verb: "delete",
				Details: []string{name + " is not merged: its commits that are on no other branch are lost."}, Warn: []int{0}},
				func() tea.Cmd {
					return g.run("Deleting…", "Delete", func() error { return g.repo.DeleteBranch(name, true) },
						func() tea.Cmd { return g.a.Toast(terminu.Success, "Deleted "+name) })
				})
		}}, "Deleting…", func() error { return g.repo.DeleteBranch(name, false) })
}

// checkBranch is a new branch name's rule: git check-ref-format's.
func (g *gittu) checkBranch(name string) error {
	if !g.repo.ValidBranch(name) {
		return errors.New("Not a valid branch name")
	}
	if g.snap != nil && slices.ContainsFunc(g.snap.Branches, func(b git.Branch) bool { return b.Name == name }) {
		return errors.New("There is a branch " + name + " already")
	}
	return nil
}

func (g *gittu) checkTag(name string) error {
	if !g.repo.ValidTag(name) {
		return errors.New("Not a valid tag name")
	}
	if g.snap != nil && slices.ContainsFunc(g.snap.Tags, func(t git.Tag) bool { return t.Name == name }) {
		return errors.New("There is a tag " + name + " already")
	}
	return nil
}

// withChanges adds to a checkout's confirm a warning of the changes not
// committed, staged or not, when there are some: git takes them along to
// where it goes, or refuses when they would be overwritten (the user;
// untracked files are left as they are, so they don't count).
func (g *gittu) withChanges(a *terminu.Ask, to string) *terminu.Ask {
	if !g.hasChanges() {
		return a
	}
	a.Details = append(a.Details, "Changes not committed come along to "+to+"; git stops if they would be overwritten.")
	a.Warn = append(a.Warn, len(a.Details)-1)
	return a
}

func (g *gittu) currentName() string {
	if g.snap != nil && g.snap.Head != "" {
		return g.snap.Head
	}
	return "HEAD"
}

func (g *gittu) askMerge(what string) *terminu.Ask {
	return &terminu.Ask{Title: "Merge", Subject: what, Question: "Merge " + what + " into " + g.currentName() + "?", Verb: "merge"}
}

func (g *gittu) askRebase(onto string) *terminu.Ask {
	return &terminu.Ask{Title: "Rebase", Subject: onto, Question: "Rebase " + g.currentName() + " onto " + onto + "?", Verb: "rebase",
		Details: []string{"Its commits are made again on top of " + onto + "."}}
}

func (g *gittu) merge(what string) tea.Cmd {
	into := g.currentName()
	return g.runWith(doneMsg{title: "Merge",
		ok:        func() tea.Cmd { return g.a.Toast(terminu.Success, "Merged "+what+" into "+into) },
		conflicts: g.conflictsSaid("Merge")}, "Merging…", func() error { return g.repo.Merge(what) })
}

func (g *gittu) rebase(onto string) tea.Cmd {
	cur := g.currentName()
	return g.runWith(doneMsg{title: "Rebase",
		ok:        func() tea.Cmd { return g.a.Toast(terminu.Success, "Rebased "+cur+" onto "+onto) },
		conflicts: g.conflictsSaid("Rebase")}, "Rebasing…", func() error { return g.repo.Rebase(onto) })
}

// fileActions are [4]'s operations: on a file of the commit under [2]'s
// cursor; and the panel's, so that [4] zoomed can be put back from here too
// (tdp screen.6).
func (h *historyScreen) fileActions() []terminu.Action {
	return []terminu.Action{
		{Key: "Enter", Label: "Diff", Desc: "its two versions, UNIFIED or SPLIT", Scope: item, Hint: "diff",
			// binary: no text to compare, so no Diff (tdp panel.9, M6)
			Hidden: func() bool { it, ok := h.file(); return !ok || it.Text == nil },
			Do:     h.openFile},
		h.g.unzoom(),
	}
}

// commitActions are [2]'s operations: on a commit of the graph, or on a file
// of the level gone into; and the panel's (tdp P3, M2).
func (h *historyScreen) commitActions() []terminu.Action {
	g := h.g
	onGraph := func() bool { _, ok := h.current(); return !ok }
	off := h.busyOr(nil)
	short := func() string { c, _ := h.current(); return git.Short(c.SHA) }
	return []terminu.Action{
		{Key: "Enter", Label: "Files", Desc: "this commit changed, in [5]", Scope: item, Hint: "files",
			Hidden: onGraph, ToDetails: func() bool { return true }, Do: func() tea.Cmd { return nil }},
		h.diffMode(),
		{Key: "c", Label: "Check out", Desc: "this commit, HEAD detached", Scope: item,
			Hidden: onGraph, Disabled: off,
			AskFor: func() *terminu.Ask {
				return g.withChanges(&terminu.Ask{Title: "Check out", Subject: short(), Question: "Check out " + short() + "?", Verb: "check out",
					Details: []string{"HEAD is left detached: commits made there are on no branch."}, Warn: []int{0}}, short())
			},
			Do: func() tea.Cmd {
				c, _ := h.current()
				return g.run("Checking out…", "Checkout", func() error { return g.repo.Checkout(c.SHA, true) },
					func() tea.Cmd { return g.a.Toast(terminu.Success, "Checked out "+git.Short(c.SHA)) })
			}},
		{Key: "b", Label: "Branch", Desc: "a new one here, and check it out", Scope: item,
			Hidden: onGraph, Disabled: off, Do: func() tea.Cmd { c, _ := h.current(); return g.newBranch(c.SHA) }},
		{Key: "t", Label: "Tag", Desc: "this commit", Scope: item,
			Hidden: onGraph, Disabled: off, Do: func() tea.Cmd { c, _ := h.current(); return g.newTag(c.SHA) }},
		{Key: "M", Label: "Merge", Desc: "it into the current branch", Scope: item,
			Hidden: onGraph, Disabled: g.halfway(off), AskFor: func() *terminu.Ask { return g.askMerge(short()) },
			Do: func() tea.Cmd { c, _ := h.current(); return g.merge(c.SHA) }},
		{Label: "Rebase", Desc: "the current branch onto it", Scope: item, // no hotkey: not by a stray key
			Hidden: onGraph, Disabled: g.halfway(off), AskFor: func() *terminu.Ask { return g.askRebase(short()) },
			Do: func() tea.Cmd { c, _ := h.current(); return g.rebase(c.SHA) }},
		{Label: "Cherry-pick", Desc: "it onto the current branch", Scope: item,
			Hidden: onGraph, Disabled: g.halfway(off),
			AskFor: func() *terminu.Ask {
				return &terminu.Ask{Title: "Cherry-pick", Subject: short(), Question: "Cherry-pick " + short() + " onto " + g.currentName() + "?", Verb: "cherry-pick"}
			},
			Do: func() tea.Cmd {
				c, _ := h.current()
				return g.runWith(doneMsg{title: "Cherry-pick",
					ok:        func() tea.Cmd { return g.a.Toast(terminu.Success, "Cherry-picked "+git.Short(c.SHA)) },
					conflicts: g.conflictsSaid("Cherry-pick")}, "Cherry-picking…", func() error { return g.repo.CherryPick(c) })
			}},
		{Label: "Revert", Desc: "it with a new commit", Scope: item,
			Hidden: onGraph, Disabled: g.halfway(off),
			AskFor: func() *terminu.Ask {
				return &terminu.Ask{Title: "Revert", Subject: short(), Question: "Revert " + short() + "?", Verb: "revert",
					Details: []string{"A new commit on " + g.currentName() + " undoes what it did."}}
			},
			Do: func() tea.Cmd {
				c, _ := h.current()
				return g.runWith(doneMsg{title: "Revert",
					ok:        func() tea.Cmd { return g.a.Toast(terminu.Success, "Reverted "+git.Short(c.SHA)) },
					conflicts: g.conflictsSaid("Revert")}, "Reverting…", func() error { return g.repo.Revert(c) })
			}},
		{Label: "Reset", Desc: "the current branch to here", Scope: item, // no hotkey: not by a stray key
			Hidden: onGraph, Disabled: h.busyOr(func() bool { return g.snap == nil || g.snap.HeadSHA == "" }), Do: h.reset},
		{Key: "y", Label: "Copy hash", Desc: "the whole hash, to the clipboard", Scope: item,
			Hidden: onGraph, Do: func() tea.Cmd {
				c, _ := h.current()
				terminu.Clipboard(c.SHA)
				return g.a.Toast(terminu.Success, "Copied "+git.Short(c.SHA))
			}},
		// trace (the user): on the Current tab, n and N go down and up from
		// commit to commit the branch on the left reaches, merged ones too.
		{Key: "n", Label: "Next commit", Desc: "older, that the branch on the left reaches", Scope: panel,
			Hidden: func() bool { return g.all }, Disabled: func() bool { return g.snap == nil || g.snap.HeadSHA == "" },
			Do: func() tea.Cmd { return h.trace(true) }},
		{Key: "N", Label: "Previous commit", Desc: "newer, that the branch on the left reaches", Scope: panel,
			Hidden: func() bool { return g.all }, Disabled: func() bool { return g.snap == nil || g.snap.HeadSHA == "" },
			Do: func() tea.Cmd { return h.trace(false) }},
		{Label: "Show remote branches", Desc: "in the graph", Scope: panel, // no hotkey: not by a stray key
			Hidden: func() bool { return g.remote }, Do: func() tea.Cmd { return h.setRemote(true) }},
		{Label: "Hide remote branches", Desc: "from the graph", Scope: panel,
			Hidden: func() bool { return !g.remote }, Do: func() tea.Cmd { return h.setRemote(false) }},
		g.zoom(), g.unzoom(),
	}
}

// setAll is [2]'s tab: All, main's line on the left, or Current, the line
// of what [1]'s cursor is on (the user).
func (h *historyScreen) setAll(all bool) tea.Cmd {
	g := h.g
	g.all = all
	if g.snap != nil {
		h.show(g.snap, true)
	}
	return nil
}

// setRemote draws the remote branches in the graph, or not (tdp P3).
func (h *historyScreen) setRemote(remote bool) tea.Cmd {
	g := h.g
	g.remote = remote
	h.commits.ClearFilter() // what [2] lists changes (tdp panel.14)
	snap, err := g.repo.Read(remote)
	g.show(snap, err)
	g.status.takeReread() // read at the user's word, not a change from outside
	if err != nil {
		return g.readFailed(err)
	}
	if remote {
		g.a.Log(terminu.Info, "Showing remote branches")
	} else {
		g.a.Log(terminu.Info, "Hiding remote branches")
	}
	return nil
}

// reset asks how to reset the current branch to the commit under the cursor:
// soft, mixed, or hard after a confirm (tdp select, F6).
func (h *historyScreen) reset() tea.Cmd {
	g := h.g
	c, _ := h.current()
	modes := []string{"soft", "mixed", "hard"}
	options := []string{
		"Soft: keep the changes, staged",
		"Mixed: keep the changes, unstaged",
		"Hard: throw the changes away",
	}
	do := func(mode string) tea.Cmd {
		return g.run("Resetting…", "Reset", func() error { return g.repo.Reset(mode, c.SHA) },
			func() tea.Cmd {
				return g.a.Toast(terminu.Success, "Reset "+g.currentName()+" to "+git.Short(c.SHA)+" ("+mode+")")
			})
	}
	return g.a.Select(terminu.Select{Title: "Reset", Subject: git.Short(c.SHA), Glyph: glyphCommit, Options: options,
		// h is a movement key (tdp K12): Hard takes H, which is also harder to
		// press by mistake.
		Keys: []string{"s", "m", "H"}, Selected: -1,
		Done: func(i int) tea.Cmd {
			if modes[i] != "hard" {
				return do(modes[i])
			}
			return g.a.Confirm(terminu.Ask{Title: "Reset", Subject: git.Short(c.SHA), Verb: "reset",
				Question: "Reset " + g.currentName() + " to " + git.Short(c.SHA) + " and throw the changes away?",
				Details:  []string{"Every change not committed is lost: it can't be undone."}, Warn: []int{0}},
				func() tea.Cmd { return do("hard") })
		}})
}

// newBranch asks for the name of a branch to make at ref ("" for HEAD) and
// checks it out.
func (g *gittu) newBranch(ref string) tea.Cmd {
	at := "HEAD"
	if ref != "" {
		at = git.Short(ref)
	}
	return g.a.Text(terminu.TextInput{Title: "New branch", Glyph: glyphBranch, Prompt: "A branch at " + at + ", checked out",
		Verb: "make", Name: "Name", Check: g.checkBranch,
		Done: func(n string) tea.Cmd {
			return g.run("Branching…", "Branch", func() error { return g.repo.NewBranch(n, ref) },
				func() tea.Cmd {
					g.history.tabs[0].ClearFilter() // the cursor goes on the new branch (tdp panel.14)
					g.history.tabs[0].Select(kindBranch + n)
					return g.a.Toast(terminu.Success, "Made and checked out "+n)
				})
		}})
}

// newTag asks for the name of a tag to make at ref ("" for HEAD).
func (g *gittu) newTag(ref string) tea.Cmd {
	at := "HEAD"
	if ref != "" {
		at = git.Short(ref)
	}
	return g.a.Text(terminu.TextInput{Title: "New tag", Glyph: glyphTag, Prompt: "A tag at " + at,
		Verb: "tag", Name: "Name", Check: g.checkTag,
		Done: func(n string) tea.Cmd {
			return g.run("Tagging…", "Tag", func() error { return g.repo.NewTag(n, ref) },
				func() tea.Cmd {
					g.history.tabs[2].ClearFilter() // the cursor goes on the new tag (tdp panel.14)
					g.history.tabs[2].Select(kindTag + n)
					return g.a.Toast(terminu.Success, "Tagged "+at+" as "+n)
				})
		}})
}

// globalActions are what works on the whole repository (tdp P3, M4).
func (g *gittu) globalActions() []terminu.Action {
	off := func() bool { return !g.idle() }
	state := func(op string) func() bool {
		return func() bool { return g.snap == nil || g.snap.State.Op != op }
	}
	acts := []terminu.Action{
		{Key: "c", Label: "Commit", Desc: "the staged changes", Disabled: func() bool { return off() || !g.hasStaged() }, Do: g.commit},
		{Label: "Amend", Desc: "the last commit with the staged changes, its message to keep or change",
			Disabled: func() bool { return off() || g.snap == nil || g.snap.HeadSHA == "" },
			AskFor: func() *terminu.Ask {
				if !g.repo.Pushed() {
					return nil // nothing to warn of: straight to its message
				}
				return &terminu.Ask{Title: "Amend", Question: "Amend the last commit?", Verb: "amend",
					Details: []string{firstLine(g.repo.LastMessage()), "It is on " + g.snap.Upstream + " already: pushing it again takes a force push."},
					Warn:    []int{1}}
			},
			Do: g.amend},
		{Key: "p", Label: "Pull", Desc: "the current branch from its upstream", Disabled: g.pullOff, Do: g.pull},
		{Label: "Pull all", Desc: "fetch every remote, then pull the current branch", Disabled: g.pullOff, Do: g.pullAll}, // as Pull (tdp M6)
		{Key: "P", Label: "Push", Desc: "the current branch to its upstream", Disabled: g.pushOff, Do: g.push},
		{Key: "f", Label: "Fetch", Desc: "every remote", Disabled: func() bool {
			return off() || g.snap == nil || len(g.snap.RemoteNames) == 0 // no remote to fetch from (tdp M6)
		}, Do: func() tea.Cmd {
			return g.run("Fetching…", "Fetch", g.repo.Fetch, func() tea.Cmd { return g.a.Toast(terminu.Success, "Fetched every remote") })
		}},
		{Key: "b", Label: "Branch", Desc: "a new one at HEAD, and check it out", Disabled: func() bool { return off() || g.snap == nil || g.snap.HeadSHA == "" },
			Do: func() tea.Cmd { return g.newBranch("") }},
		{Key: "M", Label: "Merge", Desc: "a branch into the current one", Disabled: func() bool {
			return g.halfway(off)() || len(g.mergeable()) == 0 // no other branch (tdp M6)
		}, Do: g.pickMerge},
		{Key: "t", Label: "Tag", Desc: "HEAD", Disabled: func() bool { return off() || g.snap == nil || g.snap.HeadSHA == "" },
			Do: func() tea.Cmd { return g.newTag("") }},
		{Key: "S", Label: "Stash", Desc: "the uncommitted changes", Disabled: func() bool {
			return off() || !g.hasChanges() || g.snap.HeadSHA == "" // git stashes nothing before the first commit (tdp M6)
		}, Do: g.stash},
		{Label: "Discard all", Desc: "every change to the tracked files", Disabled: func() bool { // no key: not by a stray X (the user)
			return off() || !g.hasChanges() || g.snap.HeadSHA == "" // no commit to go back to (tdp M6)
		},
			Ask: &terminu.Ask{Title: "Discard all", Question: "Discard every change to the tracked files?", Verb: "discard",
				Details: []string{"What is not committed is lost: it can't be undone. Untracked files stay."}, Warn: []int{0}},
			Do: func() tea.Cmd {
				return g.run("Discarding…", "Discard", g.repo.DiscardAll, func() tea.Cmd { return g.a.Toast(terminu.Success, "Discarded every change") })
			}},
		{Key: "R", Label: "Refresh", Desc: "read the repository again", Do: func() tea.Cmd { return g.read(true) }},
	}
	for _, op := range []string{"merge", "rebase", "cherry-pick", "revert"} {
		acts = append(acts, terminu.Action{Key: "A", Label: "Abort " + op, Desc: "the " + op + " under way", Hidden: state(op), Disabled: off,
			Ask: &terminu.Ask{Title: "Abort", Question: "Abort the " + op + "?", Verb: "abort",
				Details: []string{"Everything goes back to how it was before the " + op + "; conflicts you have resolved are lost."}, Warn: []int{0}},
			Do: func() tea.Cmd {
				return g.run("Aborting…", "Abort", func() error { return g.repo.Abort(op) },
					func() tea.Cmd { return g.a.Toast(terminu.Success, "Aborted the "+op) })
			}})
	}
	for _, op := range []string{"rebase", "cherry-pick", "revert"} {
		acts = append(acts, terminu.Action{Label: "Continue " + op, Desc: "with the conflicts resolved", Hidden: state(op),
			Disabled: func() bool { return off() || g.hasConflicts() },
			Do: func() tea.Cmd {
				return g.runWith(doneMsg{title: "Continue",
					ok:        func() tea.Cmd { return g.a.Toast(terminu.Success, "Went on with the "+op) },
					conflicts: g.conflictsSaid(strings.ToUpper(op[:1]) + op[1:])}, "Continuing…", func() error { return g.repo.Continue(op) })
			}})
	}
	return acts
}

func (g *gittu) hasStaged() bool {
	return g.snap != nil && slices.ContainsFunc(g.snap.Files, func(f git.File) bool { return f.Staged() }) ||
		g.snap != nil && g.snap.State.Op == "merge" && !g.hasConflicts()
}

func (g *gittu) hasChanges() bool {
	return g.snap != nil && slices.ContainsFunc(g.snap.Files, func(f git.File) bool { return !f.Untracked() })
}

func (g *gittu) hasConflicts() bool {
	return g.snap != nil && slices.ContainsFunc(g.snap.Files, func(f git.File) bool { return f.Conflicted() })
}

func (g *gittu) pull() tea.Cmd {
	return g.runWith(doneMsg{title: "Pull",
		ok:        func() tea.Cmd { return g.a.Toast(terminu.Success, "Pulled "+g.currentName()) },
		conflicts: g.conflictsSaid("Pull")}, "Pulling…", g.repo.Pull)
}

// pullAll fetches every remote, then pulls the current branch (git pull
// --all): the user's Pull all (sync).
func (g *gittu) pullAll() tea.Cmd {
	return g.runWith(doneMsg{title: "Pull all",
		ok:        func() tea.Cmd { return g.a.Toast(terminu.Success, "Fetched every remote and pulled "+g.currentName()) },
		conflicts: g.conflictsSaid("Pull")}, "Pulling…", g.repo.PullAll)
}

// upstreamGone reports the current branch's upstream deleted on the remote.
func (g *gittu) upstreamGone() bool {
	for _, b := range g.snap.Branches {
		if b.Current {
			return b.Gone
		}
	}
	return false
}

// pullOff reports Pull off: nothing runs, a branch checked out with an
// upstream still there (tdp M6).
func (g *gittu) pullOff() bool {
	return !g.idle() || g.snap == nil || g.snap.Head == "" || g.snap.Upstream == "" || g.upstreamGone()
}

// pushOff reports Push off: nothing runs, a branch checked out with a commit,
// and a remote to push it to (tdp M6).
func (g *gittu) pushOff() bool {
	return !g.idle() || g.snap == nil || g.snap.Head == "" || g.snap.HeadSHA == "" || g.snap.PushRemote(g.snap.Upstream) == ""
}

// push pushes the current branch; one with no upstream asks first to push it
// to the remote and track it there.
func (g *gittu) push() tea.Cmd {
	branch := g.snap.Head
	if g.snap.Upstream != "" {
		return g.run("Pushing…", "Push", func() error { return g.repo.Push("", branch, false) },
			func() tea.Cmd { return g.a.Toast(terminu.Success, "Pushed "+branch+" to "+g.snap.Upstream) })
	}
	return g.pushAndTrack(branch)
}

// pushAndTrack asks to push a branch with no upstream to the remote and
// track it there (git push -u).
func (g *gittu) pushAndTrack(branch string) tea.Cmd {
	remote := g.snap.PushRemote("")
	return g.a.Confirm(terminu.Ask{Title: "Push", Subject: branch, Question: "Push " + branch + " to " + remote + " and track it?", Verb: "push",
		Details: []string{branch + " has no upstream yet: it becomes " + remote + "/" + branch + "."}},
		func() tea.Cmd {
			return g.run("Pushing…", "Push", func() error { return g.repo.Push(remote, branch, true) },
				func() tea.Cmd { return g.a.Toast(terminu.Success, "Pushed "+branch+" to "+remote+"/"+branch) })
		})
}

// pickMerge asks which branch to merge into the current one (tdp select).
func (g *gittu) pickMerge() tea.Cmd {
	names := g.mergeable()
	return g.a.Select(terminu.Select{Title: "Merge", Subject: g.currentName(), Glyph: glyphBranch, Options: names, Selected: -1,
		Done: func(i int) tea.Cmd {
			return g.a.Confirm(*g.askMerge(names[i]), func() tea.Cmd { return g.merge(names[i]) })
		}})
}

// mergeable are the branches the current one can take in: the other local
// ones, then the remote ones.
func (g *gittu) mergeable() []string {
	if g.snap == nil {
		return nil
	}
	var names []string
	for _, b := range g.snap.Branches {
		if !b.Current {
			names = append(names, b.Name)
		}
	}
	for _, rb := range g.snap.Remotes {
		names = append(names, rb.Name)
	}
	return names
}

// stash asks for a message and puts the uncommitted changes away.
func (g *gittu) stash() tea.Cmd {
	own := g.stashMessage()
	do := func(msg string) tea.Cmd {
		msg = strings.TrimSpace(msg)
		if msg == own {
			msg = "" // git writes its own: the same words
		}
		return g.run("Stashing…", "Stash", func() error { return g.repo.Stash(msg) },
			func() tea.Cmd {
				g.history.tabs[3].ClearFilter() // the cursor goes on the new stash (tdp K3, panel.14)
				g.history.tabs[3].Select(kindStash + "stash@{0}")
				return g.a.Toast(terminu.Success, "Stashed the changes")
			})
	}
	return g.a.Text(terminu.TextInput{Title: "Stash", Glyph: glyphStash, Prompt: "A message for the stash",
		Verb: "stash", Name: "Message", Suggest: own, Done: do})
}

// stashMessage is the message git gives a stash with none, offered as the
// suggested value (tdp input.6): WIP on <branch>: <short hash> <subject>.
func (g *gittu) stashMessage() string {
	s := g.snap
	if s == nil || s.HeadSHA == "" {
		return ""
	}
	branch := s.Head
	if branch == "" {
		branch = "(no branch)"
	}
	msg := "WIP on " + branch + ": " + git.Short(s.HeadSHA)
	for _, c := range s.Commits {
		if c.SHA == s.HeadSHA {
			msg += " " + c.Subject
			break
		}
	}
	return msg
}

package main

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/notes"
)

func TestRunForgetForgetsASupersededNoteWithEveryCorrection(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	output, code := runCommand(t, "remember", "--kind", "decision", "--session", "", "Pin pydantic below 2.14.")
	require.Equal(t, 0, code, output)
	original := readRemembered(t, output)
	var corrections []string
	for _, words := range []string{"Pin pydantic below 2.15.", "Pin pydantic below 2.16."} {
		output, code = runCommand(t, "remember", "--kind", "decision", "--session", "", "--supersedes", original.ID, words)
		require.Equal(t, 0, code, output)
		corrections = append(corrections, readRemembered(t, output).ID)
	}

	output, code = runCommand(t, "forget", corrections[0], original.ID)
	require.Equal(t, 1, code, output)
	require.Equal(t, "ele: note "+corrections[1]+" supersedes "+original.ID+"; forget "+corrections[1]+" first, or leave both\n", output, "a correction left live still hides the original")

	output, code = runCommand(t, "forget", corrections[0], corrections[1], original.ID)
	require.Equal(t, 0, code, output)
	require.NotContains(t, output, "live again")
	output, code = runCommand(t, "context")
	require.Equal(t, 0, code, output)
	require.NotContains(t, output, "Pin pydantic below")
}

func TestRunForgetMovesANoteOutOfContextUntilRestored(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	output, code := runCommand(t, "remember", "--kind", "decision", "--session", "", "Pin pydantic below 2.14.")
	require.Equal(t, 0, code, output)
	note := readRemembered(t, output)

	output, code = runCommand(t, "forget", note.ID)
	require.Equal(t, 0, code, output)
	require.Equal(t, "Forgot note "+note.ID+".\n", output)
	require.FileExists(t, filepath.Join(home, "data", "forgotten", "corp", note.ID+".md"))
	output, code = runCommand(t, "context")
	require.Equal(t, 0, code, output)
	require.NotContains(t, output, "Pin pydantic")
	output, code = runCommand(t, "recall", "--kind", "note", "pydantic")
	require.Equal(t, 0, code, output)
	require.NotContains(t, output, note.ID, "the sync recall runs drops the forgotten note")

	output, code = runCommand(t, "forget", "--restore", note.ID)
	require.Equal(t, 0, code, output)
	require.Equal(t, "Restored note "+note.ID+".\n", output)
	output, code = runCommand(t, "context")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "Pin pydantic below 2.14.")
}

func TestRunForgetMovesNothingWhenANoteIsInBothFolders(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	var ids []string
	for _, words := range []string{"Pin pydantic below 2.14.", "Keep the wrapper."} {
		output, code := runCommand(t, "remember", "--kind", "decision", "--session", "", words)
		require.Equal(t, 0, code, output)
		ids = append(ids, readRemembered(t, output).ID)
	}
	output, code := runCommand(t, "forget", ids[0], ids[1])
	require.Equal(t, 0, code, output)
	writeFile(t, filepath.Join(home, "data", "notes", "corp", ids[1]+".md"), "copied back by hand\n")

	output, code = runCommand(t, "forget", "--restore", ids[0], ids[1])
	require.Equal(t, 1, code, output)
	require.Contains(t, output, "note "+ids[1]+" is in both")
	require.FileExists(t, filepath.Join(home, "data", "forgotten", "corp", ids[0]+".md"), "the note without a clash stays forgotten too")

	output, code = runCommand(t, "remember", "--kind", "fact", "--everywhere", "--session", "", "The machine runs macOS.")
	require.Equal(t, 0, code, output)
	everywhere := readRemembered(t, output).ID
	writeFile(t, filepath.Join(home, "data", "forgotten", notes.OwnerEverywhere, everywhere+".md"), "forgotten earlier by hand\n")
	output, code = runCommand(t, "forget", everywhere)
	require.Equal(t, 1, code, output)
	require.Contains(t, output, "note "+everywhere+" is in both", "checked in the note's own folder, not the owner's")
}

func TestRunForgetMovesNothingWhenAnIDIsUnknown(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	output, code := runCommand(t, "remember", "--kind", "decision", "--session", "", "Pin pydantic below 2.14.")
	require.Equal(t, 0, code, output)
	note := readRemembered(t, output)

	output, code = runCommand(t, "forget", note.ID, "20261017-ffffff")
	require.Equal(t, 1, code, output)
	require.Equal(t, "ele: corp has no live note 20261017-ffffff; --owner <name> for another owner's\n", output)
	require.FileExists(t, filepath.Join(home, "data", "notes", "corp", note.ID+".md"))

	output, code = runCommand(t, "forget", "--restore", note.ID)
	require.Equal(t, 1, code, output)
	require.Contains(t, output, "corp has no forgotten note "+note.ID)
}

func TestRunForgetOfACorrectionRevivesWhatItSuperseded(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	output, code := runCommand(t, "remember", "--kind", "decision", "--session", "", "Pin pydantic below 2.14.")
	require.Equal(t, 0, code, output)
	original := readRemembered(t, output)
	output, code = runCommand(t, "remember", "--kind", "decision", "--session", "", "Pin httpx below 0.28.")
	require.Equal(t, 0, code, output)
	related := readRemembered(t, output)
	output, code = runCommand(t, "remember", "--kind", "decision", "--session", "", "--supersedes", original.ID, "--supersedes", related.ID, "Pin pydantic below 2.15 and httpx below 0.29.")
	require.Equal(t, 0, code, output)
	correction := readRemembered(t, output)

	output, code = runCommand(t, "forget", related.ID)
	require.Equal(t, 1, code, output)
	require.Equal(t, "ele: note "+correction.ID+" supersedes "+related.ID+"; forget "+correction.ID+" first, or leave both\n", output)

	output, code = runCommand(t, "forget", correction.ID)
	require.Equal(t, 0, code, output)
	require.Equal(t, "Forgot note "+correction.ID+".\nNote "+original.ID+", which it superseded, is live again.\nNote "+related.ID+", which it superseded, is live again.\n", output)
	output, code = runCommand(t, "context")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "Pin pydantic below 2.14.")
	require.Contains(t, output, "Pin httpx below 0.28.")
}

func TestRunForgetRestoreRefusesANoteALiveNoteAlreadySays(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	output, code := runCommand(t, "remember", "--kind", "decision", "--session", "", "Pin pydantic below 2.14.")
	require.Equal(t, 0, code, output)
	forgotten := readRemembered(t, output)
	output, code = runCommand(t, "forget", forgotten.ID)
	require.Equal(t, 0, code, output)
	output, code = runCommand(t, "remember", "--kind", "decision", "--session", "", "Pin pydantic below 2.14.")
	require.Equal(t, 0, code, output)
	live := readRemembered(t, output)

	output, code = runCommand(t, "forget", "--restore", forgotten.ID)
	require.Equal(t, 1, code, output)
	require.Equal(t, "ele: note "+live.ID+" already says what "+forgotten.ID+" says; nothing restored\n", output)
	require.FileExists(t, filepath.Join(home, "data", "forgotten", "corp", forgotten.ID+".md"))

	output, code = runCommand(t, "forget", live.ID)
	require.Equal(t, 0, code, output)
	output, code = runCommand(t, "forget", "--restore", forgotten.ID, live.ID)
	require.Equal(t, 1, code, output)
	require.Equal(t, "ele: note "+forgotten.ID+" already says what "+live.ID+" says; nothing restored\n", output, "two forgotten notes saying the same are not both restored")
	require.FileExists(t, filepath.Join(home, "data", "forgotten", "corp", forgotten.ID+".md"))
}

func TestRunForgetRestoresAClosedHandoffBesideAPendingOne(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	output, code := runCommand(t, "remember", "--kind", "handoff", "--session", "", "Continue finish-build.")
	require.Equal(t, 0, code, output)
	closed := readRemembered(t, output)
	output, code = runCommand(t, "handoff", "close", closed.ID)
	require.Equal(t, 0, code, output)
	output, code = runCommand(t, "forget", closed.ID)
	require.Equal(t, 0, code, output)
	output, code = runCommand(t, "remember", "--kind", "handoff", "--session", "", "Continue finish-build.")
	require.Equal(t, 0, code, output)

	output, code = runCommand(t, "forget", "--restore", closed.ID)
	require.Equal(t, 0, code, "a closed handoff never shows, so it repeats nothing: %s", output)
	require.FileExists(t, filepath.Join(home, "data", "notes", "corp", closed.ID+".md"))
}

func TestRunForgetRestoresAFlagSayingWhatAnotherDoes(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	t.Setenv("CLAUDE_CODE_SESSION_ID", "running-1")
	flagged := func() notes.Note {
		output, code := runCommand(t, "flag", "bad", "Skipped the gate.")
		require.Equal(t, 0, code, output)
		return readFlagged(t, output)
	}
	first := flagged()
	flagged()

	output, code := runCommand(t, "forget", first.ID)
	require.Equal(t, 0, code, output)
	output, code = runCommand(t, "forget", "--restore", first.ID)
	require.Equal(t, 0, code, "each flag marks its own moment, so the same words are no duplicate: %s", output)
}

func TestRunForgetRestoresASupersededNoteBesideOneSayingTheSame(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	output, code := runCommand(t, "remember", "--kind", "decision", "--session", "", "Pin pydantic below 2.14.")
	require.Equal(t, 0, code, output)
	original := readRemembered(t, output)
	output, code = runCommand(t, "remember", "--kind", "decision", "--session", "", "--supersedes", original.ID, "Pin pydantic below 2.15.")
	require.Equal(t, 0, code, output)
	correction := readRemembered(t, output)
	output, code = runCommand(t, "forget", correction.ID, original.ID)
	require.Equal(t, 0, code, "forgotten with its correction, the original hides nothing: %s", output)
	output, code = runCommand(t, "forget", "--restore", correction.ID)
	require.Equal(t, 0, code, output)
	output, code = runCommand(t, "remember", "--kind", "decision", "--session", "", "Pin pydantic below 2.14.")
	require.Equal(t, 0, code, output)

	output, code = runCommand(t, "forget", "--restore", original.ID)
	require.Equal(t, 0, code, "a superseded note shows nowhere, so it repeats nothing: %s", output)
	require.FileExists(t, filepath.Join(home, "data", "notes", "corp", original.ID+".md"))
}

func TestRunForgetSaysHowToCloseACandidateItRevives(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	output, code := runCommand(t, "remember", "--kind", "reminder", "--due", "2099-01-01", "--session", "", "Plan candidate: first wording.")
	require.Equal(t, 0, code, output)
	first := readRemembered(t, output)
	output, code = runCommand(t, "remember", "--kind", "reminder", "--due", "2099-01-01", "--session", "", "--supersedes", first.ID, "Plan candidate: reworded.")
	require.Equal(t, 0, code, output)
	reworded := readRemembered(t, output)

	output, code = runCommand(t, "forget", reworded.ID)
	require.Equal(t, 0, code, output)
	require.Equal(t, "Forgot note "+reworded.ID+".\nNote "+first.ID+", which it superseded, is live again.\n"+
		"It is a plan candidate: a finished one is closed by a decision superseding its newest wording, which keeps every earlier wording closed: Done: <where>; <gist>. ele forget --restore "+reworded.ID+" undoes this forget.\n", output)

	output, code = runCommand(t, "remember", "--kind", "decision", "--session", "", "--supersedes", first.ID, "Done: cmd/ele; first wording.")
	require.Equal(t, 0, code, output)
	done := readRemembered(t, output)
	output, code = runCommand(t, "forget", "--owner", "corp", done.ID)
	require.Equal(t, 0, code, output)
	require.Equal(t, "Forgot note "+done.ID+".\nNote "+first.ID+", which it superseded, is live again.\n"+
		"It is a plan candidate: a finished one is closed by a decision superseding its newest wording, which keeps every earlier wording closed: Done: <where>; <gist>. ele forget --owner corp --restore "+done.ID+" undoes this forget.\n", output, "a decision forgotten by mistake revives its candidate too")

	output, code = runCommand(t, "remember", "--kind", "decision", "--session", "", "Pin httpx below 0.28.")
	require.Equal(t, 0, code, output)
	plain := readRemembered(t, output)
	output, code = runCommand(t, "remember", "--kind", "decision", "--session", "", "--supersedes", plain.ID, "Pin httpx below 0.29.")
	require.Equal(t, 0, code, output)
	output, code = runCommand(t, "forget", readRemembered(t, output).ID)
	require.Equal(t, 0, code, output)
	require.NotContains(t, output, "plan candidate", "a note that is no candidate gets no hint")
}

func TestRunForgetSaysLiveAgainOnlyOnceNothingElseSupersedes(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	output, code := runCommand(t, "remember", "--kind", "decision", "--session", "", "Pin pydantic below 2.14.")
	require.Equal(t, 0, code, output)
	original := readRemembered(t, output)
	var corrections []string
	for _, words := range []string{"Pin pydantic below 2.15.", "Pin pydantic below 2.16."} {
		output, code = runCommand(t, "remember", "--kind", "decision", "--session", "", "--supersedes", original.ID, words)
		require.Equal(t, 0, code, output)
		corrections = append(corrections, readRemembered(t, output).ID)
	}

	output, code = runCommand(t, "forget", corrections[0])
	require.Equal(t, 0, code, output)
	require.Equal(t, "Forgot note "+corrections[0]+".\n", output, "the second correction still supersedes the original")

	output, code = runCommand(t, "forget", corrections[1])
	require.Equal(t, 0, code, output)
	require.Equal(t, "Forgot note "+corrections[1]+".\nNote "+original.ID+", which it superseded, is live again.\n", output)

	output, code = runCommand(t, "forget", "--restore", corrections[0])
	require.Equal(t, 0, code, output)
	require.Equal(t, "Restored note "+corrections[0]+".\nNote "+original.ID+", which it supersedes, is superseded again.\n", output)

	output, code = runCommand(t, "forget", "--restore", corrections[1])
	require.Equal(t, 0, code, output)
	require.Equal(t, "Restored note "+corrections[1]+".\n", output, "the original was superseded already")
}

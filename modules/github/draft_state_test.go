package github

import (
	"testing"

	ghb "github.com/google/go-github/v89/github"
	"gotest.tools/assert"
)

func draftWidget(show bool) *Widget {
	return &Widget{
		settings: &Settings{
			showDraftStatus: show,
		},
	}
}

func prWithDraft(draft bool) *ghb.PullRequest {
	return &ghb.PullRequest{Draft: &draft}
}

func TestDraftString(t *testing.T) {
	tests := []struct {
		name     string
		show     bool
		draft    bool
		expected string
	}{
		{
			name:     "disabled renders nothing for a draft",
			show:     false,
			draft:    true,
			expected: "",
		},
		{
			name:     "disabled renders nothing for a ready pull request",
			show:     false,
			draft:    false,
			expected: "",
		},
		{
			name:     "draft is labelled",
			show:     true,
			draft:    true,
			expected: "DRAFT ",
		},
		{
			name:     "ready pull request renders nothing",
			show:     true,
			draft:    false,
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := draftWidget(tt.show).draftString(prWithDraft(tt.draft))
			assert.Equal(t, tt.expected, got)
		})
	}
}

// A pull request fetched without the draft field must not be treated as a
// draft, since GetDraft() is the only thing standing between a nil pointer and
// a panic here.
func TestDraftStringHandlesMissingDraftField(t *testing.T) {
	got := draftWidget(true).draftString(&ghb.PullRequest{})
	assert.Equal(t, "", got)
}

package drive

import (
	"strings"
	"testing"
)

var folderQueryCases = []struct {
	name   string
	input  string
	expect string
}{
	{
		name:   "plain name",
		input:  "My Notes",
		expect: "name='My Notes'",
	},
	{
		name:   "single quote in name",
		input:  "Alice's Notes",
		expect: `name='Alice\'s Notes'`,
	},
	{
		name:   "multiple single quotes",
		input:  "it's a test's folder",
		expect: `name='it\'s a test\'s folder'`,
	},
	{
		name:   "no special characters",
		input:  "ObsidianNotes",
		expect: "name='ObsidianNotes'",
	},
	{
		name:   "always includes mime and trashed filter",
		input:  "anything",
		expect: "mimeType='application/vnd.google-apps.folder'",
	},
	{
		name:   "trashed filter present",
		input:  "anything",
		expect: "trashed=false",
	},
}

func TestFolderQuery(t *testing.T) {
	for _, tc := range folderQueryCases {
		t.Run(tc.name, func(t *testing.T) {
			got := folderQuery(tc.input)
			if !strings.Contains(got, tc.expect) {
				t.Errorf("folderQuery(%q)\n  got:  %s\n  want to contain: %s", tc.input, got, tc.expect)
			}
		})
	}
}

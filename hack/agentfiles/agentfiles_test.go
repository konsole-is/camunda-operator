// Package agentfiles tests the files that coding agents read: AGENTS.md and
// the skills under .agents/skills.
package agentfiles

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// maxBytes is where Antigravity cuts off a rule file or the body of a skill.
// It reports no error, so the agent works without the rules at the end.
const maxBytes = 24_000

const root = "../.."

func TestAGENTSFitsInEveryAgent(t *testing.T) {
	content, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	require.NoError(t, err)

	assert.LessOrEqual(t, len(content), maxBytes, "move detail from AGENTS.md into a skill")
}

func TestEachSkillLoadsInEveryAgent(t *testing.T) {
	skills := skillDirs(t, ".agents/skills")
	require.NotEmpty(t, skills)

	frontmatter := regexp.MustCompile(`\A---\nname: (\S+)\ndescription: \S.*\n---\n`)

	for _, skill := range skills {
		t.Run(skill, func(t *testing.T) {
			content, err := os.ReadFile(filepath.Join(root, ".agents/skills", skill, "SKILL.md"))
			require.NoError(t, err)

			match := frontmatter.FindSubmatch(content)
			require.NotNil(t, match, "SKILL.md must start with a name and a description")

			assert.Equal(t, skill, string(match[1]), "the name must be the name of the folder")
			assert.LessOrEqual(t, len(content), maxBytes, "move detail into the references folder of the skill")
		})
	}
}

func TestClaudeCodeReadsTheSameSkills(t *testing.T) {
	assert.Equal(t, skillDirs(t, ".agents/skills"), skillDirs(t, ".claude/skills"))
}

func skillDirs(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(filepath.Join(root, dir))
	require.NoError(t, err)

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}

	return names
}

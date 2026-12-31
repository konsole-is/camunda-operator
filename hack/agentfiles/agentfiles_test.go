// Package agentfiles tests the files that coding agents read: AGENTS.md and
// the skills under .agents/skills.
package agentfiles

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/yaml"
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
	skills, err := os.ReadDir(filepath.Join(root, ".agents/skills"))
	require.NoError(t, err)
	require.NotEmpty(t, skills)

	for _, skill := range skills {
		if !skill.IsDir() {
			continue
		}

		t.Run(skill.Name(), func(t *testing.T) {
			content, err := os.ReadFile(filepath.Join(root, ".agents/skills", skill.Name(), "SKILL.md"))
			require.NoError(t, err)

			text := strings.ReplaceAll(string(content), "\r\n", "\n")
			rest, opened := strings.CutPrefix(text, "---\n")
			block, _, closed := strings.Cut(rest, "\n---\n")
			require.True(t, opened && closed, "SKILL.md must start with a frontmatter block")

			var frontmatter struct {
				Name        string `json:"name"`
				Description string `json:"description"`
			}
			require.NoError(t, yaml.Unmarshal([]byte(block), &frontmatter))

			assert.Equal(t, skill.Name(), frontmatter.Name, "the name must be the name of the folder")
			assert.NotEmpty(t, frontmatter.Description)
			assert.LessOrEqual(t, len(content), maxBytes, "move detail into the references folder of the skill")
		})
	}
}

func TestClaudeCodeReadsTheSameSkills(t *testing.T) {
	want, err := filepath.EvalSymlinks(filepath.Join(root, ".agents/skills"))
	require.NoError(t, err)

	got, err := filepath.EvalSymlinks(filepath.Join(root, ".claude/skills"))
	require.NoError(t, err)

	assert.Equal(t, want, got, ".claude/skills must be a symlink to .agents/skills")
}

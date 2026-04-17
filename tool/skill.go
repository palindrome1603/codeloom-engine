package tool

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const skillDescription = `Load and apply skill documentation to enhance AI capabilities.

Skills are specialized knowledge modules stored in SKILL.md files that provide:
- Domain-specific instructions
- Best practices
- Code patterns
- Workflow guidelines

Parameters:
- skill: Name of the skill to load (e.g., "react", "backend", "testing")
- path: Optional custom path to SKILL.md file

Returns the skill documentation for context injection.`

type SkillTool struct {
	BaseTool
	skillsDir string
}

type Skill struct {
	Name        string
	Description string
	Content     string
	Version     string
}

func NewSkillTool(skillsDir string) Tool {
	if skillsDir == "" {
		skillsDir = "./skills"
	}
	
	return &SkillTool{
		BaseTool: BaseTool{
			id:          "skill",
			description: skillDescription,
			parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"skill": map[string]any{
						"type":        "string",
						"description": "Skill name to load",
					},
					"path": map[string]any{
						"type":        "string",
						"description": "Custom path to SKILL.md",
					},
				},
				"required": []string{"skill"},
			},
		},
		skillsDir: skillsDir,
	}
}

func (t *SkillTool) Execute(ctx context.Context, args map[string]any, toolCtx *Context) (*Result, error) {
	skillName := args["skill"].(string)
	customPath := ""
	if path, ok := args["path"].(string); ok {
		customPath = path
	}

	skill, err := t.loadSkill(skillName, customPath)
	if err != nil {
		return nil, err
	}

	output := fmt.Sprintf("Loaded skill: %s\n\n", skill.Name)
	output += fmt.Sprintf("Description: %s\n\n", skill.Description)
	output += fmt.Sprintf("--- SKILL CONTENT ---\n%s\n", skill.Content)

	return &Result{
		Title:  "Skill loaded",
		Output: output,
		Metadata: map[string]any{
			"skill": skill,
		},
	}, nil
}

func (t *SkillTool) loadSkill(skillName, customPath string) (*Skill, error) {
	var skillPath string
	
	if customPath != "" {
		skillPath = customPath
	} else {
		skillPath = filepath.Join(t.skillsDir, skillName, "SKILL.md")
	}

	content, err := os.ReadFile(skillPath)
	if err != nil {
		// Try without subdirectory
		skillPath = filepath.Join(t.skillsDir, skillName+".md")
		content, err = os.ReadFile(skillPath)
		if err != nil {
			return nil, fmt.Errorf("skill not found: %s", skillName)
		}
	}

	skill := &Skill{
		Name:    skillName,
		Content: string(content),
	}

	// Parse metadata from content
	lines := strings.Split(skill.Content, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "# ") {
			skill.Description = strings.TrimPrefix(line, "# ")
		}
		if strings.HasPrefix(line, "Version:") {
			skill.Version = strings.TrimSpace(strings.TrimPrefix(line, "Version:"))
		}
		if i > 10 {
			break // Only check first few lines
		}
	}

	return skill, nil
}

func (t *SkillTool) ListSkills() ([]string, error) {
	entries, err := os.ReadDir(t.skillsDir)
	if err != nil {
		return nil, err
	}

	var skills []string
	for _, entry := range entries {
		if entry.IsDir() {
			skillPath := filepath.Join(t.skillsDir, entry.Name(), "SKILL.md")
			if _, err := os.Stat(skillPath); err == nil {
				skills = append(skills, entry.Name())
			}
		} else if strings.HasSuffix(entry.Name(), ".md") {
			skillName := strings.TrimSuffix(entry.Name(), ".md")
			skills = append(skills, skillName)
		}
	}

	return skills, nil
}

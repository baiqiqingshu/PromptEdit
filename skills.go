package main

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type Skill struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Path        string `json:"path"`
	Source      string `json:"source"`
}

// ListSkills only inspects immediate skill directories. Treat .system as
// another collection, never as a reason to recursively follow junctions.
func (a *App) ListSkills() []Skill {
	skills := []Skill{}
	var files []os.FileInfo
	collections := make(map[string]bool)
	visited := make(map[string]bool)
	remaining := 8192
	scan := func(dir, source string) {
		if remaining == 0 || len(skills) >= 1024 {
			return
		}
		path, key := skillDirectory(dir)
		if key == "" || collections[key] {
			return
		}
		f, err := os.Open(path)
		if err != nil {
			return
		}
		collections[key] = true
		entries, _ := f.ReadDir(min(remaining, 2048))
		f.Close()
		remaining -= len(entries)
		for _, entry := range entries {
			if len(skills) >= 1024 {
				break
			}
			// Junctions need not report IsDir until their target is resolved.
			if strings.HasPrefix(entry.Name(), ".") || entry.Type().IsRegular() {
				continue
			}
			child, id := skillDirectory(filepath.Join(path, entry.Name()))
			if id == "" || visited[id] {
				continue
			}
			visited[id] = true
			skill, info := readSkill(child, source)
			// Different junction paths may still refer to the same SKILL.md.
			// Keep the first successful source in discovery order.
			if info == nil || slices.ContainsFunc(files, func(prev os.FileInfo) bool {
				return os.SameFile(prev, info)
			}) {
				continue
			}
			files = append(files, info)
			skills = append(skills, skill)
		}
	}
	codex := func(home string) {
		if filepath.IsAbs(home) {
			scan(filepath.Join(home, "skills"), "Codex")
			scan(filepath.Join(home, "skills", ".system"), "Codex System")
		}
	}
	genmate := func(home string) {
		if filepath.IsAbs(home) {
			root := filepath.Join(home, "skills")
			scan(root, "GenMate")
			scan(filepath.Join(root, ".system"), "GenMate System")
		}
	}
	common := func(base string) {
		if filepath.IsAbs(base) {
			scan(filepath.Join(base, ".agents", "skills"), "Agents")
			codex(filepath.Join(base, ".codex"))
			scan(filepath.Join(base, ".claude", "skills"), "Claude")
			genmate(filepath.Join(base, ".genmate"))
		}
	}
	home, _ := os.UserHomeDir()
	common(home)
	codex(os.Getenv("CODEX_HOME"))
	genmate(os.Getenv("GENMATE_HOME"))
	if runtime.GOOS == "windows" {
		if roaming := os.Getenv("APPDATA"); filepath.IsAbs(roaming) {
			genmate(filepath.Join(roaming, "genmate"))
		}
		data := os.Getenv("ProgramData")
		if !filepath.IsAbs(data) {
			data = `C:\ProgramData`
		}
		common(data)
		scan(filepath.Join(data, "agents", "skills"), "Agents")
		codex(filepath.Join(data, "Codex"))
		codex(filepath.Join(data, "OpenAI", "Codex"))
		scan(filepath.Join(data, "Claude", "skills"), "Claude")
		scan(filepath.Join(data, "ClaudeCode", "skills"), "Claude")
		genmate(filepath.Join(data, "GenMate"))
		if programs := os.Getenv("ProgramFiles"); filepath.IsAbs(programs) {
			scan(filepath.Join(programs, "ClaudeCode", "skills"), "Claude")
		}
	} else {
		scan("/etc/agents/skills", "Agents")
		codex("/etc/codex")
		scan("/etc/claude-code/skills", "Claude")
	}
	sort.Slice(skills, func(i, j int) bool {
		if skills[i].Name == skills[j].Name {
			return skills[i].Path < skills[j].Path
		}
		return skills[i].Name < skills[j].Name
	})
	return skills
}

func skillDirectory(dir string) (string, string) {
	if !localSkillPath(dir) {
		return "", ""
	}
	path, err := filepath.EvalSymlinks(dir)
	if err != nil || !localSkillPath(path) || filepath.Dir(path) == path {
		return "", ""
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return "", ""
	}
	key := path
	if runtime.GOOS == "windows" {
		key = strings.ToLower(path)
	}
	return path, key
}

func localSkillPath(path string) bool {
	return filepath.IsAbs(path) && (runtime.GOOS != "windows" || len(filepath.VolumeName(path)) == 2)
}

func readSkill(dir, source string) (Skill, os.FileInfo) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Skill{}, nil
	}
	defer root.Close()
	const file = "SKILL.md"
	info, err := root.Lstat(file)
	if err != nil || !info.Mode().IsRegular() {
		return Skill{}, nil
	}
	f, err := root.Open(file)
	if err != nil {
		return Skill{}, nil
	}
	defer f.Close()
	// Cache the identity from the open handle, not a path-based Windows lookup.
	info, err = f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return Skill{}, nil
	}
	data, err := io.ReadAll(io.LimitReader(f, 32<<10))
	if err != nil {
		return Skill{}, nil
	}
	name, description := skillMetadata(string(data))
	if name == "" {
		name = filepath.Base(dir)
	}
	return Skill{name, description, filepath.Join(dir, file), source}, info
}

// Only read the two top-level front matter scalars, not arbitrary YAML.
func skillMetadata(text string) (name, description string) {
	text = strings.TrimSpace(strings.TrimPrefix(text, "\ufeff"))
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if strings.TrimSpace(lines[0]) == "---" {
		for i := 1; i < len(lines); i++ {
			line := lines[i]
			if strings.TrimSpace(line) == "---" {
				lines = lines[i+1:]
				break
			}
			key, value, ok := strings.Cut(line, ":")
			if !ok || (key != "name" && key != "description") {
				continue
			}
			value = strings.TrimSpace(value)
			block := strings.HasPrefix(value, "|") || strings.HasPrefix(value, ">")
			if block {
				value = ""
			}
			start := i + 1
			for i+1 < len(lines) {
				next := lines[i+1]
				if next != "" && strings.TrimLeft(next, " \t") == next {
					break
				}
				i++
			}
			if i >= start {
				value = strings.TrimSpace(value + " " + strings.Join(lines[start:i+1], " "))
			}
			if !block && len(value) >= 2 {
				if unquoted, err := strconv.Unquote(value); err == nil {
					value = unquoted
				} else if value[0] == '\'' && value[len(value)-1] == '\'' {
					value = strings.ReplaceAll(value[1:len(value)-1], "''", "'")
				}
			}
			if key == "name" {
				name = value
			} else {
				description = value
			}
		}
	}
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") && name == "" {
			name = strings.TrimSpace(line[2:])
		} else if description == "" && line != "" && !strings.HasPrefix(line, "#") {
			description = line
		}
		if name != "" && description != "" {
			break
		}
	}
	return skillSummary(name, 128), skillSummary(description, 1024)
}

func skillSummary(value string, limit int) string {
	runes := []rune(strings.Join(strings.Fields(value), " "))
	return string(runes[:min(len(runes), limit)])
}

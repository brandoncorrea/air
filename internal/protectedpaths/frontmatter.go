package protectedpaths

import (
	"errors"
	"io"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v3"
)

// The --- that opens and closes a frontmatter, and the key its hooks are under.
const (
	frontmatterDelimiter = "---"
	hooksKey             = "hooks"
)

// maxFrontmatterBytes is the most YAML the check parses of a frontmatter.
const maxFrontmatterBytes = 64 << 10

// reasonToRefuseHooksChange refuses any change to a skill's or command's file that has
// hooks where the branch left master or at its head, and to one whose hooks the check
// can't read at either end. Claude Code drops a file's hooks when its own parser rejects
// the frontmatter, or when the file is too large, so any change to the file can change
// them (O1, O2).
func reasonToRefuseHooksChange(versions Versions) (Reason, bool) {
	hadHooks, isBeforeRead := hasHooks(versions.Before)
	hasHooksNow, isAfterRead := hasHooks(versions.After)
	switch {
	case !isBeforeRead || !isAfterRead:
		return UnreadableSkill, true
	case hadHooks || hasHooksNow:
		return SkillHooks, true
	}
	return "", false
}

// hasHooks reports whether a file's frontmatter has a key YAML decodes to one this Mac
// would fold to "hooks", and whether the check can read it. A version that holds no file
// has none.
func hasHooks(version Version) (hasHooks, isRead bool) {
	if !version.IsRegularFile {
		return false, true
	}
	frontmatter, isRead := frontmatterOf(version.Text)
	if !isRead || len(frontmatter) > maxFrontmatterBytes {
		return false, false
	}
	// The decoder refuses a key written twice, and aliases past a bound.
	decoder := yaml.NewDecoder(strings.NewReader(frontmatter))
	var document any
	if err := decoder.Decode(&document); err != nil && !errors.Is(err, io.EOF) {
		return false, false
	}
	// A reader that takes the first document alone would miss what follows.
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return false, false
	}
	return hasHooksKey(document), true
}

// frontmatterOf returns the YAML between a file's opening --- and its closing one, and
// whether the check can tell where that lies. Claude Code reads a frontmatter more than
// one way: some readers take an opening --- after a byte order mark or blank lines, and
// one ends the frontmatter at the first --- anywhere. So this takes the widest opening,
// and reads no frontmatter that holds another ---.
func frontmatterOf(text string) (string, bool) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	opening, rest, _ := strings.Cut(strings.TrimLeftFunc(text, isSpace), "\n")
	if strings.TrimRightFunc(opening, isSpace) != frontmatterDelimiter {
		return "", true
	}
	length := 0
	for line := range strings.Lines(rest) {
		if strings.TrimRight(line, " \t\n") == frontmatterDelimiter {
			frontmatter := rest[:length]
			return frontmatter, !strings.Contains(frontmatter, frontmatterDelimiter)
		}
		length += len(line)
	}
	return "", false
}

// isSpace reports whether a character is white space to Go, or a byte order mark: all of
// JavaScript's \s, and U+0085 besides.
func isSpace(r rune) bool {
	return unicode.IsSpace(r) || r == '\uFEFF'
}

// hasHooksKey reports whether a YAML document has a top-level key that folds to "hooks".
func hasHooksKey(document any) bool {
	switch mapping := document.(type) {
	case map[string]any:
		return hasKeyFoldingToHooks(mapping)
	case map[any]any:
		return hasKeyFoldingToHooks(mapping)
	}
	return false
}

func hasKeyFoldingToHooks[K comparable](mapping map[K]any) bool {
	for key := range mapping {
		if name, isString := any(key).(string); isString && fold(name) == hooksKey {
			return true
		}
	}
	return false
}

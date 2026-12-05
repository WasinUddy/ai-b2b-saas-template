package scaffold

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

var namePattern = regexp.MustCompile(`^[a-z][a-z0-9]*(?:[-_][a-z0-9]+)*$`)

type Names struct {
	Raw            string
	SingularSnake  string
	PluralSnake    string
	SingularKebab  string
	PluralKebab    string
	PascalSingular string
	PascalPlural   string
	CamelSingular  string
	CamelPlural    string
	ParamID        string
}

func ParseNames(singular, plural string) (Names, error) {
	raw := strings.TrimSpace(strings.ToLower(singular))
	if raw == "" {
		return Names{}, fmt.Errorf("name is required")
	}
	if !namePattern.MatchString(raw) {
		return Names{}, fmt.Errorf("name %q must be lowercase kebab, snake, or a single identifier", singular)
	}

	words := splitNameWords(raw)
	if len(words) == 0 {
		return Names{}, fmt.Errorf("name %q is invalid", singular)
	}

	pluralWords := append([]string(nil), words...)
	if strings.TrimSpace(plural) != "" {
		pluralWords = splitNameWords(strings.TrimSpace(strings.ToLower(plural)))
		if len(pluralWords) == 0 {
			return Names{}, fmt.Errorf("plural %q is invalid", plural)
		}
	} else {
		pluralWords[len(pluralWords)-1] = pluralizeWord(pluralWords[len(pluralWords)-1])
	}

	pascalSingular := toPascal(words)
	pascalPlural := toPascal(pluralWords)

	return Names{
		Raw:            raw,
		SingularSnake:  strings.Join(words, "_"),
		PluralSnake:    strings.Join(pluralWords, "_"),
		SingularKebab:  strings.Join(words, "-"),
		PluralKebab:    strings.Join(pluralWords, "-"),
		PascalSingular: pascalSingular,
		PascalPlural:   pascalPlural,
		CamelSingular:  exportCamel(pascalSingular),
		CamelPlural:    exportCamel(pascalPlural),
		ParamID:        exportCamel(pascalSingular) + "Id",
	}, nil
}

func splitNameWords(raw string) []string {
	normalized := strings.NewReplacer("-", " ", "_", " ").Replace(raw)
	chunks := strings.Fields(normalized)
	if len(chunks) == 0 {
		return nil
	}
	return chunks
}

func pluralizeWord(word string) string {
	if word == "" {
		return word
	}
	if strings.HasSuffix(word, "y") && len(word) > 1 {
		before := word[len(word)-2]
		if !strings.ContainsRune("aeiou", rune(before)) {
			return word[:len(word)-1] + "ies"
		}
	}
	for _, suf := range []string{"ch", "sh", "x", "z", "s"} {
		if strings.HasSuffix(word, suf) {
			return word + "es"
		}
	}
	return word + "s"
}

func toPascal(words []string) string {
	var b strings.Builder
	for _, word := range words {
		if word == "api" {
			b.WriteString("API")
			continue
		}
		if word == "id" {
			b.WriteString("ID")
			continue
		}
		b.WriteString(strings.ToUpper(word[:1]))
		if len(word) > 1 {
			b.WriteString(word[1:])
		}
	}
	return b.String()
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	runes := []rune(s)
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}

func exportCamel(pascal string) string {
	if pascal == "" {
		return pascal
	}
	if len(pascal) >= 3 && pascal[:3] == "API" {
		rest := pascal[3:]
		if rest == "" {
			return "api"
		}
		return "api" + rest
	}
	return lowerFirst(pascal)
}

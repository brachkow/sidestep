package sidestep

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

var adjectives = []string{
	"brave", "calm", "clever", "crisp", "daring", "eager", "fancy", "fleet", "gentle", "glad",
	"grand", "happy", "hardy", "humble", "jolly", "keen", "kind", "lively", "loyal", "lucky",
	"merry", "mild", "neat", "nimble", "noble", "plucky", "proud", "quick", "quiet", "rapid",
	"ready", "sharp", "shiny", "sleek", "smart", "snappy", "solid", "spry", "stout", "sunny",
	"swift", "tidy", "tough", "vivid", "warm", "wise", "witty", "zesty",
}

var nouns = []string{
	"badger", "beaver", "bison", "crane", "deer", "dolphin", "falcon", "ferret", "finch", "fox",
	"gecko", "hare", "hawk", "heron", "ibex", "jay", "koala", "lemur", "lynx", "marmot",
	"marten", "mole", "moose", "newt", "otter", "owl", "panda", "pelican", "pika", "pony",
	"puffin", "quail", "rabbit", "raven", "robin", "salmon", "seal", "shrew", "sparrow", "stoat",
	"swan", "tapir", "tern", "toad", "trout", "vole", "wren", "yak",
}

func randomItem(items []string) string { return items[rand.IntN(len(items))] }

func joinParts(parts ...string) string {
	var kept []string
	for _, part := range parts {
		if part != "" {
			kept = append(kept, part)
		}
	}
	return strings.Join(kept, "-")
}

// The prefix is the project dir the instance lives in, so the full name is a path under the home.
func withPrefix(prefix, shortName string) string {
	if prefix == "" {
		return shortName
	}
	return prefix + "/" + shortName
}

// GeneratedName is a full instance name and the short name inside its project dir.
type GeneratedName struct {
	Name      string
	ShortName string
}

// GenerateName picks a name not in existing. A base is used as is when free; random
// adjective-noun words are added only to break a tie.
func GenerateName(existing map[string]bool, prefix, base string) GeneratedName {
	if base != "" {
		if name := withPrefix(prefix, base); !existing[name] {
			return GeneratedName{Name: name, ShortName: base}
		}
	}
	for range 100 {
		shortName := joinParts(base, randomItem(adjectives)+"-"+randomItem(nouns))
		if name := withPrefix(prefix, shortName); !existing[name] {
			return GeneratedName{Name: name, ShortName: shortName}
		}
	}
	for suffix := 2; ; suffix++ {
		shortName := joinParts(base, fmt.Sprintf("%s-%s-%d", randomItem(adjectives), randomItem(nouns), suffix))
		if name := withPrefix(prefix, shortName); !existing[name] {
			return GeneratedName{Name: name, ShortName: shortName}
		}
	}
}

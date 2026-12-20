package sidestep

import (
	"regexp"
	"strings"
	"testing"
)

var twoWords = regexp.MustCompile(`^[a-z]+-[a-z]+$`)

func TestGenerateNameProducesTwoHyphenJoinedLowercaseWords(t *testing.T) {
	generated := GenerateName(map[string]bool{}, "", "")

	if !twoWords.MatchString(generated.Name) {
		t.Errorf("name %q is not two words", generated.Name)
	}
}

func TestGenerateNameNeverReturnsAnExistingName(t *testing.T) {
	existing := map[string]bool{}
	for _, adjective := range adjectives {
		for _, noun := range nouns {
			existing[adjective+"-"+noun] = true
		}
	}

	generated := GenerateName(existing, "", "")

	if existing[generated.Name] {
		t.Errorf("name %q already exists", generated.Name)
	}
}

func TestGenerateNameNestsTheNameUnderThePrefix(t *testing.T) {
	generated := GenerateName(map[string]bool{}, "myapp", "")

	if !strings.HasPrefix(generated.Name, "myapp/") {
		t.Errorf("name %q lacks the prefix", generated.Name)
	}
	if generated.Name != "myapp/"+generated.ShortName {
		t.Errorf("short name %q is not the name without prefix %q", generated.ShortName, generated.Name)
	}
}

func TestGenerateNameEqualsTheShortNameWithoutPrefix(t *testing.T) {
	generated := GenerateName(map[string]bool{}, "", "")

	if generated.Name != generated.ShortName {
		t.Errorf("name %q differs from short name %q", generated.Name, generated.ShortName)
	}
}

func TestGenerateNameUsesTheBaseAloneWhenFree(t *testing.T) {
	generated := GenerateName(map[string]bool{}, "myapp", "fix-login")

	if generated.Name != "myapp/fix-login" || generated.ShortName != "fix-login" {
		t.Errorf("got %+v", generated)
	}
}

func TestGenerateNameAppendsRandomWordsWhenTheBaseIsTaken(t *testing.T) {
	generated := GenerateName(map[string]bool{"myapp/fix-login": true}, "myapp", "fix-login")

	if !regexp.MustCompile(`^fix-login-[a-z]+-[a-z]+$`).MatchString(generated.ShortName) {
		t.Errorf("short name %q lacks random words", generated.ShortName)
	}
}

func TestGenerateNameUsesABaseWithoutPrefix(t *testing.T) {
	generated := GenerateName(map[string]bool{}, "", "fix-login")

	if generated.Name != "fix-login" {
		t.Errorf("got %q", generated.Name)
	}
}

func TestGenerateNameAvoidsCollisionsOnTheFullPrefixedName(t *testing.T) {
	existing := map[string]bool{"myapp/fix-login": true}
	for range 50 {
		generated := GenerateName(existing, "myapp", "fix-login")
		if existing[generated.Name] {
			t.Fatalf("collision on %q", generated.Name)
		}
		existing[generated.Name] = true
	}
}

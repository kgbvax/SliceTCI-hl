package config

import (
	"path/filepath"
	"testing"
)

func TestProfile(t *testing.T) {
	defer SetProfile("")
	for _, args := range [][]string{{"-profile=Radio2"}, {"--profile=Radio2"}, {"-profile", "Radio2"}, {"-wait-pid", "5", "-profile=Radio2"}} {
		if got := ProfileFromArgs(args); got != "Radio2" {
			t.Errorf("%v: got %q", args, got)
		}
	}
	if got := ProfileFromArgs([]string{"-wait-pid", "5"}); got != "" {
		t.Errorf("no profile: got %q", got)
	}
	SetProfile("")
	if Dir() != BaseDir() || DefaultChannel(0).Port != 50001 {
		t.Fatal("the normal copy changed")
	}
	SetProfile(`..\Radio 2`)
	if Profile() != "Radio2" {
		t.Fatalf("sanitised to %q", Profile())
	}
	if want := filepath.Join(BaseDir(), "profiles", "Radio2"); Dir() != want {
		t.Fatalf("Dir %q, want %q", Dir(), want)
	}
	if p := DefaultChannel(1).Port; p != 50012 {
		t.Fatalf("port %d", p)
	}
}

package service

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVpnTproxyRulesUseExactPolicyMark(t *testing.T) {
	var rules strings.Builder
	writeVpnTproxyRules(&rules, []string{"10.0.4.0/24", "10.7.5.0/24", "10.8.6.0/24"}, 12342)
	for _, source := range []string{"10.0.4.0/24", "10.7.5.0/24", "10.8.6.0/24"} {
		for _, protocol := range []string{"tcp", "udp"} {
			want := fmt.Sprintf("ip saddr %s meta mark != 0xff ip protocol %s tproxy to :12342 meta mark set 0x1 accept\n", source, protocol)
			if !strings.Contains(rules.String(), want) {
				t.Errorf("missing rule %q in %s", want, rules.String())
			}
		}
	}
}

func TestVpnNftConfigKeepsLastAcceptedRules(t *testing.T) {
	path := filepath.Join(t.TempDir(), "vpn.nft")
	const previous = "previous rules"
	const next = "new rules"
	if err := os.WriteFile(path, []byte(previous), 0644); err != nil {
		t.Fatal(err)
	}
	read := func(path string) string {
		t.Helper()
		value, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(value)
	}
	rejected := errors.New("kernel rejected rules")
	load := func(result error) func(string, ...string) error {
		return func(name string, args ...string) error {
			if name != "nft" || len(args) != 2 || args[0] != "-f" || args[1] == path {
				t.Fatalf("unexpected command %s %v", name, args)
			}
			if read(args[1]) != next || read(path) != previous {
				t.Fatal("candidate is incomplete or already replaced the last accepted config")
			}
			return result
		}
	}
	if err := applyVpnNftConfig(path, next, load(rejected)); !errors.Is(err, rejected) || read(path) != previous {
		t.Fatalf("rejected update did not preserve the previous rules: %v", err)
	}
	if err := applyVpnNftConfig(path, next, load(nil)); err != nil || read(path) != next {
		t.Fatalf("successful update did not commit the accepted rules: %v", err)
	}
}

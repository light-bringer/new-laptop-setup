package cmd

import (
	"strings"
	"testing"

	ssopkg "github.com/light-bringer/new-laptop-setup/tools/awsx/internal/sso"
)

// TestRemoveExistingManagedBlocksDoesNotCascade is a regression test for a
// data-loss bug in `awsx sync --force`.
//
// Ansible writes its managed blocks with a *suffixed* terminator:
//
//	# END ANSIBLE MANAGED BLOCK - AWS Profile prod
//
// while awsx sync writes the *bare* form:
//
//	# END ANSIBLE MANAGED BLOCK
//
// removeExistingManagedBlocks only recognises the bare form as a terminator.
// Before the fix, `inBlock` was never reset when a new BEGIN marker was
// encountered, so once a block was selected for removal the function kept
// swallowing every following line - including entire unrelated profile blocks -
// until it happened to hit a bare terminator. Removing `nonprod-ro` therefore
// silently destroyed the `prod` and `nonprod-admin` profiles that followed it.
func TestRemoveExistingManagedBlocksDoesNotCascade(t *testing.T) {
	content := `# BEGIN ANSIBLE MANAGED BLOCK - AWS Profile nonprod-ro
[profile nonprod-ro]
sso_session = vercara-sso
sso_account_id = 515216334008
sso_role_name = ReadOnly
# END ANSIBLE MANAGED BLOCK - AWS Profile nonprod-ro
# BEGIN ANSIBLE MANAGED BLOCK - AWS Profile prod
[profile prod]
sso_session = vercara-sso
sso_account_id = 657536724158
sso_role_name = ReadOnly
# END ANSIBLE MANAGED BLOCK - AWS Profile prod

# BEGIN ANSIBLE MANAGED BLOCK - AWS Profile nonprod-admin
[profile nonprod-admin]
sso_session = vercara-sso
sso_account_id = 515216334008
sso_role_name = Administrator
# END ANSIBLE MANAGED BLOCK
`

	// Resolves to profile name "nonprod-ro", so only that block may be removed.
	pairs := []ssopkg.AccountRole{
		{
			AccountID:   "515216334008",
			AccountName: "AC Engineering - Common - NonProduction",
			RoleName:    "ReadOnlyAccess",
		},
	}
	if got := ssopkg.ProfileName(pairs[0].AccountName, pairs[0].RoleName); got != "nonprod-ro" {
		t.Fatalf("test setup: ProfileName = %q, want %q", got, "nonprod-ro")
	}

	got := removeExistingManagedBlocks(content, pairs)

	for _, survivor := range []string{"[profile prod]", "[profile nonprod-admin]"} {
		if !strings.Contains(got, survivor) {
			t.Errorf("unrelated profile %s was destroyed by removal; result:\n%s", survivor, got)
		}
	}
	if strings.Contains(got, "[profile nonprod-ro]") {
		t.Errorf("targeted profile [profile nonprod-ro] was not removed; result:\n%s", got)
	}
}

func TestRemoveExistingManagedBlocksSuffixedEnd(t *testing.T) {
	pairs := []ssopkg.AccountRole{{
		AccountID:   "515216334008",
		AccountName: "AC Engineering - Common - NonProduction",
		RoleName:    "ReadOnlyAccess",
	}}
	block := "# BEGIN ANSIBLE MANAGED BLOCK - AWS Profile nonprod-ro\n[profile nonprod-ro]\n# END ANSIBLE MANAGED BLOCK - AWS Profile nonprod-ro\n"

	tests := []struct {
		name    string
		content string
		want    string
	}{
		{"followed by unmanaged profile", block + "\n[profile handwritten]\nx = 1\n", "\n[profile handwritten]\nx = 1\n"},
		{"last block in file", "[profile keep]\n" + block, "[profile keep]\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := removeExistingManagedBlocks(tt.content, pairs); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

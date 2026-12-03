package sandbox

import "testing"

func TestReviewMarkerPreservesExistingRuntimeGrant(t *testing.T) {
	const workspace = `C:\workspace`
	const runtimeRoot = `C:\cache\zero\runtime\v1\explicit`
	setup := WindowsSandboxSetupConfig{
		SandboxHome: t.TempDir(), CommandCWD: workspace, WorkspaceRoots: []string{workspace},
		PermissionProfile: PermissionProfile{
			FileSystem: FileSystemPolicy{Kind: FileSystemRestricted, WriteRoots: []WritableRoot{{Root: workspace}, {Root: runtimeRoot}}},
			Network: NetworkPolicy{Mode: NetworkDeny},
		},
	}
	if _, err := WriteWindowsSandboxSetupMarker(setup); err != nil {
		t.Fatal(err)
	}
	command := setup
	command.PermissionProfile = permissionProfileWithRuntime(setup.PermissionProfile, SandboxRuntime{Root: runtimeRoot})
	if got := len(command.PermissionProfile.FileSystem.WriteRoots); got != 2 {
		t.Fatalf("fixture invalid: producer appended a root; got %d entries", got)
	}
	if err := ValidateWindowsSandboxSetupMarker(command); err != nil {
		t.Fatalf("pre-existing explicit grant was removed from the command marker: %v", err)
	}
	if got := len(setup.PermissionProfile.FileSystem.WriteRoots); got != 2 {
		t.Fatalf("setup profile mutated: %d roots", got)
	}
}

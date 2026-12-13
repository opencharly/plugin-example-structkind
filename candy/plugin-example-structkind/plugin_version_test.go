package examplestructkind

import (
	"context"
	"testing"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
)

// TestNewMetaServesTheInjectedVersion: NewMeta takes no version, and Describe serves the
// release identity the build injects into sdk.PluginVersion (D-PLUG-3).
func TestNewMetaServesTheInjectedVersion(t *testing.T) {
	old := sdk.PluginVersion
	defer func() { sdk.PluginVersion = old }()
	sdk.PluginVersion = "vTEST-injected"

	caps, err := NewMeta().Describe(context.Background(), &pb.Empty{})
	if err != nil {
		t.Fatal(err)
	}
	if got := caps.GetCalver(); got != "vTEST-injected" {
		t.Fatalf("Describe calver = %q, want the injected vTEST-injected", got)
	}
}

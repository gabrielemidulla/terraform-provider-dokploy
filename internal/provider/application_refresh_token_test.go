package provider

import (
	"testing"

	"github.com/ahmedali6/terraform-provider-dokploy/internal/client"
)

// The webhook token must reach state after create, update and read, since
// configurations build the deploy webhook URL from it.
func TestApplicationRefreshTokenInState(t *testing.T) {
	app := &client.Application{RefreshToken: "tok"}

	var plan ApplicationResourceModel
	updatePlanFromApplication(&plan, app)
	if got := plan.RefreshToken.ValueString(); got != "tok" {
		t.Errorf("after create/update: refresh_token = %q, want %q", got, "tok")
	}

	var state ApplicationResourceModel
	readApplicationIntoState(&state, app)
	if got := state.RefreshToken.ValueString(); got != "tok" {
		t.Errorf("after read: refresh_token = %q, want %q", got, "tok")
	}
}

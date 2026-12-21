package provider

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// importNumericID sets the id attribute from a numeric import ID. title names the error when the ID is not numeric.
func importNumericID(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse, title string) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(title, fmt.Sprintf("Expected a numeric ID, got %q.", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}

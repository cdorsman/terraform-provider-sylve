package provider_test

import (
	. "terraform-provider-sylve/internal/provider"
	"testing"

	"terraform-provider-sylve/internal/client"
)

func TestValidateTemplateSource(t *testing.T) {
	tests := []struct {
		name      string
		template  *client.VMTemplate
		sourceRID uint
		wantErr   bool
	}{
		{
			name:      "new template",
			sourceRID: 101,
		},
		{
			name:      "same source template can be reused",
			template:  &client.VMTemplate{Name: "base", SourceVMRID: 101},
			sourceRID: 101,
		},
		{
			name:      "different source is rejected",
			template:  &client.VMTemplate{Name: "base", SourceVMRID: 102},
			sourceRID: 101,
			wantErr:   true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateTemplateSource(test.template, "base", test.sourceRID)
			if (err != nil) != test.wantErr {
				t.Fatalf("validateTemplateSource() error = %v, wantErr %t", err, test.wantErr)
			}
		})
	}
}

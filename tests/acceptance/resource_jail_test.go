package acceptance

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"terraform-provider-sylve/internal/client"
)

const testAccJailCTID = 200

func TestAccJail_basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckJailDestroyed,
		Steps: []resource.TestStep{
			{
				Config: testAccJailConfig("tf-acc-jail"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("sylve_jail.test", "name", "tf-acc-jail"),
					resource.TestCheckResourceAttr("sylve_jail.test", "ctid", fmt.Sprint(testAccJailCTID)),
				),
			},
			{
				ResourceName:                         "sylve_jail.test",
				ImportState:                          true,
				ImportStateId:                        fmt.Sprint(testAccJailCTID),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "ctid",
				ImportStateVerifyIgnore: []string{
					// Sylve does not return the bootstrap or the start-on-create flag, so import cannot restore them.
					"bootstrap_name",
					"start_on_create",
				},
			},
			{
				Config: testAccJailConfig("tf-acc-jail-renamed"),
				Check:  resource.TestCheckResourceAttr("sylve_jail.test", "name", "tf-acc-jail-renamed"),
			},
		},
	})
}

func testAccJailConfig(name string) string {
	return fmt.Sprintf(`
resource "sylve_jail" "test" {
  ctid           = %d
  name           = %q
  pool           = "zroot"
  type           = "freebsd"
  bootstrap_name = "15-0-Minimal"
  switch_name    = "vm-nat-bridge"
}
`, testAccJailCTID, name)
}

func testAccCheckJailDestroyed(_ *terraform.State) error {
	c, err := testAccClient()
	if err != nil {
		return err
	}
	_, err = c.GetJail(testAccJailCTID)
	if err == nil {
		return fmt.Errorf("jail %d still exists after destroy", testAccJailCTID)
	}
	if client.IsNotFound(err) {
		return nil
	}
	return err
}

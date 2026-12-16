// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package eventnotification_test

import (
	"fmt"
	"testing"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccIBMEnDedicatedIpsDataSourceBasic(t *testing.T) {
	instanceID := fmt.Sprintf("tf_instance_id_%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMEnDedicatedIpsDatasourceConfig(instanceID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.ibm_en_dedicated_ips.en_dedicated_ips_ds", "id"),
					resource.TestCheckResourceAttr("data.ibm_en_dedicated_ips.en_dedicated_ips_ds", "instance_id", instanceID),
					resource.TestCheckResourceAttrSet("data.ibm_en_dedicated_ips.en_dedicated_ips_ds", "total_count"),
				),
			},
		},
	})
}

func testAccCheckIBMEnDedicatedIpsDatasourceConfig(instanceID string) string {
	return fmt.Sprintf(`
		data "ibm_en_dedicated_ips" "en_dedicated_ips_ds" {
			instance_id = "%s"
		}
	`, instanceID)
}

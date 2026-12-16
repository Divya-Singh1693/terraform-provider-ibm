// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package eventnotification_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/IBM/event-notifications-go-admin-sdk/eventnotificationsv1"
)

func TestAccIBMEnDedicatedIPBasic(t *testing.T) {
	var conf eventnotificationsv1.IPListItem
	instanceID := fmt.Sprintf("tf_instance_id_%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMEnDedicatedIPDestroy,
		Steps: []resource.TestStep{
			resource.TestStep{
				Config: testAccCheckIBMEnDedicatedIPConfigBasic(instanceID),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIBMEnDedicatedIPExists("ibm_en_dedicated_ip.en_dedicated_ip_instance", conf),
					resource.TestCheckResourceAttr("ibm_en_dedicated_ip.en_dedicated_ip_instance", "instance_id", instanceID),
					resource.TestCheckResourceAttrSet("ibm_en_dedicated_ip.en_dedicated_ip_instance", "ip"),
				),
			},
			resource.TestStep{
				ResourceName:      "ibm_en_dedicated_ip.en_dedicated_ip_instance",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCheckIBMEnDedicatedIPConfigBasic(instanceID string) string {
	return fmt.Sprintf(`
		resource "ibm_en_dedicated_ip" "en_dedicated_ip_instance" {
			instance_id = "%s"
		}
	`, instanceID)
}

func testAccCheckIBMEnDedicatedIPExists(n string, obj eventnotificationsv1.IPListItem) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		eventNotificationsClient, err := acc.TestAccProvider.Meta().(conns.ClientSession).EventNotificationsApiV1()
		if err != nil {
			return err
		}

		parts, err := flex.SepIdParts(rs.Primary.ID, "/")
		if err != nil {
			return err
		}

		listIpsOptions := &eventnotificationsv1.ListIpsOptions{}
		listIpsOptions.SetInstanceID(parts[0])

		ipList, _, err := eventNotificationsClient.ListIps(listIpsOptions)
		if err != nil {
			return err
		}

		if ipList != nil {
			for _, item := range ipList.Ips {
				if item.IP != nil && *item.IP == parts[1] {
					obj = item
					return nil
				}
			}
		}

		return fmt.Errorf("Dedicated IP not found: %s", rs.Primary.ID)
	}
}

func testAccCheckIBMEnDedicatedIPDestroy(s *terraform.State) error {
	return nil
}

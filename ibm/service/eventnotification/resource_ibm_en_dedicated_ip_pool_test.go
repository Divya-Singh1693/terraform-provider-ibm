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

func TestAccIBMEnDedicatedIPPoolBasic(t *testing.T) {
	var conf eventnotificationsv1.PoolResponse
	instanceID := fmt.Sprintf("tf_instance_id_%d", acctest.RandIntRange(10, 100))
	name := fmt.Sprintf("tf_name_%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMEnDedicatedIPPoolDestroy,
		Steps: []resource.TestStep{
			resource.TestStep{
				Config: testAccCheckIBMEnDedicatedIPPoolConfigBasic(instanceID, name),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIBMEnDedicatedIPPoolExists("ibm_en_dedicated_ip_pool.en_dedicated_ip_pool_instance", conf),
					resource.TestCheckResourceAttr("ibm_en_dedicated_ip_pool.en_dedicated_ip_pool_instance", "instance_id", instanceID),
					resource.TestCheckResourceAttr("ibm_en_dedicated_ip_pool.en_dedicated_ip_pool_instance", "name", name),
				),
			},
			resource.TestStep{
				ResourceName:      "ibm_en_dedicated_ip_pool.en_dedicated_ip_pool_instance",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCheckIBMEnDedicatedIPPoolConfigBasic(instanceID string, name string) string {
	return fmt.Sprintf(`
		resource "ibm_en_dedicated_ip_pool" "en_dedicated_ip_pool_instance" {
			instance_id = "%s"
			name = "%s"
		}
	`, instanceID, name)
}

func testAccCheckIBMEnDedicatedIPPoolExists(n string, obj eventnotificationsv1.PoolResponse) resource.TestCheckFunc {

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

		listPoolsOptions := &eventnotificationsv1.ListPoolsOptions{}
		listPoolsOptions.SetInstanceID(parts[0])

		poolList, _, err := eventNotificationsClient.ListPools(listPoolsOptions)
		if err != nil {
			return err
		}

		if poolList != nil {
			for _, pool := range poolList.Pools {
				if pool.ID != nil && *pool.ID == parts[1] {
					obj = pool
					return nil
				}
			}
		}

		return fmt.Errorf("Dedicated IP pool not found: %s", rs.Primary.ID)
	}
}

func testAccCheckIBMEnDedicatedIPPoolDestroy(s *terraform.State) error {
	eventNotificationsClient, err := acc.TestAccProvider.Meta().(conns.ClientSession).EventNotificationsApiV1()
	if err != nil {
		return err
	}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "ibm_en_dedicated_ip_pool" {
			continue
		}

		parts, err := flex.SepIdParts(rs.Primary.ID, "/")
		if err != nil {
			return err
		}

		listPoolsOptions := &eventnotificationsv1.ListPoolsOptions{}
		listPoolsOptions.SetInstanceID(parts[0])

		poolList, _, err := eventNotificationsClient.ListPools(listPoolsOptions)
		if err == nil && poolList != nil {
			for _, pool := range poolList.Pools {
				if pool.ID != nil && *pool.ID == parts[1] {
					return fmt.Errorf("en_dedicated_ip_pool still exists: %s", rs.Primary.ID)
				}
			}
		}
	}

	return nil
}

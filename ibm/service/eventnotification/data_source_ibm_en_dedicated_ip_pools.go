// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package eventnotification

import (
	"context"
	"fmt"
	"log"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/IBM/event-notifications-go-admin-sdk/eventnotificationsv1"
)

func DataSourceIBMEnDedicatedIPPools() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceIBMEnDedicatedIPPoolsRead,

		Schema: map[string]*schema.Schema{
			"instance_id": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Unique identifier for IBM Cloud Event Notifications instance.",
			},
			"total_count": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "Total number of IP pools.",
			},
			"pools": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "List of IP pools.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "IP pool ID.",
						},
						"name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Name of the IP pool.",
						},
						"description": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Description of the IP pool.",
						},
						"destinations": {
							Type:        schema.TypeList,
							Computed:    true,
							Description: "List of destinations associated with the IP pool.",
							Elem:        &schema.Schema{Type: schema.TypeString},
						},
						"ips": {
							Type:        schema.TypeList,
							Computed:    true,
							Description: "List of IPs in the IP pool.",
							Elem:        &schema.Schema{Type: schema.TypeString},
						},
						"tags": {
							Type:        schema.TypeList,
							Computed:    true,
							Description: "List of tags associated with the IP pool.",
							Elem:        &schema.Schema{Type: schema.TypeString},
						},
						"created_at": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Created time.",
						},
						"updated_at": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Last updated time.",
						},
					},
				},
			},
		},
	}
}

func dataSourceIBMEnDedicatedIPPoolsRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	enClient, err := meta.(conns.ClientSession).EventNotificationsApiV1()
	if err != nil {
		tfErr := flex.TerraformErrorf(err, err.Error(), "(Data) ibm_en_dedicated_ip_pools", "list")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	options := &eventnotificationsv1.ListPoolsOptions{}
	options.SetInstanceID(d.Get("instance_id").(string))

	result, _, err := enClient.ListPoolsWithContext(context, options)
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("ListPoolsWithContext failed: %s", err.Error()), "(Data) ibm_en_dedicated_ip_pools", "list")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	d.SetId(fmt.Sprintf("%s/pools", *options.InstanceID))

	if result != nil {
		if err = d.Set("total_count", flex.IntValue(result.TotalCount)); err != nil {
			tfErr := flex.TerraformErrorf(err, fmt.Sprintf("Error setting total_count: %s", err), "(Data) ibm_en_dedicated_ip_pools", "list")
			return tfErr.GetDiag()
		}

		if result.Pools != nil {
			if err = d.Set("pools", enFlattenPoolsList(result.Pools)); err != nil {
				tfErr := flex.TerraformErrorf(err, fmt.Sprintf("Error setting pools: %s", err), "(Data) ibm_en_dedicated_ip_pools", "list")
				return tfErr.GetDiag()
			}
		}
	}

	return nil
}

func enFlattenPoolsList(pools []eventnotificationsv1.PoolResponse) []map[string]interface{} {
	poolsList := make([]map[string]interface{}, 0)
	for _, pool := range pools {
		poolMap := make(map[string]interface{})
		if pool.ID != nil {
			poolMap["id"] = *pool.ID
		}
		if pool.Name != nil {
			poolMap["name"] = *pool.Name
		}
		if pool.Description != nil {
			poolMap["description"] = *pool.Description
		}
		if pool.Destinations != nil {
			poolMap["destinations"] = pool.Destinations
		}
		if pool.Ips != nil {
			poolMap["ips"] = pool.Ips
		}
		if pool.Tags != nil {
			poolMap["tags"] = pool.Tags
		}
		if pool.CreatedAt != nil {
			poolMap["created_at"] = flex.DateTimeToString(pool.CreatedAt)
		}
		if pool.UpdatedAt != nil {
			poolMap["updated_at"] = flex.DateTimeToString(pool.UpdatedAt)
		}
		poolsList = append(poolsList, poolMap)
	}
	return poolsList
}

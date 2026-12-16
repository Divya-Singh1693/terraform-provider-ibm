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

func DataSourceIBMEnDedicatedIps() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceIBMEnDedicatedIpsRead,

		Schema: map[string]*schema.Schema{
			"instance_id": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Unique identifier for IBM Cloud Event Notifications instance.",
			},
			"total_count": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "Total number of dedicated IPs.",
			},
			"ips": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "List of dedicated IPs.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"ip": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "IP address.",
						},
						"region": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Region of the IP.",
						},
						"pool_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "ID of the IP pool the IP belongs to.",
						},
						"pool_name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Name of the IP pool the IP belongs to.",
						},
						"destinations": {
							Type:        schema.TypeList,
							Computed:    true,
							Description: "List of destinations the IP is associated with.",
							Elem:        &schema.Schema{Type: schema.TypeString},
						},
						"created_at": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Created time.",
						},
					},
				},
			},
		},
	}
}

func dataSourceIBMEnDedicatedIpsRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	enClient, err := meta.(conns.ClientSession).EventNotificationsApiV1()
	if err != nil {
		tfErr := flex.TerraformErrorf(err, err.Error(), "(Data) ibm_en_dedicated_ips", "list")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	options := &eventnotificationsv1.ListIpsOptions{}
	options.SetInstanceID(d.Get("instance_id").(string))

	result, _, err := enClient.ListIpsWithContext(context, options)
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("ListIpsWithContext failed: %s", err.Error()), "(Data) ibm_en_dedicated_ips", "list")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	d.SetId(fmt.Sprintf("%s/ips", *options.InstanceID))

	if result != nil {
		if err = d.Set("total_count", flex.IntValue(result.TotalCount)); err != nil {
			tfErr := flex.TerraformErrorf(err, fmt.Sprintf("Error setting total_count: %s", err), "(Data) ibm_en_dedicated_ips", "list")
			return tfErr.GetDiag()
		}

		if result.Ips != nil {
			if err = d.Set("ips", enFlattenIPsList(result.Ips)); err != nil {
				tfErr := flex.TerraformErrorf(err, fmt.Sprintf("Error setting ips: %s", err), "(Data) ibm_en_dedicated_ips", "list")
				return tfErr.GetDiag()
			}
		}
	}

	return nil
}

func enFlattenIPsList(ips []eventnotificationsv1.IPListItem) []map[string]interface{} {
	ipsList := make([]map[string]interface{}, 0)
	for _, ipItem := range ips {
		ipMap := make(map[string]interface{})
		if ipItem.IP != nil {
			ipMap["ip"] = *ipItem.IP
		}
		if ipItem.Region != nil {
			ipMap["region"] = *ipItem.Region
		}
		if ipItem.PoolID != nil {
			ipMap["pool_id"] = *ipItem.PoolID
		}
		if ipItem.PoolName != nil {
			ipMap["pool_name"] = *ipItem.PoolName
		}
		if ipItem.Destinations != nil {
			ipMap["destinations"] = ipItem.Destinations
		}
		if ipItem.CreatedAt != nil {
			ipMap["created_at"] = flex.DateTimeToString(ipItem.CreatedAt)
		}
		ipsList = append(ipsList, ipMap)
	}
	return ipsList
}

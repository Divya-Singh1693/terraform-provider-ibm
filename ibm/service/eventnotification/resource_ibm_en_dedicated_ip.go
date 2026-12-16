// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package eventnotification

import (
	"context"
	"fmt"
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/validate"
	"github.com/IBM/event-notifications-go-admin-sdk/eventnotificationsv1"
	"github.com/IBM/go-sdk-core/v5/core"
)

func ResourceIBMEnDedicatedIP() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceIBMEnDedicatedIPCreate,
		ReadContext:   resourceIBMEnDedicatedIPRead,
		UpdateContext: resourceIBMEnDedicatedIPUpdate,
		DeleteContext: resourceIBMEnDedicatedIPDelete,
		Importer:      &schema.ResourceImporter{},

		Schema: map[string]*schema.Schema{
			"instance_id": &schema.Schema{
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validate.InvokeValidator("ibm_en_dedicated_ip", "instance_id"),
				Description:  "Unique identifier for IBM Cloud Event Notifications instance.",
			},
			"pool_id": &schema.Schema{
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validate.InvokeValidator("ibm_en_dedicated_ip", "pool_id"),
				Description:  "ID of the IP pool the IP belongs to.",
			},
			"ip": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Dedicated IP address.",
			},
			"region": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Region of the IP.",
			},
			"pool_name": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Name of the IP pool the IP belongs to.",
			},
			"destinations": &schema.Schema{
				Type:        schema.TypeList,
				Computed:    true,
				Description: "List of destinations the IP is associated with.",
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
			"created_at": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Created time.",
			},
			"updated_at": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Last updated time.",
			},
		},
	}
}

func ResourceIBMEnDedicatedIPValidator() *validate.ResourceValidator {
	validateSchema := make([]validate.ValidateSchema, 0)
	validateSchema = append(validateSchema,
		validate.ValidateSchema{
			Identifier:                 "instance_id",
			ValidateFunctionIdentifier: validate.ValidateRegexpLen,
			Type:                       validate.TypeString,
			Required:                   true,
			Regexp:                     `[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]`,
			MinValueLength:             10,
			MaxValueLength:             256,
		},
		validate.ValidateSchema{
			Identifier:                 "pool_id",
			ValidateFunctionIdentifier: validate.ValidateRegexpLen,
			Type:                       validate.TypeString,
			Optional:                   true,
			Regexp:                     `[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]`,
			MinValueLength:             10,
			MaxValueLength:             256,
		},
	)

	resourceValidator := validate.ResourceValidator{ResourceName: "ibm_en_dedicated_ip", Schema: validateSchema}
	return &resourceValidator
}

func resourceIBMEnDedicatedIPCreate(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	eventNotificationsClient, err := meta.(conns.ClientSession).EventNotificationsApiV1()
	if err != nil {
		tfErr := flex.TerraformErrorf(err, err.Error(), "ibm_en_dedicated_ip", "create")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	createIpsOptions := &eventnotificationsv1.CreateIpsOptions{}
	createIpsOptions.SetInstanceID(d.Get("instance_id").(string))
	createIpsOptions.SetCount(1)

	if poolID, ok := d.GetOk("pool_id"); ok {
		createIpsOptions.SetPoolID(poolID.(string))
	}

	ipList, _, err := eventNotificationsClient.CreateIpsWithContext(context, createIpsOptions)
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("CreateIpsWithContext failed: %s", err.Error()), "ibm_en_dedicated_ip", "create")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	if ipList == nil || len(ipList.Ips) == 0 || ipList.Ips[0].IP == nil {
		tfErr := flex.TerraformErrorf(fmt.Errorf("no dedicated IP returned by CreateIps"), "no dedicated IP returned", "ibm_en_dedicated_ip", "create")
		return tfErr.GetDiag()
	}

	createdIP := *ipList.Ips[0].IP
	d.SetId(fmt.Sprintf("%s/%s", *createIpsOptions.InstanceID, createdIP))

	return resourceIBMEnDedicatedIPRead(context, d, meta)
}

func resourceIBMEnDedicatedIPRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	eventNotificationsClient, err := meta.(conns.ClientSession).EventNotificationsApiV1()
	if err != nil {
		tfErr := flex.TerraformErrorf(err, err.Error(), "ibm_en_dedicated_ip", "read")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	parts, err := flex.SepIdParts(d.Id(), "/")
	if err != nil {
		tfErr := flex.TerraformErrorf(err, err.Error(), "ibm_en_dedicated_ip", "read")
		return tfErr.GetDiag()
	}

	listIpsOptions := &eventnotificationsv1.ListIpsOptions{}
	listIpsOptions.SetInstanceID(parts[0])

	ipList, response, err := eventNotificationsClient.ListIpsWithContext(context, listIpsOptions)
	if err != nil {
		if response != nil && response.StatusCode == 404 {
			d.SetId("")
			return nil
		}
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("ListIpsWithContext failed: %s", err.Error()), "ibm_en_dedicated_ip", "read")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	if ipList != nil {
		for _, item := range ipList.Ips {
			if item.IP != nil && *item.IP == parts[1] {
				if err = d.Set("instance_id", parts[0]); err != nil {
					return diag.FromErr(fmt.Errorf("Error setting instance_id: %s", err))
				}
				if err = d.Set("ip", item.IP); err != nil {
					return diag.FromErr(fmt.Errorf("Error setting ip: %s", err))
				}
				if err = d.Set("region", item.Region); err != nil {
					return diag.FromErr(fmt.Errorf("Error setting region: %s", err))
				}
				if !core.IsNil(item.PoolID) {
					if err = d.Set("pool_id", item.PoolID); err != nil {
						return diag.FromErr(fmt.Errorf("Error setting pool_id: %s", err))
					}
				}
				if !core.IsNil(item.PoolName) {
					if err = d.Set("pool_name", item.PoolName); err != nil {
						return diag.FromErr(fmt.Errorf("Error setting pool_name: %s", err))
					}
				}
				if !core.IsNil(item.Destinations) {
					if err = d.Set("destinations", item.Destinations); err != nil {
						return diag.FromErr(fmt.Errorf("Error setting destinations: %s", err))
					}
				}
				if item.CreatedAt != nil {
					if err = d.Set("created_at", flex.DateTimeToString(item.CreatedAt)); err != nil {
						return diag.FromErr(fmt.Errorf("Error setting created_at: %s", err))
					}
				}
				return nil
			}
		}
	}

	d.SetId("")
	return nil
}

func resourceIBMEnDedicatedIPUpdate(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	eventNotificationsClient, err := meta.(conns.ClientSession).EventNotificationsApiV1()
	if err != nil {
		tfErr := flex.TerraformErrorf(err, err.Error(), "ibm_en_dedicated_ip", "update")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	parts, err := flex.SepIdParts(d.Id(), "/")
	if err != nil {
		tfErr := flex.TerraformErrorf(err, err.Error(), "ibm_en_dedicated_ip", "update")
		return tfErr.GetDiag()
	}

	if d.HasChange("instance_id") {
		errMsg := fmt.Sprintf("Cannot update resource property \"%s\" with the ForceNew annotation."+
			" The resource must be re-created to update this property.", "instance_id")
		tfErr := flex.TerraformErrorf(err, errMsg, "ibm_en_dedicated_ip", "update")
		return tfErr.GetDiag()
	}

	if d.HasChange("pool_id") {
		updateIPOptions := &eventnotificationsv1.UpdateIPOptions{}
		updateIPOptions.SetInstanceID(parts[0])
		updateIPOptions.SetIP(parts[1])
		updateIPOptions.SetPoolID(d.Get("pool_id").(string))

		ipResp, _, err := eventNotificationsClient.UpdateIPWithContext(context, updateIPOptions)
		if err != nil {
			tfErr := flex.TerraformErrorf(err, fmt.Sprintf("UpdateIPWithContext failed: %s", err.Error()), "ibm_en_dedicated_ip", "update")
			log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
			return tfErr.GetDiag()
		}

		if ipResp != nil && ipResp.UpdatedAt != nil {
			if err = d.Set("updated_at", flex.DateTimeToString(ipResp.UpdatedAt)); err != nil {
				return diag.FromErr(fmt.Errorf("Error setting updated_at: %s", err))
			}
		}
	}

	return resourceIBMEnDedicatedIPRead(context, d, meta)
}

func resourceIBMEnDedicatedIPDelete(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	log.Printf("[WARN] Dedicated IP %s cannot be deleted via API. Removing from state.", d.Id())
	d.SetId("")
	return nil
}

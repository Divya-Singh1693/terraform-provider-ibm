---
layout: "ibm"
page_title: "IBM : ibm_en_dedicated_ip"
description: |-
  Manages en_dedicated_ip.
subcategory: "Event Notifications API"
---

# ibm_en_dedicated_ip

Create and update dedicated IPs with this resource.

## Example Usage

```hcl
resource "ibm_en_dedicated_ip" "en_dedicated_ip_instance" {
  instance_id = "instance_id"
  pool_id     = "pool_id"
}
```

## Argument Reference

You can specify the following arguments for this resource.

* `instance_id` - (Required, Forces new resource, String) Unique identifier for IBM Cloud Event Notifications instance.
* `pool_id` - (Optional, String) ID of the IP pool the IP belongs to.

## Attribute Reference

After your resource is created, you can read values from the listed arguments and the following attributes.

* `id` - The unique identifier of the en_dedicated_ip in `<instance_id>/<ip>` format.
* `ip` - (String) Dedicated IP address.
* `region` - (String) Region of the IP.
* `pool_name` - (String) Name of the IP pool the IP belongs to.
* `destinations` - (List) List of destinations the IP is associated with.
* `created_at` - (String) Created time.
* `updated_at` - (String) Last updated time.

## Import

You can import the `ibm_en_dedicated_ip` resource by using `id`.
The `id` property can be formed from `instance_id` and `ip` in the following format:

<pre>
&lt;instance_id&gt;/&lt;ip&gt;
</pre>
* `instance_id`: A string. Unique identifier for IBM Cloud Event Notifications instance.
* `ip`: A string. Dedicated IP address.

# Syntax
<pre>
$ terraform import ibm_en_dedicated_ip.en_dedicated_ip &lt;instance_id&gt;/&lt;ip&gt;
</pre>

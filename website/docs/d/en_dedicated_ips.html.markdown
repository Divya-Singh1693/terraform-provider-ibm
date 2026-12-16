---
subcategory: 'Event Notifications'
layout: 'ibm'
page_title: 'IBM : ibm_en_dedicated_ips'
description: |-
  List all dedicated IPs
---

# ibm_en_dedicated_ips

Provides a read-only data source for dedicated IPs. You can then reference the fields of the data source in other resources within the same configuration using interpolation syntax.

## Example usage

```terraform
data "ibm_en_dedicated_ips" "en_dedicated_ips" {
  instance_id = "instance_id"
}
```

## Argument reference

Review the argument reference that you can specify for your data source.

- `instance_id` - (Required, String) Unique identifier for IBM Cloud Event Notifications instance.

## Attribute reference

In addition to all argument references listed, you can access the following attribute references after your data source is created.

- `id` - The unique identifier of the `en_dedicated_ips`.

- `total_count` - (Integer) Total number of dedicated IPs.

- `ips` - (List) List of dedicated IPs.

  - `ip` - (String) Dedicated IP address.

  - `region` - (String) Region of the IP.

  - `pool_id` - (String) ID of the IP pool the IP belongs to.

  - `pool_name` - (String) Name of the IP pool the IP belongs to.

  - `destinations` - (List) List of destinations the IP is associated with.

  - `created_at` - (String) Created time.
